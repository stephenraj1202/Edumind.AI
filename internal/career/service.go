// Package career implements the Career module.
// Requirements: 7.1, 7.2, 7.3, 7.4, 7.5, 7.6, 7.7
package career

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	aiengine "ai-education-platform/internal/ai"
	"ai-education-platform/internal/db/models"

	"gorm.io/gorm"
)

// ResumeAnalysis holds structured feedback on a resume.
type ResumeAnalysis struct {
	Content    []string
	Formatting []string
	Keywords   []string
}

// CareerRoadmap holds a list of milestones toward a target role.
type CareerRoadmap struct {
	Milestones []string
}

// SkillGap holds skills the user is missing for a target role.
type SkillGap struct {
	MissingSkills []string
}

// SalaryInsight holds salary range data for a role/industry combination.
type SalaryInsight struct {
	MinSalary float64
	MaxSalary float64
	Currency  string
	Source    string // "static" | "ai_generated"
}

// CompanyPrep holds interview preparation content for a specific company.
type CompanyPrep struct {
	Overview        string
	Culture         string
	InterviewTips   []string
	CommonQuestions []string
}

// CareerService defines the business logic for the career module.
type CareerService interface {
	// GetDailyInterviewQuestions returns up to 10 questions for the given role and industry.
	// If no questions exist in the DB, 5 are generated via AI (not persisted). Requirement 7.1
	GetDailyInterviewQuestions(ctx context.Context, role, industry string) ([]models.InterviewQuestion, error)

	// AnalyzeResume analyzes resume text and returns structured feedback. Requirement 7.2
	AnalyzeResume(ctx context.Context, resumeText string) (*ResumeAnalysis, error)

	// GenerateRoadmap creates a career roadmap toward a target role. Requirement 7.3
	GenerateRoadmap(ctx context.Context, targetRole string, currentSkills []string) (*CareerRoadmap, error)

	// SkillGapAnalysis identifies missing skills for a target role. Requirement 7.4
	SkillGapAnalysis(ctx context.Context, targetRole string, currentSkills []string) (*SkillGap, error)

	// GetSalaryInsights returns salary range data for a role and industry. Requirement 7.5, 7.6
	GetSalaryInsights(ctx context.Context, role, industry string) (*SalaryInsight, error)

	// GetCompanyPrep returns interview preparation content for a specific company. Requirement 7.5
	GetCompanyPrep(ctx context.Context, companyID string) (*CompanyPrep, error)

	// RecordCareerProgress records a coding test result toward the user's career progress. Requirement 7.7
	RecordCareerProgress(ctx context.Context, userID uint, testResult *models.TestResult) error
}

type careerService struct {
	db *gorm.DB
	ai *aiengine.AIEngine
}

// NewCareerService constructs a CareerService backed by the given DB and AI engine.
func NewCareerService(db *gorm.DB, ai *aiengine.AIEngine) CareerService {
	return &careerService{db: db, ai: ai}
}

// GetDailyInterviewQuestions implements CareerService.
// Queries DB for up to 10 questions matching role and industry.
// Falls back to AI-generated questions (not persisted) if none found. Requirement 7.1
func (s *careerService) GetDailyInterviewQuestions(ctx context.Context, role, industry string) ([]models.InterviewQuestion, error) {
	var questions []models.InterviewQuestion
	err := s.db.WithContext(ctx).
		Where("role = ? AND industry = ?", role, industry).
		Limit(10).
		Find(&questions).Error
	if err != nil {
		return nil, fmt.Errorf("career: query failed: %w", err)
	}

	if len(questions) > 0 {
		return questions, nil
	}

	// No DB questions — generate via AI (not persisted)
	if s.ai == nil {
		return []models.InterviewQuestion{}, nil
	}

	return s.generateQuestionsViaAI(ctx, role, industry)
}

