package career

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Handler holds HTTP handlers for career endpoints.
type Handler struct {
	svc CareerService
}

// NewHandler constructs a career Handler.
func NewHandler(svc CareerService) *Handler {
	return &Handler{svc: svc}
}

// AnalyzeResume handles POST /career/resume/analyze.
// Body:    {"resume_text": "..."}
// Returns: {"content": [...], "formatting": [...], "keywords": [...]}
// Requirement 7.2
func (h *Handler) AnalyzeResume(c *gin.Context) {
	var body struct {
		ResumeText string `json:"resume_text" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "validation_failed",
			"message": "resume_text is required",
			"details": []any{},
		})
		return
	}

	analysis, err := h.svc.AnalyzeResume(c.Request.Context(), body.ResumeText)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal_error",
			"message": err.Error(),
			"details": []any{},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"content":    analysis.Content,
		"formatting": analysis.Formatting,
		"keywords":   analysis.Keywords,
	})
}

// GenerateRoadmap handles POST /career/roadmap.
// Body:    {"target_role": "...", "current_skills": ["...", ...]}
// Returns: {"milestones": [...]}
// Requirement 7.3
func (h *Handler) GenerateRoadmap(c *gin.Context) {
	var body struct {
		TargetRole    string   `json:"target_role" binding:"required"`
		CurrentSkills []string `json:"current_skills"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "validation_failed",
			"message": "target_role is required",
			"details": []any{},
		})
		return
	}

	roadmap, err := h.svc.GenerateRoadmap(c.Request.Context(), body.TargetRole, body.CurrentSkills)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal_error",
			"message": err.Error(),
			"details": []any{},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"milestones": roadmap.Milestones})
}

// SkillGapAnalysis handles POST /career/skillgap.
// Body:    {"target_role": "...", "current_skills": ["...", ...]}
// Returns: {"missing_skills": [...]}
// Requirement 7.4
func (h *Handler) SkillGapAnalysis(c *gin.Context) {
	var body struct {
		TargetRole    string   `json:"target_role" binding:"required"`
		CurrentSkills []string `json:"current_skills"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "validation_failed",
			"message": "target_role is required",
			"details": []any{},
		})
		return
	}

	gap, err := h.svc.SkillGapAnalysis(c.Request.Context(), body.TargetRole, body.CurrentSkills)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal_error",
			"message": err.Error(),
			"details": []any{},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"missing_skills": gap.MissingSkills})
}

// GetDailyQuestions handles GET /career/questions/daily.
// Query params: role, industry
// Returns up to 10 interview questions categorized by role and industry. Requirement 7.1
func (h *Handler) GetDailyQuestions(c *gin.Context) {
	role := c.Query("role")
	industry := c.Query("industry")

	questions, err := h.svc.GetDailyInterviewQuestions(c.Request.Context(), role, industry)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal_error",
			"message": err.Error(),
			"details": []any{},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"questions": questions,
		"role":      role,
		"industry":  industry,
	})
}

// GetCompanyPrep handles GET /career/company/:id/prep.
// Returns company-specific interview preparation content. Requirement 7.5
func (h *Handler) GetCompanyPrep(c *gin.Context) {
	companyID := c.Param("id")

	prep, err := h.svc.GetCompanyPrep(c.Request.Context(), companyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal_error",
			"message": err.Error(),
			"details": []any{},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"overview":         prep.Overview,
		"culture":          prep.Culture,
		"interview_tips":   prep.InterviewTips,
		"common_questions": prep.CommonQuestions,
	})
}

// GetSalaryInsights handles GET /career/salary.
// Query params: role, industry
// Returns salary range data with a source label. Requirements 7.5, 7.6
func (h *Handler) GetSalaryInsights(c *gin.Context) {
	role := c.Query("role")
	industry := c.Query("industry")

	insight, err := h.svc.GetSalaryInsights(c.Request.Context(), role, industry)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "internal_error",
			"message": err.Error(),
			"details": []any{},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"min_salary": insight.MinSalary,
		"max_salary": insight.MaxSalary,
		"currency":   insight.Currency,
		"source":     insight.Source,
	})
}
