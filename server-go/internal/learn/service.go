package learn

import (
	"strings"

	"github.com/xinchao/server-go/internal/flashcard"
	"github.com/xinchao/server-go/internal/gamification"
	"github.com/xinchao/server-go/internal/grammar"
	"github.com/xinchao/server-go/internal/memory"
	"github.com/xinchao/server-go/internal/membership"
)

// Languages supported by the learning path.
var Languages = []string{"vi", "ja", "en"}

// ModuleProgress represents one step on the user's learning path.
type ModuleProgress struct {
	Key      string `json:"key"`
	Title    string `json:"title"`
	Language string `json:"language"`
	Route    string `json:"route"`
	Icon     string `json:"icon"`
	Progress int    `json:"progress"` // 0–100
	Status   string `json:"status"`   // not_started / in_progress / completed
}

// Recommendation is the module the user should tackle next.
type Recommendation struct {
	ModuleKey string `json:"module_key"`
	Title     string `json:"title"`
	Reason    string `json:"reason"`
	Route     string `json:"route"`
	Color     string `json:"color"`
}

// TaskProgress mirrors a subset of gamification.DailyTask for the path response.
type TaskProgress struct {
	Type      string `json:"type"`
	Target    int    `json:"target"`
	Progress  int    `json:"progress"`
	Completed bool   `json:"completed"`
	Reward    int    `json:"reward"`
}

// TodayTodo aggregates what the user should do today across modules.
type TodayTodo struct {
	FlashcardDue int          `json:"flashcard_due"`
	GrammarDue   int          `json:"grammar_due"`
	Tasks        []TaskProgress `json:"tasks"`
}

// WeakPoint is a detected knowledge gap with a recommended remediation.
type WeakPoint struct {
	Topic              string `json:"topic"`
	Description        string `json:"description"`
	RecommendedGrammar string `json:"recommended_grammar_id,omitempty"`
}

// LearningPath is the response of GET /api/learn/path.
type LearningPath struct {
	CompletedModules []ModuleProgress `json:"completed_modules"`
	RecommendedNext  Recommendation   `json:"recommended_next"`
	TodayTodo        TodayTodo        `json:"today_todo"`
	WeakPoints       []WeakPoint      `json:"weak_points"`
}

// CumulativeStatsReader exposes the cumulative counters we need.
// membership.Repository satisfies this.
type CumulativeStatsReader interface {
	GetAllCumulativeStats(userID int64) (membership.CumulativeStats, error)
}

// GrammarProgressReader returns the count of distinct grammar points the user
// has reviewed for a given language.
type GrammarProgressReader interface {
	CountReviewedByLang(userID int64, lang string) (int64, error)
}

// GrammarDueCounter returns the number of grammar points due for review.
type GrammarDueCounter interface {
	GrammarDueCount(userID int64) (int64, error)
}

// Service aggregates cross-module learning data into a unified path.
type Service struct {
	flashcardRepo   *flashcard.Repository
	grammarProgress GrammarProgressReader
	grammarDue      GrammarDueCounter
	gamificationSvc *gamification.Service
	memorySvc       *memory.Service
	cumReader       CumulativeStatsReader
}

func NewService(
	flashcardRepo *flashcard.Repository,
	grammarProgress GrammarProgressReader,
	gamificationSvc *gamification.Service,
	memorySvc *memory.Service,
	cumReader CumulativeStatsReader,
) *Service {
	return &Service{
		flashcardRepo:   flashcardRepo,
		grammarProgress: grammarProgress,
		gamificationSvc: gamificationSvc,
		memorySvc:       memorySvc,
		cumReader:       cumReader,
	}
}

// SetGrammarDueCounter attaches the grammar-due counter (typically the
// grammar.Service, which implements GrammarDueCounter). Called from main.go.
func (s *Service) SetGrammarDueCounter(d GrammarDueCounter) {
	s.grammarDue = d
}

// moduleDef is the static definition of a learning-path step.
type moduleDef struct {
	key     string
	title   string
	lang    string
	route   string
	icon    string
	color   string
	compute func(userID int64, cs membership.CumulativeStats, s *Service) (progress int, status string)
}