// generateQuestionsViaAI asks the AI engine for 5 interview questions.
func (s *careerService) generateQuestionsViaAI(ctx context.Context, role, industry string) ([]models.InterviewQuestion, error) {
	prompt := fmt.Sprintf(
		`Generate 5 interview questions for a %s role in the %s industry. `+
			`Return JSON array: [{"body": "...", "answer": "...", "difficulty": "easy|medium|hard"}, ...]`,
		role, industry,
	)

	resp, err := s.ai.Ask(ctx, aiengine.CompletionRequest{
		SystemPrompt: "You are an expert career coach. Respond only with valid JSON.",
		Messages:     []aiengine.Message{{Role: "user", Content: prompt}},
		MaxTokens:    1024,
	})
	if err != nil {
		return []models.InterviewQuestion{}, nil
	}

	raw := strings.TrimSpace(resp.Content)
	if idx := strings.Index(raw, "["); idx != -1 {
		raw = raw[idx:]
	}
	if idx := strings.LastIndex(raw, "]"); idx != -1 {
		raw = raw[:idx+1]
	}

	var parsed []struct {
		Body       string `json:"body"`
		Answer     string `json:"answer"`
		Difficulty string `json:"difficulty"`
	}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return []models.InterviewQuestion{}, nil
	}

	questions := make([]models.InterviewQuestion, 0, len(parsed))
	for _, p := range parsed {
		questions = append(questions, models.InterviewQuestion{
			Role:       role,
			Industry:   industry,
			Body:       p.Body,
			Answer:     p.Answer,
			Difficulty: p.Difficulty,
		})
	}
	return questions, nil
}

// defaultResumeAnalysis returns generic suggestions when AI is unavailable or parsing fails.
func defaultResumeAnalysis() *ResumeAnalysis {
	return &ResumeAnalysis{
		Content:    []string{"Ensure your resume highlights measurable achievements", "Tailor your summary to the target role"},
		Formatting: []string{"Use consistent font sizes and spacing", "Keep the resume to one or two pages"},
		Keywords:   []string{"Include industry-relevant keywords", "Match keywords from the job description"},
	}
}

// AnalyzeResume calls the AI engine to analyze resume text and returns structured feedback.
// On AI error or parse failure it returns a default analysis. Requirement 7.2
func (s *careerService) AnalyzeResume(ctx context.Context, resumeText string) (*ResumeAnalysis, error) {
	if s.ai == nil {
		return defaultResumeAnalysis(), nil
	}

	prompt := fmt.Sprintf(
		"Analyze this resume and return JSON: {\"content\": [\"...\"], \"formatting\": [\"...\"], \"keywords\": [\"...\"]}\n\nResume:\n%s",
		resumeText,
	)

	resp, err := s.ai.Ask(ctx, aiengine.CompletionRequest{
		SystemPrompt: "You are an expert resume coach. Respond only with valid JSON.",
		Messages:     []aiengine.Message{{Role: "user", Content: prompt}},
		MaxTokens:    1024,
	})
	if err != nil {
		return defaultResumeAnalysis(), nil
	}

	raw := strings.TrimSpace(resp.Content)
	// Strip any markdown code fences
	if idx := strings.Index(raw, "{"); idx != -1 {
		raw = raw[idx:]
	}
	if idx := strings.LastIndex(raw, "}"); idx != -1 {
		raw = raw[:idx+1]
	}

	var parsed struct {
		Content    []string `json:"content"`
		Formatting []string `json:"formatting"`
		Keywords   []string `json:"keywords"`
	}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return defaultResumeAnalysis(), nil
	}

	// All three arrays must be non-empty (Requirement 7.2)
	def := defaultResumeAnalysis()
	if len(parsed.Content) == 0 {
		parsed.Content = def.Content
	}
	if len(parsed.Formatting) == 0 {
		parsed.Formatting = def.Formatting
	}
	if len(parsed.Keywords) == 0 {
		parsed.Keywords = def.Keywords
	}

	return &ResumeAnalysis{
		Content:    parsed.Content,
		Formatting: parsed.Formatting,
		Keywords:   parsed.Keywords,
	}, nil
}

// defaultRoadmapMilestones returns generic milestones when AI is unavailable or parsing fails.
func defaultRoadmapMilestones() []string {
	return []string{
		"Assess your current skills and identify gaps",
		"Complete foundational courses and certifications",
		"Build hands-on projects to demonstrate expertise",
		"Network with professionals in the target role",
		"Apply for positions and iterate based on feedback",
	}
}

