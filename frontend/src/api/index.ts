/**
 * Typed API functions for all backend endpoints.
 * All requests go through apiClient which attaches the JWT and handles token refresh.
 * Requirement 12.1: HTTPS is enforced via VITE_API_URL (set to https://... in production).
 */
import { apiClient } from './client';

// ─── Analytics ───────────────────────────────────────────────────────────────

export interface ActivityEvent {
  activity_type: string;
  subject_id?: string;
  topic_id?: string;
  correct?: boolean;
  duration_sec?: number;
}

export interface AnalyticsDashboard {
  daily_duration_sec: number;
  study_time_by_subject: Record<string, number>;
  accuracy_by_topic: Record<string, number>;
  weak_areas: string[];
}

export interface TrendPoint {
  date: string;
  duration_sec: number;
  accuracy: number;
}

export const analytics = {
  recordActivity: (event: ActivityEvent) =>
    apiClient.post<{ status: string }>('/analytics/activity', event),

  getDashboard: () =>
    apiClient.get<AnalyticsDashboard>('/analytics/dashboard'),

  getWeakAreas: () =>
    apiClient.get<{ weak_areas: string[] }>('/analytics/weak-areas'),

  getTrends: (days = 7) =>
    apiClient.get<TrendPoint[]>('/analytics/trends', { params: { days } }),
};

// ─── Bookmarks & Notes ────────────────────────────────────────────────────────

export interface Bookmark {
  id: number;
  user_id: number;
  content_type: string;
  content_id: string;
  created_at: string;
}

export interface Note {
  id: number;
  user_id: number;
  chapter_id: string;
  body: string;
  tags: string[];
  created_at: string;
  updated_at: string;
}

export interface RevisionSheet {
  bookmarks: Bookmark[];
  notes: Note[];
}

export const bookmarks = {
  createBookmark: (content_type: string, content_id: string) =>
    apiClient.post<Bookmark>('/bookmarks', { content_type, content_id }),

  createNote: (chapter_id: string, body: string, tags: string[]) =>
    apiClient.post<Note>('/notes', { chapter_id, body, tags }),

  updateNote: (id: number, body: string, tags: string[]) =>
    apiClient.put<Note>(`/notes/${id}`, { body, tags }),

  deleteNote: (id: number) =>
    apiClient.delete<void>(`/notes/${id}`),

  getRevisionSheet: (chapterId: string) =>
    apiClient.get<RevisionSheet>(`/bookmarks/revision/${chapterId}`),

  searchByTag: (tag: string) =>
    apiClient.get<{ notes: Note[]; bookmarks: Bookmark[] }>('/notes/search', { params: { tag } }),
};

// ─── Career ───────────────────────────────────────────────────────────────────

export interface DailyQuestionsResponse {
  questions: string[];
  role: string;
  industry: string;
}

export interface ResumeAnalysis {
  content: string[];
  formatting: string[];
  keywords: string[];
}

export interface Roadmap {
  milestones: string[];
}

export interface SkillGap {
  missing_skills: string[];
}

export interface SalaryInsights {
  min_salary: number;
  max_salary: number;
  currency: string;
  source: string;
}

export interface CompanyPrep {
  overview: string;
  culture: string;
  interview_tips: string[];
  common_questions: string[];
}

export const career = {
  getDailyQuestions: (role?: string, industry?: string) =>
    apiClient.get<DailyQuestionsResponse>('/career/questions/daily', { params: { role, industry } }),

  analyzeResume: (resume_text: string) =>
    apiClient.post<ResumeAnalysis>('/career/resume/analyze', { resume_text }),

  generateRoadmap: (target_role: string, current_skills: string[]) =>
    apiClient.post<Roadmap>('/career/roadmap', { target_role, current_skills }),

  skillGap: (target_role: string, current_skills: string[]) =>
    apiClient.post<SkillGap>('/career/skillgap', { target_role, current_skills }),

  getSalaryInsights: (role?: string, industry?: string) =>
    apiClient.get<SalaryInsights>('/career/salary', { params: { role, industry } }),

  getCompanyPrep: (companyId: string) =>
    apiClient.get<CompanyPrep>(`/career/company/${companyId}/prep`),
};

// ─── Chat ─────────────────────────────────────────────────────────────────────

export interface ChatMessage {
  role: string;
  content: string;
}

export interface SendMessageResponse {
  session_id: number;
  message: ChatMessage;
}

export const chat = {
  sendMessage: (content: string, session_id = 0, language = 'en') =>
    apiClient.post<SendMessageResponse>('/chat/message', { session_id, content, language }),

  endSession: (session_id: number) =>
    apiClient.post<{ status: string }>('/chat/end', { session_id }),
};

// ─── Curriculum ───────────────────────────────────────────────────────────────

export interface Question {
  id: number;
  body: string;
  answer: string;
  difficulty: string;
  options?: string; // JSON string e.g. '["A","B","C","D"]'
}

export interface Chapter {
  id: string;
  title: string;
  content: string;
  board: string;
  class: number;
  subject: string;
  order_index: number;
}

