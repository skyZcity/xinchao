package mockexam

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/xinchao/server-go/internal/gamification"
	"github.com/xinchao/server-go/pkg/response"
)

// Exam catalog — the mock exams available to take.
type ExamSpec struct {
	ExamType    string   `json:"exam_type"` // "jlpt" | "vstep"
	Level       string   `json:"level"`
	Language    string   `json:"language"`
	DisplayName string   `json:"display_name"`
	Description string   `json:"description"`
	Sections    []string `json:"sections"` // section keys included
	DurationMin int      `json:"duration_min"`
}

var examCatalog = []ExamSpec{
	{
		ExamType:    "jlpt",
		Level:       "N5",
		Language:    "ja",
		DisplayName: "JLPT N5 全真模拟",
		Description: "日语能力考 N5 级别模拟测试，覆盖词汇、语法、读解、听解",
		Sections:    []string{TypeVocab, TypeGrammar, TypeReading, TypeListening},
		DurationMin: 45,
	},
	{
		ExamType:    "jlpt",
		Level:       "N4",
		Language:    "ja",
		DisplayName: "JLPT N4 全真模拟",
		Description: "日语能力考 N4 级别模拟测试，覆盖词汇、语法、读解、听解",
		Sections:    []string{TypeVocab, TypeGrammar, TypeReading, TypeListening},
		DurationMin: 60,
	},
	{
		ExamType:    "vstep",
		Level:       "A2",
		Language:    "vi",
		DisplayName: "VSTEP A2 模拟测试",
		Description: "越南语 A2 级别能力测试，覆盖词汇、语法、阅读、听力",
		Sections:    []string{TypeVocab, TypeGrammar, TypeReading, TypeListening},
		DurationMin: 45,
	},
	{
		ExamType:    "vstep",
		Level:       "B1",
		Language:    "vi",
		DisplayName: "VSTEP B1 模拟测试",
		Description: "越南语 B1 级别能力测试，覆盖词汇、语法、阅读、听力",
		Sections:    []string{TypeVocab, TypeGrammar, TypeReading, TypeListening},
		DurationMin: 60,
	},
}

// Handler serves mock-exam HTTP endpoints.
type Handler struct {
	gen *Generator
	repo *Repository
	gamificationSvc *gamification.Service
}

func NewHandler(gen *Generator, repo *Repository) *Handler {
	return &Handler{gen: gen, repo: repo}
}

// SetGamificationService wires exam-completion events into the gamification
// pipeline (take_mock_exam action + points).
func (h *Handler) SetGamificationService(svc *gamification.Service) {
	h.gamificationSvc = svc
}

// GetCatalog returns GET /api/mockexam/catalog — the list of available exams.
func (h *Handler) GetCatalog(c *gin.Context) {
	response.Success(c, gin.H{"exams": examCatalog})
}