// GenerateRoadmap calls the AI engine to produce a personalized career roadmap. Requirement 7.3
func (s *careerService) GenerateRoadmap(ctx context.Context, targetRole string, currentSkills []string) (*CareerRoadmap, error) {
	if s.ai == nil {
		return &CareerRoadmap{Milestones: defaultRoadmapMilestones()}, nil
	}

	prompt := fmt.Sprintf(
		`Generate a career roadmap for someone targeting %s with skills %s. `+
			`Return JSON: {"milestones": ["...", ...]}`,
		targetRole, strings.Join(currentSkills, ", "),
	)

	resp, err := s.ai.Ask(ctx, aiengine.CompletionRequest{
		SystemPrompt: "You are an expert career coach. Respond only with valid JSON.",
		Messages:     []aiengine.Message{{Role: "user", Content: prompt}},
		MaxTokens:    1024,
	})
	if err != nil {
		return &CareerRoadmap{Milestones: defaultRoadmapMilestones()}, nil
	}

	raw := strings.TrimSpace(resp.Content)
	if idx := strings.Index(raw, "{"); idx != -1 {
		raw = raw[idx:]
	}
	if idx := strings.LastIndex(raw, "}"); idx != -1 {
		raw = raw[:idx+1]
	}

	var parsed struct {
		Milestones []string `json:"milestones"`
	}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil || len(parsed.Milestones) == 0 {
		return &CareerRoadmap{Milestones: defaultRoadmapMilestones()}, nil
	}

	return &CareerRoadmap{Milestones: parsed.Milestones}, nil
}

// SkillGapAnalysis calls the AI engine to identify missing skills for a target role. Requirement 7.4
// The result is filtered to exclude any skills already present in currentSkills.
func (s *careerService) SkillGapAnalysis(ctx context.Context, targetRole string, currentSkills []string) (*SkillGap, error) {
	// Build a set of current skills for O(1) lookup (case-insensitive)
	have := make(map[string]struct{}, len(currentSkills))
	for _, sk := range currentSkills {
		have[strings.ToLower(strings.TrimSpace(sk))] = struct{}{}
	}

	if s.ai == nil {
		return &SkillGap{MissingSkills: []string{}}, nil
	}

	prompt := fmt.Sprintf(
		`Identify skills missing for a %s role given current skills %s. `+
			`Return JSON: {"missing_skills": ["...", ...]}`,
		targetRole, strings.Join(currentSkills, ", "),
	)

	resp, err := s.ai.Ask(ctx, aiengine.CompletionRequest{
		SystemPrompt: "You are an expert career coach. Respond only with valid JSON.",
		Messages:     []aiengine.Message{{Role: "user", Content: prompt}},
		MaxTokens:    1024,
	})
	if err != nil {
		return &SkillGap{MissingSkills: []string{}}, nil
	}

	raw := strings.TrimSpace(resp.Content)
	if idx := strings.Index(raw, "{"); idx != -1 {
		raw = raw[idx:]
	}
	if idx := strings.LastIndex(raw, "}"); idx != -1 {
		raw = raw[:idx+1]
	}

	var parsed struct {
		MissingSkills []string `json:"missing_skills"`
	}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return &SkillGap{MissingSkills: []string{}}, nil
	}

	// Filter out skills the user already has (Requirement 7.4)
	filtered := make([]string, 0, len(parsed.MissingSkills))
	for _, sk := range parsed.MissingSkills {
		if _, found := have[strings.ToLower(strings.TrimSpace(sk))]; !found {
			filtered = append(filtered, sk)
		}
	}

	return &SkillGap{MissingSkills: filtered}, nil
}

// GetSalaryInsights calls the AI engine for salary data for a role and industry.
// On AI error or parse failure it returns static data with source "static". Requirements 7.5, 7.6
func (s *careerService) GetSalaryInsights(ctx context.Context, role, industry string) (*SalaryInsight, error) {
	staticFallback := &SalaryInsight{
		MinSalary: 60000,
		MaxSalary: 120000,
		Currency:  "USD",
		Source:    "static",
	}

	if s.ai == nil {
		return staticFallback, nil
	}

	prompt := fmt.Sprintf(
		`Provide salary insights for a %s in the %s industry. `+
			`Return JSON: {"min_salary": <number>, "max_salary": <number>, "currency": "USD", "source": "ai_generated"}`,
		role, industry,
	)

	resp, err := s.ai.Ask(ctx, aiengine.CompletionRequest{
		SystemPrompt: "You are an expert compensation analyst. Respond only with valid JSON.",
		Messages:     []aiengine.Message{{Role: "user", Content: prompt}},
		MaxTokens:    512,
	})
	if err != nil {
		return staticFallback, nil
	}

	raw := strings.TrimSpace(resp.Content)
	if idx := strings.Index(raw, "{"); idx != -1 {
		raw = raw[idx:]
	}
	if idx := strings.LastIndex(raw, "}"); idx != -1 {
		raw = raw[:idx+1]
	}

	var parsed struct {
		MinSalary float64 `json:"min_salary"`
		MaxSalary float64 `json:"max_salary"`
		Currency  string  `json:"currency"`
		Source    string  `json:"source"`
	}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return staticFallback, nil
	}

	// Requirement 7.6: source label must be non-empty
	if parsed.Source == "" {
		parsed.Source = "ai_generated"
	}
	if parsed.Currency == "" {
		parsed.Currency = "USD"
	}

	return &SalaryInsight{
		MinSalary: parsed.MinSalary,
		MaxSalary: parsed.MaxSalary,
		Currency:  parsed.Currency,
		Source:    parsed.Source,
	}, nil
}

