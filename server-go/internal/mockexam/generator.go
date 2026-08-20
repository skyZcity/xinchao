package mockexam

import (
	"fmt"
	"math/rand"

	"github.com/xinchao/server-go/internal/flashcard"
	"github.com/xinchao/server-go/internal/grammar"
)

// Question types.
const (
	TypeVocab     = "vocab"
	TypeGrammar   = "grammar"
	TypeReading   = "reading"
	TypeListening = "listening"
)

// Section names shown in the UI.
var sectionLabels = map[string]string{
	TypeVocab:     "词汇",
	TypeGrammar:   "语法",
	TypeReading:   "读解",
	TypeListening: "听解",
}

// SectionLabel returns the Chinese label for a section key.
func SectionLabel(key string) string {
	if l, ok := sectionLabels[key]; ok {
		return l
	}
	return key
}

// Question is one multiple-choice question in a mock exam.
type Question struct {
	ID          string   `json:"id"`           // unique within a session
	Type        string   `json:"type"`         // vocab | grammar | reading | listening
	Question    string   `json:"question"`     // prompt shown to the user
	Options     []string `json:"options"`      // 4 options, shuffled; one is Answer
	Answer      string   `json:"answer"`       // correct option text
	Explanation string   `json:"explanation"`  // shown after answering
	SourceID    string   `json:"source_id"`    // grammar point ID or "deck:{id}:card:{id}"
	JLPTLevel   string   `json:"jlpt_level"`   // e.g. "N5" — used for weak-point grouping
	Topic       string   `json:"topic"`        // grammar topic — used for weak-point grouping
}

// Section is one part of a mock exam (vocab / grammar / reading / listening).
type Section struct {
	Name      string     `json:"name"`      // section key
	Label     string     `json:"label"`     // Chinese label
	Questions []Question `json:"questions"`
}

// Exam is a fully-generated mock exam ready to be taken.
type Exam struct {
	ExamType string   `json:"exam_type"` // "jlpt" | "vstep"
	Level    string   `json:"level"`
	Language string   `json:"language"`
	Sections []Section `json:"sections"`
}

// Generator builds mock-exam questions deterministically from the grammar
// catalog and flashcard decks — no LLM call. The same (examType, level,
// language) always produces the same questions, so a session's questions can
// be regenerated on each section request without storing them in the DB.
type Generator struct {
	flashcardRepo *flashcard.Repository
	rng           *rand.Rand
}

func NewGenerator(flashcardRepo *flashcard.Repository) *Generator {
	return &Generator{
		flashcardRepo: flashcardRepo,
		rng:           rand.New(rand.NewSource(1)),
	}
}

// sentenceSource is a target-language text paired with its native meaning.
type sentenceSource struct {
	text    string // target-language sentence / word
	meaning string // native-language meaning
	context string // grammar title or deck title
	source  string // "grammar" | "flashcard"
	jlpt    string // JLPT/VSTEP level
	topic   string // grammar topic (for weak-point grouping)
}

// Generate returns a full mock exam for the given spec. Returns nil if the
// catalog doesn't have enough source material for the requested level.
func (g *Generator) Generate(examType, level, language string) *Exam {
	sources := g.collectSources(language, level)
	if len(sources) < 8 {
		return nil
	}

	sections := []Section{
		g.genVocab(sources),
		g.genGrammar(sources),
		g.genReading(sources),
		g.genListening(sources),
	}

	// Drop empty sections so the UI only shows what has questions.
	var kept []Section
	for _, s := range sections {
		if len(s.Questions) > 0 {
			kept = append(kept, s)
		}
	}
	if len(kept) == 0 {
		return nil
	}

	return &Exam{
		ExamType: examType,
		Level:    level,
		Language: language,
		Sections: kept,
	}
}

// collectSources gathers candidate sentences from the grammar catalog and
// flashcard decks for the given language, filtered by level when applicable.
func (g *Generator) collectSources(lang, level string) []sentenceSource {
	var sources []sentenceSource

	// Grammar example sentences.
	for _, pt := range grammar.List(lang) {
		if level != "" && pt.JLPTLevel != "" && pt.JLPTLevel != level {
			continue
		}
		for _, ex := range pt.Examples {
			if ex.Target == "" {
				continue
			}
			sources = append(sources, sentenceSource{
				text:    ex.Target,
				meaning: ex.Chinese,
				context: pt.Title,
				source:  "grammar",
				jlpt:    pt.JLPTLevel,
				topic:   pt.Topic,
			})
		}
	}

	// Flashcard front_text + example sentences.
	decks, err := g.flashcardRepo.ListDecks(lang)
	if err != nil {
		return sources
	}
	for _, d := range decks {
		cards, err := g.flashcardRepo.ListCardsByDeck(d.ID, 500, 0)
		if err != nil {
			continue
		}
		for _, c := range cards {
			if c.FrontText == "" {
				continue
			}
			meaning := c.BackText
			if c.ExampleTranslation != "" {
				meaning = c.ExampleTranslation
			}
			sources = append(sources, sentenceSource{
				text:    c.FrontText,
				meaning: meaning,
				context: d.Title,
				source:  "flashcard",
				jlpt:    level, // flashcards aren't JLPT-tagged; inherit exam level
				topic:   "vocabulary",
			})
			if c.ExampleSentence != "" {
				sources = append(sources, sentenceSource{
					text:    c.ExampleSentence,
					meaning: meaning,
					context: d.Title,
					source:  "flashcard",
					jlpt:    level,
					topic:   "vocabulary",
				})
			}
		}
	}

	return sources
}