// modules defines the canonical learning-path order. Alphabet first, then
// grammar, then flashcards, then conversation — repeated per language.
func modules() []moduleDef {
	return []moduleDef{
		{
			key: "alphabet_vi", title: "越南语字母与声调", lang: "vi",
			route: "/learn/alphabet?lang=vi", icon: "ơ", color: "#10B981",
			compute: func(_ int64, cs membership.CumulativeStats, _ *Service) (int, string) {
				if cs.AlphabetCompletedVI {
					return 100, "completed"
				}
				return 0, "not_started"
			},
		},
		{
			key: "alphabet_ja", title: "日语五十音", lang: "ja",
			route: "/learn/alphabet?lang=ja", icon: "あ", color: "#10B981",
			compute: func(_ int64, cs membership.CumulativeStats, _ *Service) (int, string) {
				if cs.AlphabetCompletedJA {
					return 100, "completed"
				}
				return 0, "not_started"
			},
		},
		{
			key: "grammar_vi", title: "越南语核心语法", lang: "vi",
			route: "/learn/grammar?lang=vi", icon: "是", color: "#3B82F6",
			compute: func(userID int64, _ membership.CumulativeStats, s *Service) (int, string) {
				return grammarModuleProgress(userID, "vi", s)
			},
		},
		{
			key: "grammar_ja", title: "日语核心语法", lang: "ja",
			route: "/learn/grammar?lang=ja", icon: "は", color: "#3B82F6",
			compute: func(userID int64, _ membership.CumulativeStats, s *Service) (int, string) {
				return grammarModuleProgress(userID, "ja", s)
			},
		},
		{
			key: "grammar_en", title: "英语核心语法", lang: "en",
			route: "/learn/grammar?lang=en", icon: "be", color: "#3B82F6",
			compute: func(userID int64, _ membership.CumulativeStats, s *Service) (int, string) {
				return grammarModuleProgress(userID, "en", s)
			},
		},
		{
			key: "flashcard_vi", title: "越南语词汇闪卡", lang: "vi",
			route: "/learn/flashcards?lang=vi", icon: "語", color: "#F59E0B",
			compute: func(userID int64, _ membership.CumulativeStats, s *Service) (int, string) {
				return flashcardModuleProgress(userID, "vi", s)
			},
		},
		{
			key: "flashcard_ja", title: "日语词汇闪卡", lang: "ja",
			route: "/learn/flashcards?lang=ja", icon: "語", color: "#F59E0B",
			compute: func(userID int64, _ membership.CumulativeStats, s *Service) (int, string) {
				return flashcardModuleProgress(userID, "ja", s)
			},
		},
		{
			key: "flashcard_en", title: "英语词汇闪卡", lang: "en",
			route: "/learn/flashcards?lang=en", icon: "word", color: "#F59E0B",
			compute: func(userID int64, _ membership.CumulativeStats, s *Service) (int, string) {
				return flashcardModuleProgress(userID, "en", s)
			},
		},
		{
			key: "conversation", title: "AI 情景对话实战", lang: "",
			route: "/scenes", icon: "話", color: "#8B5CF6",
			compute: func(_ int64, cs membership.CumulativeStats, _ *Service) (int, string) {
				n := cs.TotalConversations
				if n == 0 {
					return 0, "not_started"
				}
				// Cap at 10 conversations for "completed".
				p := int(n * 10)
				if p > 100 {
					p = 100
				}
				if p >= 100 {
					return 100, "completed"
				}
				return p, "in_progress"
			},
		},
	}
}

func statusFromProgress(p int) string {
	if p == 0 {
		return "not_started"
	}
	if p >= 100 {
		return "completed"
	}
	return "in_progress"
}

// grammarModuleProgress computes learned points / total catalog points for lang.
func grammarModuleProgress(userID int64, lang string, s *Service) (int, string) {
	total := len(grammar.List(lang))
	if total == 0 {
		return 0, "not_started"
	}
	learned, err := s.grammarProgress.CountReviewedByLang(userID, lang)
	if err != nil || learned == 0 {
		return 0, "not_started"
	}
	p := int(float64(learned) / float64(total) * 100)
	if p > 100 {
		p = 100
	}
	return p, statusFromProgress(p)
}

