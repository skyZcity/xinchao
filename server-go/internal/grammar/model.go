package grammar

// GrammarPoint represents a single grammar lesson.
type GrammarPoint struct {
	ID          string           `json:"id"`
	Language    string           `json:"language"`
	Title       string           `json:"title"`
	Level       string           `json:"level"`
	JLPTLevel   string           `json:"jlpt_level"`
	Topic       string           `json:"topic"`
	Explanation string           `json:"explanation"`
	Pattern     string           `json:"pattern"`
	Examples    []GrammarExample `json:"examples"`
	Notes       string           `json:"notes"`
	RelatedIDs  []string         `json:"related_ids"`
	SortOrder   int              `json:"sort_order"`
}

// GrammarExample is a single example sentence for a grammar point.
type GrammarExample struct {
	Target      string `json:"target"`
	Chinese     string `json:"chinese"`
	Pinyin      string `json:"pinyin"`
	AudioKey    string `json:"audio_key"`
}
