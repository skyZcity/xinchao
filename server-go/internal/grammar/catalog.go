package grammar

// catalog maps language codes to their grammar points.
var catalog = map[string][]GrammarPoint{
	"vi": viGrammarPoints,
	"ja": jaGrammarPoints,
	"en": enGrammarPoints,
}

// List returns all grammar points for a language, optionally filtered by level and topic.
// The returned slice is read-only static data — callers must not mutate it.
func List(lang string) []GrammarPoint {
	points, ok := catalog[lang]
	if !ok {
		return nil
	}
	return points
}

// ListFiltered returns grammar points filtered by level and/or topic.
// Empty string means no filter.
func ListFiltered(lang, level, topic string) []GrammarPoint {
	points, ok := catalog[lang]
	if !ok {
		return nil
	}
	var result []GrammarPoint
	for _, p := range points {
		if level != "" && p.Level != level {
			continue
		}
		if topic != "" && p.Topic != topic {
			continue
		}
		result = append(result, p)
	}
	return result
}

// byLangByID indexes the catalog by (language, ID) so Get is an O(1) map
// lookup instead of a linear scan on every exercise-generation request.
// Built once at init.
var byLangByID map[string]map[string]*GrammarPoint

func init() {
	m := make(map[string]map[string]*GrammarPoint, len(catalog))
	for lang, points := range catalog {
		inner := make(map[string]*GrammarPoint, len(points))
		for i := range points {
			inner[points[i].ID] = &points[i]
		}
		m[lang] = inner
	}
	byLangByID = m
}

// Get returns a single grammar point by language and ID.
func Get(lang, id string) *GrammarPoint {
	byLang, ok := byLangByID[lang]
	if !ok {
		return nil
	}
	return byLang[id]
}

// SupportedLanguages returns the list of languages with grammar content.
func SupportedLanguages() []string {
	return []string{"vi", "ja", "en"}
}