// flashcardModuleProgress aggregates learned_cards / total_cards across all
// prebuilt decks of the given language.
func flashcardModuleProgress(userID int64, lang string, s *Service) (int, string) {
	decks, err := s.flashcardRepo.ListDecks(lang)
	if err != nil || len(decks) == 0 {
		return 0, "not_started"
	}
	deckIDs := make([]int64, 0, len(decks))
	totalCards, learnedCards := 0, 0
	for _, d := range decks {
		if !d.IsPrebuilt {
			continue
		}
		deckIDs = append(deckIDs, d.ID)
		totalCards += d.TotalCards
	}
	if len(deckIDs) == 0 {
		return 0, "not_started"
	}
	stats, _ := s.flashcardRepo.BatchDeckStats(userID, deckIDs)
	for _, st := range stats {
		learnedCards += st.LearnedCards
	}
	if totalCards == 0 {
		return 0, "not_started"
	}
	p := int(float64(learnedCards) / float64(totalCards) * 100)
	if p > 100 {
		p = 100
	}
	return p, statusFromProgress(p)
}

// GetLearningPath builds the unified learning path for a user.
func (s *Service) GetLearningPath(userID int64) (*LearningPath, error) {
	cs, err := s.cumReader.GetAllCumulativeStats(userID)
	if err != nil {
		return nil, err
	}

	// 1. Module progress.
	defs := modules()
	completed := make([]ModuleProgress, 0, len(defs))
	var firstIncomplete *moduleDef
	for i := range defs {
		m := &defs[i]
		progress, status := m.compute(userID, cs, s)
		completed = append(completed, ModuleProgress{
			Key:      m.key,
			Title:    m.title,
			Language: m.lang,
			Route:    m.route,
			Icon:     m.icon,
			Progress: progress,
			Status:   status,
		})
		if status != "completed" && firstIncomplete == nil {
			firstIncomplete = m
		}
	}

	// 2. Recommended next step.
	rec := Recommendation{
		ModuleKey: "alphabet_vi",
		Title:     "越南语字母与声调",
		Reason:    "从越南语字母开始，打好发音基础",
		Route:     "/learn/alphabet?lang=vi",
		Color:     "#10B981",
	}
	if firstIncomplete != nil {
		rec = Recommendation{
			ModuleKey: firstIncomplete.key,
			Title:     firstIncomplete.title,
			Reason:    recommendReason(firstIncomplete.key),
			Route:     firstIncomplete.route,
			Color:     firstIncomplete.color,
		}
	}

	// 3. Today's todo.
	todo, err := s.computeTodayTodo(userID)
	if err != nil {
		return nil, err
	}

	// 4. Weak-point detection.
	weaknesses, err := s.detectWeakPoints(userID)
	if err != nil {
		return nil, err
	}

	return &LearningPath{
		CompletedModules: completed,
		RecommendedNext:  rec,
		TodayTodo:        todo,
		WeakPoints:       weaknesses,
	}, nil
}

func (s *Service) computeTodayTodo(userID int64) (TodayTodo, error) {
	var todo TodayTodo

	// Flashcard due count across all prebuilt decks.
	decks, err := s.flashcardRepo.ListDecks("")
	if err == nil {
		deckIDs := make([]int64, 0, len(decks))
		for _, d := range decks {
			if d.IsPrebuilt {
				deckIDs = append(deckIDs, d.ID)
			}
		}
		stats, _ := s.flashcardRepo.BatchDeckStats(userID, deckIDs)
		for _, st := range stats {
			todo.FlashcardDue += st.DueCards
		}
	}

	// Grammar due count (best-effort).
	if s.grammarDue != nil {
		n, err := s.grammarDue.GrammarDueCount(userID)
		if err == nil {
			todo.GrammarDue = int(n)
		}
	}

	// Daily task progress.
	if s.gamificationSvc != nil {
		tasks, err := s.gamificationSvc.GetDailyTasks(userID)
		if err == nil {
			for _, t := range tasks {
				todo.Tasks = append(todo.Tasks, TaskProgress{
					Type:      t.TaskType,
					Target:    t.Target,
					Progress:  t.Progress,
					Completed: t.Completed,
					Reward:    t.Reward,
				})
			}
		}
	}

	return todo, nil
}