export interface ChapterResponse {
  chapter: Chapter;
  ai_explanation: string;
  questions: Question[];
}

export interface NextQuestionResponse {
  question: Question | null;
  re_explanation?: string;
}

export const curriculum = {
  listChapters: (board?: string, classNum?: number, subject?: string) =>
    apiClient.get<{ chapters: Chapter[] }>('/curriculum/chapters', { params: { board, class: classNum, subject } }),

  getChapter: (id: string, difficulty?: string) =>
    apiClient.get<ChapterResponse>(`/curriculum/chapter/${id}`, { params: { difficulty } }),

  getPracticeQuestions: (id: string, difficulty?: string) =>
    apiClient.get<ChapterResponse>(`/curriculum/chapter/${id}`, { params: { difficulty } }),

  recordCompletion: (id: string, accuracy: number) =>
    apiClient.post<{ status: string }>(`/curriculum/chapter/${id}/complete`, { accuracy }),

  getRevisionNotes: (id: string) =>
    apiClient.get<{ chapter_id: string; notes: string }>(`/curriculum/chapter/${id}/notes`),

  getNextQuestion: (id: string, session_accuracy: number, answered_question_ids: number[]) =>
    apiClient.post<NextQuestionResponse>(`/curriculum/chapter/${id}/next-question`, {
      session_accuracy,
      answered_question_ids,
    }),
};

// ─── Gamification ─────────────────────────────────────────────────────────────

export interface XPAward {
  user_id: number;
  activity: string;
  xp_awarded: number;
  total_xp: number;
  new_badges: string[];
}

export interface LeaderboardEntry {
  user_id: number;
  name: string;
  total_xp: number;
  rank: number;
}

export interface DailyGoalStatus {
  completed: number;
  goal: number;
  met: boolean;
  streak: number;
}

export const gamification = {
  awardXP: (activity: string) =>
    apiClient.post<XPAward>('/gamification/xp/award', { activity }),

  getLeaderboard: (limit = 10) =>
    apiClient.get<{ leaderboard: LeaderboardEntry[] }>('/gamification/leaderboard', { params: { limit } }),

  getBadges: () =>
    apiClient.get<{ badges: string[] }>('/gamification/badges'),

  getDailyGoal: () =>
    apiClient.get<DailyGoalStatus>('/gamification/daily-goal'),
};

// ─── Mock Test ────────────────────────────────────────────────────────────────

export interface TestAnswer {
  question_id: number;
  answer: string;
}

export interface StartTestResponse {
  session_id: number;
  questions: Question[];
  time_limit_sec: number;
  started_at: string;
}

export interface TestResult {
  id: number;
  session_id: number;
  user_id: number;
  score: number;
  time_taken_sec: number;
  report: string;
  weak_areas: string;
  created_at: string;
}

export const mocktest = {
  listTests: () =>
    apiClient.get<{ tests: { id: number; title: string; type: string; time_limit_sec: number }[] }>('/tests'),

  createTest: (payload: {
    title: string;
    type: string;
    subject_id?: string;
    time_limit_sec: number;
    question_ids?: number[];
  }) => apiClient.post<{ id: number }>('/tests', payload),

  startTest: (test_id: number) =>
    apiClient.post<StartTestResponse>('/tests/start', { test_id }),

  submitTest: (session_id: number, answers: TestAnswer[]) =>
    apiClient.post<TestResult>('/tests/submit', { session_id, answers }),

  getResult: (id: number) =>
    apiClient.get<TestResult>(`/tests/result/${id}`),
};

// ─── Notifications ────────────────────────────────────────────────────────────

export interface Notification {
  id: number;
  user_id: number;
  message: string;
  read: boolean;
  created_at: string;
}

export const notifications = {
  getNotifications: () =>
    apiClient.get<{ notifications: Notification[] }>('/notifications'),

  markRead: (id: number) =>
    apiClient.put<{ message: string }>(`/notifications/${id}/read`),
};

// ─── Spoken English ───────────────────────────────────────────────────────────

export interface SpokenResult {
  transcription: string;
  session_id: number;
  scores: {
    pronunciation: number;
    grammar: number;
    fluency: number;
  };
  suggestions: string[];
}

export const spoken = {
  submitAudio: (audioBlob: Blob, mimeType = 'audio/webm') => {
    const form = new FormData();
    form.append('audio', audioBlob, `recording.${mimeType.split('/')[1] ?? 'webm'}`);
    return apiClient.post<SpokenResult>('/spoken/submit', form, {
      headers: { 'Content-Type': 'multipart/form-data' },
    });
  },
};

// ─── TN Books (Std 1–5) ───────────────────────────────────────────────────────

export interface BookEntry {
  std: string;
  term: string;
  medium: string;
  subject: string;
  url: string;
}

export const tnbooks = {
  list: (params?: { std?: string; term?: string; medium?: string; subject?: string }) =>
    apiClient.get<{ books: BookEntry[] }>('/api/books', { params }),
};