// shuffle returns a shuffled copy.
func (g *Generator) shuffleString(a []string) []string {
	b := append([]string(nil), a...)
	g.rng.Shuffle(len(b), func(i, j int) { b[i], b[j] = b[j], b[i] })
	return b
}

func (g *Generator) pickN(a []string, n int) []string {
	sh := g.shuffleString(a)
	if len(sh) > n {
		sh = sh[:n]
	}
	return sh
}

// ── Vocab section ────────────────────────────────────────────────────────────

func (g *Generator) genVocab(sources []sentenceSource) Section {
	// Vocab questions: show the target text, pick the correct meaning.
	// Use flashcard-sourced entries preferentially (they're word-level).
	var vocab []sentenceSource
	for _, s := range sources {
		if s.source == "flashcard" && s.topic == "vocabulary" && len(s.text) <= 20 {
			vocab = append(vocab, s)
		}
	}
	// Fall back to any short source.
	if len(vocab) < 6 {
		for _, s := range sources {
			if len(s.text) <= 15 && s.meaning != "" {
				vocab = append(vocab, s)
			}
		}
	}

	allMeanings := uniqueMeanings(sources)
	const perSection = 12
	n := min(perSection, len(vocab))
	g.shuffleSlice(vocab)

	var qs []Question
	used := map[string]bool{}
	for i := 0; i < n && i < perSection; i++ {
		s := vocab[i]
		key := s.text + "::" + s.meaning
		if used[key] || s.meaning == "" {
			continue
		}
		used[key] = true

		distractors := g.pickDistractors(allMeanings, s.meaning, 3)
		opts := g.shuffleString(append(distractors, s.meaning))

		qs = append(qs, Question{
			ID:          fmt.Sprintf("vocab-%d", i),
			Type:        TypeVocab,
			Question:    fmt.Sprintf("「%s」的意思是？", s.text),
			Options:     opts,
			Answer:      s.meaning,
			Explanation: fmt.Sprintf("出自 %s", s.context),
			SourceID:    s.source,
			JLPTLevel:   s.jlpt,
			Topic:       s.topic,
		})
	}
	return Section{Name: TypeVocab, Label: sectionLabels[TypeVocab], Questions: qs}
}

// ── Grammar section ──────────────────────────────────────────────────────────

func (g *Generator) genGrammar(sources []sentenceSource) Section {
	// Grammar questions: fill-in-the-blank from grammar example sentences.
	var grammarSrc []sentenceSource
	for _, s := range sources {
		if s.source == "grammar" && s.meaning != "" {
			grammarSrc = append(grammarSrc, s)
		}
	}
	if len(grammarSrc) < 4 {
		return Section{Name: TypeGrammar, Label: sectionLabels[TypeGrammar]}
	}

	allMeanings := uniqueMeanings(sources)
	const perSection = 12
	g.shuffleSlice(grammarSrc)

	var qs []Question
	used := map[string]bool{}
	for i := 0; i < len(grammarSrc) && len(qs) < perSection; i++ {
		s := grammarSrc[i]
		blank, blankText := createBlank(s.text)
		if blank == s.text || blankText == "" {
			continue
		}
		key := s.text
		if used[key] {
			continue
		}
		used[key] = true

		// Distractors: other grammar patterns / particles / short meanings.
		distractors := g.pickDistractors(allMeanings, s.meaning, 3)
		// Prefer short pattern-like distractors for grammar.
		distractors = g.preferShort(distractors, 12)
		opts := g.shuffleString(append(distractors, s.meaning))

		qs = append(qs, Question{
			ID:          fmt.Sprintf("grammar-%d", i),
			Type:        TypeGrammar,
			Question:    fmt.Sprintf("填空：%s\n（提示：%s）", blank, s.context),
			Options:     opts,
			Answer:      s.meaning,
			Explanation: fmt.Sprintf("原句：%s — %s（被挖空：%s）", s.text, s.meaning, blankText),
			SourceID:    s.source,
			JLPTLevel:   s.jlpt,
			Topic:       s.topic,
		})
	}
	return Section{Name: TypeGrammar, Label: sectionLabels[TypeGrammar], Questions: qs}
}