// defaultCompanyPrep returns generic prep content when AI is unavailable or parsing fails.
func defaultCompanyPrep(companyID string) *CompanyPrep {
	return &CompanyPrep{
		Overview:        fmt.Sprintf("Research %s's products, mission, and recent news before your interview.", companyID),
		Culture:         "Most companies value collaboration, innovation, and a growth mindset.",
		InterviewTips:   []string{"Prepare STAR-format answers", "Research the role and team", "Ask thoughtful questions"},
		CommonQuestions: []string{"Tell me about yourself", "Why do you want to work here?", "Describe a challenging project"},
	}
}

// GetCompanyPrep calls the AI engine for company-specific interview preparation content.
// On AI error or parse failure it returns generic prep content. Requirement 7.5
func (s *careerService) GetCompanyPrep(ctx context.Context, companyID string) (*CompanyPrep, error) {
	if s.ai == nil {
		return defaultCompanyPrep(companyID), nil
	}

	prompt := fmt.Sprintf(
		`Provide interview preparation content for %s. `+
			`Return JSON: {"overview": "...", "culture": "...", "interview_tips": ["...", ...], "common_questions": ["...", ...]}`,
		companyID,
	)

	resp, err := s.ai.Ask(ctx, aiengine.CompletionRequest{
		SystemPrompt: "You are an expert career coach. Respond only with valid JSON.",
		Messages:     []aiengine.Message{{Role: "user", Content: prompt}},
		MaxTokens:    1024,
	})
	if err != nil {
		return defaultCompanyPrep(companyID), nil
	}

	raw := strings.TrimSpace(resp.Content)
	if idx := strings.Index(raw, "{"); idx != -1 {
		raw = raw[idx:]
	}
	if idx := strings.LastIndex(raw, "}"); idx != -1 {
		raw = raw[:idx+1]
	}

	var parsed struct {
		Overview        string   `json:"overview"`
		Culture         string   `json:"culture"`
		InterviewTips   []string `json:"interview_tips"`
		CommonQuestions []string `json:"common_questions"`
	}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return defaultCompanyPrep(companyID), nil
	}

	def := defaultCompanyPrep(companyID)
	if parsed.Overview == "" {
		parsed.Overview = def.Overview
	}
	if parsed.Culture == "" {
		parsed.Culture = def.Culture
	}
	if len(parsed.InterviewTips) == 0 {
		parsed.InterviewTips = def.InterviewTips
	}
	if len(parsed.CommonQuestions) == 0 {
		parsed.CommonQuestions = def.CommonQuestions
	}

	return &CompanyPrep{
		Overview:        parsed.Overview,
		Culture:         parsed.Culture,
		InterviewTips:   parsed.InterviewTips,
		CommonQuestions: parsed.CommonQuestions,
	}, nil
}

// RecordCareerProgress records a coding test result toward the user's career progress.
// It persists a CareerCodingResult row and upserts the CareerProfile. Requirement 7.7
func (s *careerService) RecordCareerProgress(ctx context.Context, userID uint, testResult *models.TestResult) error {
	log.Printf("[career] coding_result user_id=%d test_result_id=%d score=%.4f", userID, testResult.ID, testResult.Score)

	now := time.Now()

	// Persist the coding result for career progress tracking
	codingResult := models.CareerCodingResult{
		UserID:       userID,
		TestResultID: testResult.ID,
		Score:        testResult.Score,
		CreatedAt:    now,
	}
	if err := s.db.WithContext(ctx).Create(&codingResult).Error; err != nil {
		return fmt.Errorf("career: failed to record coding result: %w", err)
	}

	// Upsert CareerProfile to reflect latest activity
	var profile models.CareerProfile
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).First(&profile).Error
	if err != nil {
		profile = models.CareerProfile{
			UserID:    userID,
			UpdatedAt: now,
		}
		return s.db.WithContext(ctx).Create(&profile).Error
	}
	return s.db.WithContext(ctx).Model(&profile).Update("updated_at", now).Error
}
