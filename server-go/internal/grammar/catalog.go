package grammar

// catalog maps language codes to their grammar points.
var catalog = map[string][]GrammarPoint{
	"vi": viGrammarPoints,
	"ja": jaGrammarPoints,
	"en": enGrammarPoints,
}

// List returns all grammar points for a language, optionally filtered by level and topic.
func List(lang string) []GrammarPoint {
	points, ok := catalog[lang]
	if !ok {
		return nil
	}
	return append([]GrammarPoint(nil), points...)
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

// Get returns a single grammar point by language and ID.
func Get(lang, id string) *GrammarPoint {
	points, ok := catalog[lang]
	if !ok {
		return nil
	}
	for _, p := range points {
		if p.ID == id {
			return &p
		}
	}
	return nil
}

// SupportedLanguages returns the list of languages with grammar content.
func SupportedLanguages() []string {
	return []string{"vi", "ja", "en"}
}
