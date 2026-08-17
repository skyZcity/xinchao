package phonetics

// Letter represents a single character or phoneme in the alphabet/phonics catalog.
type Letter struct {
	Char         string `json:"char"`
	Romanization string `json:"romanization"`
	IPA          string `json:"ipa"`
	AudioKey     string `json:"audio_key"`
	StrokeURL    string `json:"stroke_url,omitempty"`
	Group        string `json:"group"`
	SortOrder    int    `json:"sort_order"`
}

// Tone represents a tonal pattern (Vietnamese-specific).
type Tone struct {
	Number      int    `json:"number"`
	Name        string `json:"name"`
	Diacritic   string `json:"diacritic"`
	Description string `json:"description"`
	ExampleWord string `json:"example_word"`
	ExampleIPA  string `json:"example_ipa"`
	AudioKey    string `json:"audio_key"`
	SortOrder   int    `json:"sort_order"`
}

// Category is a section of the phonetics catalog (alphabet, tones, phonics).
type Category struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Items       any    `json:"items"`
}

// GetAlphabet returns the alphabet for a given language.
func GetAlphabet(lang string) *Category {
	switch lang {
	case "vi":
		return &Category{
			Key:         "alphabet",
			Name:        "越南语字母表",
			Description: "越南语使用拉丁字母，共29个字母",
			Items:       viAlphabet,
		}
	case "ja":
		return &Category{
			Key:         "alphabet",
			Name:        "五十音図",
			Description: "日语假名包含平假名和片假名各46个",
			Items:       jaKana,
		}
	case "en":
		return &Category{
			Key:         "phonics",
			Name:        "英语音标",
			Description: "英语44个音素 (IPA国际音标)",
			Items:       enPhonics,
		}
	default:
		return nil
	}
}

// GetTones returns the tone system for a given language.
// Returns nil for languages without lexical tones (Japanese, English).
func GetTones(lang string) *Category {
	switch lang {
	case "vi":
		return &Category{
			Key:         "tones",
			Name:        "六声调系统",
			Description: "越南语6个声调决定了词义",
			Items:       viTones,
		}
	default:
		return nil
	}
}

// kanaByGroup caches jaKana keyed by their Group field so GetKanaByScript is an
// O(1) map lookup instead of a linear scan over the entire kana catalog on
// every request. Populated once at init.
var kanaByGroup map[string][]Letter

func init() {
	m := make(map[string][]Letter)
	for _, k := range jaKana {
		m[k.Group] = append(m[k.Group], k)
	}
	kanaByGroup = m
}

// GetKanaByScript returns hiragana or katakana subsets for Japanese.
func GetKanaByScript(script string) []Letter {
	return kanaByGroup[script]
}
