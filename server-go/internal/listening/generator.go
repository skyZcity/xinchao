package listening

import (
	"math/rand"
	"strings"

	"github.com/xinchao/server-go/internal/flashcard"
	"github.com/xinchao/server-go/internal/grammar"
)

// Exercise types.
const (
	TypeMultipleChoice = "multiple_choice"
	TypeDictation      = "dictation"
)

// Exercise is a single listening-comprehension question.
type Exercise struct {
	Type        string   `json:"type"` // "multiple_choice" | "dictation"
	AudioText   string   `json:"audio_text"`   // text the user hears (feed to TTS)
	Question    string   `json:"question"`     // prompt shown to the user
	Options     []string `json:"options,omitempty"` // for multiple_choice (4 options incl. answer)
	Answer      string   `json:"answer"`         // correct answer text
	Explanation string   `json:"explanation"`    // shown after answering
	Source      string   `json:"source"`         // "grammar" | "flashcard"
}

// Generator produces listening exercises from the grammar catalog and
// flashcard decks without an LLM call — deterministic, fast, offline-friendly.
type Generator struct {
	flashcardRepo *flashcard.Repository
}

func NewGenerator(flashcardRepo *flashcard.Repository) *Generator {
	return &Generator{flashcardRepo: flashcardRepo}
}

// sentenceSource is a text paired with its meaning/translation and context.
type sentenceSource struct {
	text      string // the target-language sentence/word to be spoken
	meaning   string // native-language meaning
	context   string // grammar point title or deck title for explanation
	source    string // "grammar" | "flashcard"
}

// collectSources gathers candidate sentences from the grammar catalog and
// flashcard decks for the given language.
func (g *Generator) collectSources(lang string) []sentenceSource {
	var sources []sentenceSource

	// Grammar example sentences.
	for _, pt := range grammar.List(lang) {
		for _, ex := range pt.Examples {
			if ex.Target == "" {
				continue
			}
			sources = append(sources, sentenceSource{
				text:    ex.Target,
				meaning: ex.Chinese,
				context: pt.Title,
				source:  "grammar",
			})
		}
	}

	// Flashcard front_text + example sentences.
	decks, err := g.flashcardRepo.ListDecks(lang)
	if err == nil {
		for _, d := range decks {
			cards, err := g.flashcardRepo.ListCardsByDeck(d.ID, 500, 0)
			if err != nil {
				continue
			}
			for _, c := range cards {
				if c.FrontText != "" {
					sources = append(sources, sentenceSource{
						text:    c.FrontText,
						meaning: c.BackText,
						context: d.Title,
						source:  "flashcard",
					})
				}
				if c.ExampleSentence != "" {
					sources = append(sources, sentenceSource{
						text:    c.ExampleSentence,
						meaning: c.ExampleTranslation,
						context: d.Title,
						source:  "flashcard",
					})
				}
			}
		}
	}

	return dedupSources(sources)
}

func dedupSources(in []sentenceSource) []sentenceSource {
	seen := map[string]bool{}
	out := in[:0:0]
	for _, s := range in {
		k := strings.TrimSpace(strings.ToLower(s.text))
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, s)
	}
	return out
}

// Generate produces n listening exercises of the given type.
func (g *Generator) Generate(lang, typ string, n int) []Exercise {
	sources := g.collectSources(lang)
	if len(sources) < 4 {
		return nil // not enough material
	}

	// Shuffle sources for randomness.
	r := rand.New(rand.NewSource(42))
	r.Shuffle(len(sources), func(i, j int) {
		sources[i], sources[j] = sources[j], sources[i]
	})

	out := make([]Exercise, 0, n)
	for i := 0; i < len(sources) && len(out) < n; i++ {
		s := sources[i]
		switch typ {
		case TypeMultipleChoice:
			if ex, ok := g.multipleChoice(s, sources, i, r); ok {
				out = append(out, ex)
			}
		case TypeDictation:
			out = append(out, g.dictation(s))
		}
	}
	return out
}

// multipleChoice builds a "listen and pick the meaning" question.
// The user hears audio_text and chooses the correct native-language meaning.
func (g *Generator) multipleChoice(correct sentenceSource, pool []sentenceSource, idx int, r *rand.Rand) (Exercise, bool) {
	// Gather 3 distractors: other sources with a meaning, excluding the correct one.
	distractors := make([]string, 0, 3)
	for j, other := range pool {
		if j == idx {
			continue
		}
		if other.meaning == "" || other.meaning == correct.meaning {
			continue
		}
		distractors = append(distractors, other.meaning)
		if len(distractors) >= 6 {
			break
		}
	}
	if len(distractors) < 3 {
		return Exercise{}, false
	}

	// Pick 3 distinct distractors that don't equal the correct meaning.
	r.Shuffle(len(distractors), func(i, j int) {
		distractors[i], distractors[j] = distractors[j], distractors[i]
	})
	options := []string{correct.meaning}
	for _, d := range distractors {
		if d != correct.meaning {
			options = append(options, d)
			if len(options) == 4 {
				break
			}
		}
	}
	if len(options) < 4 {
		return Exercise{}, false
	}

	// Shuffle options so the answer isn't always first.
	r.Shuffle(len(options), func(i, j int) {
		options[i], options[j] = options[j], options[i]
	})

	return Exercise{
		Type:        TypeMultipleChoice,
		AudioText:   correct.text,
		Question:    "听录音，选择正确的意思",
		Options:     options,
		Answer:      correct.meaning,
		Explanation: correct.context,
		Source:      correct.source,
	}, true
}

// dictation builds a "listen and type what you hear" question.
func (g *Generator) dictation(s sentenceSource) Exercise {
	return Exercise{
		Type:        TypeDictation,
		AudioText:   s.text,
		Question:    "听录音，输入你听到的内容",
		Answer:      s.text,
		Explanation: s.meaning + " — " + s.context,
		Source:      s.source,
	}
}