// StartExam handles POST /api/mockexam/start — creates a new exam session.
func (h *Handler) StartExam(c *gin.Context) {
	var req struct {
		ExamType string `json:"exam_type" binding:"required"`
		Level    string `json:"level" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "exam_type 和 level 为必填项")
		return
	}

	// Find the spec to validate and get language/sections.
	var spec *ExamSpec
	for i := range examCatalog {
		if examCatalog[i].ExamType == req.ExamType && examCatalog[i].Level == req.Level {
			s := examCatalog[i]
			spec = &s
			break
		}
	}
	if spec == nil {
		response.Error(c, http.StatusBadRequest, "不支持的考试类型或级别")
		return
	}

	// Generate to verify there's enough source material.
	exam := h.gen.Generate(spec.ExamType, spec.Level, spec.Language)
	if exam == nil || len(exam.Sections) == 0 {
		response.Error(c, http.StatusNotFound, "该考试暂无足够的练习题素材")
		return
	}

	session := &ExamSession{
		UserID:   c.GetInt64("userID"),
		ExamType: spec.ExamType,
		Level:    spec.Level,
		Language: spec.Language,
		Status:   "in_progress",
	}
	if err := h.repo.CreateSession(session); err != nil {
		response.Error(c, http.StatusInternalServerError, "创建考试会话失败")
		return
	}

	totalQ := 0
	var sectionsMeta []gin.H
	for _, s := range exam.Sections {
		totalQ += len(s.Questions)
		sectionsMeta = append(sectionsMeta, gin.H{
			"name":  s.Name,
			"label": s.Label,
			"count": len(s.Questions),
		})
	}
	session.TotalQuestions = totalQ

	response.Success(c, gin.H{
		"session_id":       session.ID,
		"exam_type":        spec.ExamType,
		"level":            spec.Level,
		"language":         spec.Language,
		"duration_min":     spec.DurationMin,
		"total_questions":  totalQ,
		"sections":         sectionsMeta,
	})
}

// GetSection returns GET /api/mockexam/:session_id/section/:section —
// the questions for one section of an in-progress session.
func (h *Handler) GetSection(c *gin.Context) {
	sessionID := c.GetInt64("session_id_param")
	sectionKey := c.Param("section")

	session, err := h.repo.GetSession(sessionID)
	if err != nil {
		response.Error(c, http.StatusNotFound, "考试会话不存在")
		return
	}
	if session.Status != "in_progress" {
		response.Error(c, http.StatusBadRequest, "考试已结束，无法继续答题")
		return
	}

	exam := h.gen.Generate(session.ExamType, session.Level, session.Language)
	if exam == nil {
		response.Error(c, http.StatusInternalServerError, "生成试题失败")
		return
	}

	for _, s := range exam.Sections {
		if s.Name == sectionKey {
			response.Success(c, gin.H{
				"session_id": sessionID,
				"section":    s.Name,
				"label":      s.Label,
				"questions":  s.Questions,
				"count":      len(s.Questions),
			})
			return
		}
	}
	response.Error(c, http.StatusNotFound, "该部分不存在")
}

// SubmitAnswers handles POST /api/mockexam/:session_id/submit — scores the
// exam, persists wrong answers, and returns the full result.
func (h *Handler) SubmitAnswers(c *gin.Context) {
	sessionID := c.GetInt64("session_id_param")

	session, err := h.repo.GetSession(sessionID)
	if err != nil {
		response.Error(c, http.StatusNotFound, "考试会话不存在")
		return
	}
	if session.Status != "in_progress" {
		response.Error(c, http.StatusBadRequest, "考试已提交过，请勿重复提交")
		return
	}

	var req struct {
		Answers map[string]string `json:"answers"` // question_id → selected option
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "answers 为必填项")
		return
	}

	exam := h.gen.Generate(session.ExamType, session.Level, session.Language)
	if exam == nil {
		response.Error(c, http.StatusInternalServerError, "生成试题失败")
		return
	}

	// Index questions by ID for O(1) lookup.
	qByID := map[string]Question{}
	for _, s := range exam.Sections {
		for _, q := range s.Questions {
			qByID[q.ID] = q
		}
	}

	// Score.
	totalCorrect := 0
	totalQuestions := 0
	sectionScores := map[string]string{}
	sectionCorrect := map[string]int{}
	sectionTotal := map[string]int{}
	var wrongAnswers []WrongAnswer
	var wrongQuestions []gin.H

	for _, s := range exam.Sections {
		sc := 0
		st := len(s.Questions)
		totalQuestions += st
		for _, q := range s.Questions {
			userAns := req.Answers[q.ID]
			if userAns == q.Answer {
				sc++
				totalCorrect++
			} else {
				srcID := q.SourceID
				wa := WrongAnswer{
					UserID:        session.UserID,
					SessionID:     session.ID,
					QuestionID:    q.ID,
					QuestionType:  q.Type,
					CorrectAnswer: q.Answer,
					UserAnswer:    userAns,
				}
				if srcID != "" {
					wa.SourceID = &srcID
				}
				wrongAnswers = append(wrongAnswers, wa)
				wrongQuestions = append(wrongQuestions, gin.H{
					"question_id":    q.ID,
					"type":           q.Type,
					"question":       q.Question,
					"correct_answer": q.Answer,
					"user_answer":    userAns,
					"explanation":    q.Explanation,
					"jlpt_level":     q.JLPTLevel,
					"topic":          q.Topic,
				})
			}
		}
		sectionCorrect[s.Name] = sc
		sectionTotal[s.Name] = st
		sectionScores[s.Name] = formatScore(sc, st)
	}

	// Persist.
	if err := h.repo.CompleteSession(session.ID, totalCorrect, totalQuestions, sectionScores); err != nil {
		response.Error(c, http.StatusInternalServerError, "保存成绩失败")
		return
	}
	if err := h.repo.SaveWrongAnswers(wrongAnswers); err != nil {
		// Non-fatal — don't fail the submit if wrong-answer logging fails.
		_ = err
	}

	// Gamification: award points for completing a mock exam.
	if h.gamificationSvc != nil {
		h.gamificationSvc.RecordAction(session.UserID, "take_mock_exam")
	}

	// Weak-point analysis: sections with < 60% correct.
	var weakPoints []gin.H
	for _, s := range exam.Sections {
		st := sectionTotal[s.Name]
		if st == 0 {
			continue
		}
		pct := float64(sectionCorrect[s.Name]) / float64(st)
		if pct < 0.6 {
			weakPoints = append(weakPoints, gin.H{
				"section": s.Name,
				"label":   s.Label,
				"score":   formatScore(sectionCorrect[s.Name], st),
				"percent": int(pct * 100),
			})
		}
	}

	response.Success(c, gin.H{
		"session_id":       session.ID,
		"exam_type":        session.ExamType,
		"level":            session.Level,
		"total_questions":  totalQuestions,
		"correct_count":    totalCorrect,
		"score_percent":    percent(totalCorrect, totalQuestions),
		"section_scores":   sectionScores,
		"weak_points":      weakPoints,
		"wrong_questions":  wrongQuestions,
	})
}

// GetWrongNotebook returns GET /api/mockexam/wrong — the user's 错题本.
func (h *Handler) GetWrongNotebook(c *gin.Context) {
	userID := c.GetInt64("userID")
	wrongs, err := h.repo.ListWrongAnswers(userID, 100)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "查询错题本失败")
		return
	}
	response.Success(c, gin.H{"wrong_answers": wrongs, "count": len(wrongs)})
}

// GetHistory returns GET /api/mockexam/history — past exam sessions.
func (h *Handler) GetHistory(c *gin.Context) {
	userID := c.GetInt64("userID")
	sessions, err := h.repo.ListSessions(userID, 20)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "查询历史记录失败")
		return
	}
	response.Success(c, gin.H{"sessions": sessions, "count": len(sessions)})
}

// ── Middleware: extract session_id from path param ──────────────────────────

// SessionIDMiddleware parses the session_id path param into the gin context
// so handlers can read it via c.GetInt64("session_id_param").
func SessionIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := parseIntParam(c, "session_id")
		if err != nil {
			response.BadRequest(c, "session_id 必须是数字")
			c.Abort()
			return
		}
		c.Set("session_id_param", id)
		c.Next()
	}
}

func parseIntParam(c *gin.Context, key string) (int64, error) {
	v := c.Param(key)
	var id int64
	_, err := fmt.Sscanf(v, "%d", &id)
	return id, err
}

func formatScore(correct, total int) string {
	return fmt.Sprintf("%d/%d", correct, total)
}

func percent(correct, total int) int {
	if total == 0 {
		return 0
	}
	return correct * 100 / total
}