// createBlank replaces 1-2 consecutive characters in text with "___".
// Returns the blanked text and the replaced substring.
func createBlank(text string) (blanked, replaced string) {
	runes := []rune(text)
	if len(runes) < 4 {
		return text, ""
	}
	start := rand.Intn(len(runes)-2) + 1
	length := 1
	if len(runes)-start >= 3 && rand.Intn(2) == 0 {
		length = 2
	}
	replaced = string(runes[start : start+length])
	before := string(runes[:start])
	after := string(runes[start+length:])
	blanked = before + "___" + after
	return blanked, replaced
}

// ── Reading section ──────────────────────────────────────────────────────────

func (g *Generator) genReading(sources []sentenceSource) Section {
	// Reading: show a target sentence, ask for its meaning.
	var reading []sentenceSource
	for _, s := range sources {
		if s.meaning != "" && len(s.text) >= 5 {
			reading = append(reading, s)
		}
	}
	if len(reading) < 4 {
		return Section{Name: TypeReading, Label: sectionLabels[TypeReading]}
	}

	allMeanings := uniqueMeanings(sources)
	const perSection = 12
	g.shuffleSlice(reading)

	var qs []Question
	used := map[string]bool{}
	for i := 0; i < len(reading) && len(qs) < perSection; i++ {
		s := reading[i]
		key := s.text
		if used[key] || s.meaning == "" {
			continue
		}
		used[key] = true

		distractors := g.pickDistractors(allMeanings, s.meaning, 3)
		opts := g.shuffleString(append(distractors, s.meaning))

		qs = append(qs, Question{
			ID:          fmt.Sprintf("reading-%d", i),
			Type:        TypeReading,
			Question:    fmt.Sprintf("阅读下面句子，选择正确的意思：\n「%s」", s.text),
			Options:     opts,
			Answer:      s.meaning,
			Explanation: fmt.Sprintf("出自 %s", s.context),
			SourceID:    s.source,
			JLPTLevel:   s.jlpt,
			Topic:       s.topic,
		})
	}
	return Section{Name: TypeReading, Label: sectionLabels[TypeReading], Questions: qs}
}

// ── Listening section ────────────────────────────────────────────────────────

func (g *Generator) genListening(sources []sentenceSource) Section {
	// Listening: audio_text → meaning (same as reading, but UI plays TTS).
	var listening []sentenceSource
	for _, s := range sources {
		if s.meaning != "" && len(s.text) >= 3 {
			listening = append(listening, s)
		}
	}
	if len(listening) < 4 {
		return Section{Name: TypeListening, Label: sectionLabels[TypeListening]}
	}

	allMeanings := uniqueMeanings(sources)
	const perSection = 12
	g.shuffleSlice(listening)

	var qs []Question
	used := map[string]bool{}
	for i := 0; i < len(listening) && len(qs) < perSection; i++ {
		s := listening[i]
		key := s.text
		if used[key] || s.meaning == "" {
			continue
		}
		used[key] = true

		distractors := g.pickDistractors(allMeanings, s.meaning, 3)
		opts := g.shuffleString(append(distractors, s.meaning))

		qs = append(qs, Question{
			ID:          fmt.Sprintf("listening-%d", i),
			Type:        TypeListening,
			Question:    fmt.Sprintf("听录音，选择正确的意思（点击 🔊 播放）："),
			Options:     opts,
			Answer:      s.meaning,
			Explanation: fmt.Sprintf("出自 %s", s.context),
			SourceID:    s.source,
			JLPTLevel:   s.jlpt,
			Topic:       s.topic,
		})
	}
	return Section{Name: TypeListening, Label: sectionLabels[TypeListening], Questions: qs}
}

// ── Helpers ──────────────────────────────────────────────────────────────────

// uniqueMeanings returns all distinct meaning strings across sources.
func uniqueMeanings(sources []sentenceSource) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range sources {
		if s.meaning != "" && !seen[s.meaning] {
			seen[s.meaning] = true
			out = append(out, s.meaning)
		}
	}
	return out
}

// pickDistractors returns n meaning strings different from correct.
func (g *Generator) pickDistractors(pool []string, correct string, n int) []string {
	var others []string
	for _, m := range pool {
		if m != correct {
			others = append(others, m)
		}
	}
	return g.pickN(others, n)
}

// preferShort keeps strings ≤ maxRunes long; returns them if there are enough,
// otherwise pads back to the original slice. Grammar distractors read better
// when they're concise pattern descriptions.
func (g *Generator) preferShort(opts []string, maxRunes int) []string {
	var short []string
	for _, o := range opts {
		if len([]rune(o)) <= maxRunes {
			short = append(short, o)
		}
	}
	if len(short) >= len(opts) {
		return opts
	}
	if len(short) > 0 {
		return short
	}
	return opts
}

func (g *Generator) shuffleSlice(a []sentenceSource) {
	g.rng.Shuffle(len(a), func(i, j int) { a[i], a[j] = a[j], a[i] })
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