// detectWeakPoints reads the learning profile's weaknesses text and matches
// keywords against grammar topics to produce actionable recommendations.
func (s *Service) detectWeakPoints(userID int64) ([]WeakPoint, error) {
	var out []WeakPoint

	profile, err := s.memorySvc.GetProfile(userID)
	if err != nil {
		return out, nil // best-effort; absence of a profile is not an error
	}
	if profile == nil || strings.TrimSpace(profile.Weaknesses) == "" {
		return out, nil
	}

	wl := strings.ToLower(profile.Weaknesses)

	// keyword → grammar_id. Matches both English and Chinese keywords.
	topicMap := map[string]struct {
		grammarID string
		topic     string
	}{
		"classifier": {"vi-classifier", "量词"},
		"量词":       {"vi-classifier", "量词"},
		"tense":      {"vi-tense", "时态"},
		"时态":       {"vi-tense", "时态"},
		"negation":   {"vi-negation", "否定"},
		"否定":       {"vi-negation", "否定"},
		"particle":   {"ja-particles", "助词"},
		"助词":       {"ja-particles", "助词"},
		"conjugat":   {"ja-verb-conjugation", "动词变形"},
		"动词变形":     {"ja-verb-conjugation", "动词变形"},
		"word order": {"vi-word-order", "语序"},
		"语序":       {"vi-word-order", "语序"},
		"comparison": {"vi-comparison", "比较"},
		"比较":       {"vi-comparison", "比较"},
		"plural":     {"vi-plural", "复数"},
		"复数":       {"vi-plural", "复数"},
		"possess":    {"vi-possession", "所属"},
		"所有格":      {"vi-possession", "所属"},
		"question":   {"vi-questions", "疑问词"},
		"疑问":       {"vi-questions", "疑问词"},
		"preposition": {"vi-prepositions", "介词"},
		"介词":        {"vi-prepositions", "介词"},
		"conditional": {"vi-conditional", "条件句"},
		"条件":        {"vi-conditional", "条件句"},
		"modal":      {"vi-modal", "情态动词"},
		"情态":       {"vi-modal", "情态动词"},
		"conjunction": {"vi-conjunctions", "连词"},
		"连词":        {"vi-conjunctions", "连词"},
		"adverb":     {"vi-adverbs", "副词"},
		"副词":       {"vi-adverbs", "副词"},
		"tone":       {"vi-tones-advanced", "声调"},
		"声调":       {"vi-tones-advanced", "声调"},
	}

	seen := map[string]bool{}
	for keyword, info := range topicMap {
		if strings.Contains(wl, keyword) && !seen[info.grammarID] {
			seen[info.grammarID] = true
			out = append(out, WeakPoint{
				Topic:              info.topic,
				Description:        extractSnippet(profile.Weaknesses, keyword),
				RecommendedGrammar: info.grammarID,
			})
		}
	}
	return out, nil
}

// extractSnippet returns up to ~40 chars of context around the first occurrence
// of keyword in the weaknesses text.
func extractSnippet(text, keyword string) string {
	idx := strings.Index(strings.ToLower(text), strings.ToLower(keyword))
	if idx < 0 {
		return ""
	}
	start := idx - 10
	if start < 0 {
		start = 0
	}
	end := idx + 40
	if end > len(text) {
		end = len(text)
	}
	s := text[start:end]
	if start > 0 {
		s = "…" + s
	}
	if end < len(text) {
		s = s + "…"
	}
	return s
}

func recommendReason(key string) string {
	switch key {
	case "alphabet_vi":
		return "从越南语字母开始，打好发音基础"
	case "alphabet_ja":
		return "掌握五十音是日语学习的第一步"
	case "grammar_vi":
		return "字母已掌握，建议开始基础语法"
	case "grammar_ja":
		return "建议系统学习日语语法结构"
	case "grammar_en":
		return "建议系统学习英语语法结构"
	case "flashcard_vi", "flashcard_ja", "flashcard_en":
		return "通过间隔重复高效积累词汇"
	case "conversation":
		return "在真实场景中练习，即时纠错提升表达"
	default:
		return "继续下一步学习"
	}
}
