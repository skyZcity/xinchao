package phonetics

// Vietnamese 29-letter alphabet + vowel/consonant clusters.
var viAlphabet = []Letter{
	// Vowels (nguyên âm)
	{Char: "a", Romanization: "a", IPA: "/aː/", AudioKey: "vi-a", Group: "vowel", SortOrder: 1},
	{Char: "ă", Romanization: "ă", IPA: "/a/", AudioKey: "vi-ă", Group: "vowel", SortOrder: 2},
	{Char: "â", Romanization: "â", IPA: "/ə/", AudioKey: "vi-â", Group: "vowel", SortOrder: 3},
	{Char: "e", Romanization: "e", IPA: "/ɛ/", AudioKey: "vi-e", Group: "vowel", SortOrder: 4},
	{Char: "ê", Romanization: "ê", IPA: "/e/", AudioKey: "vi-ê", Group: "vowel", SortOrder: 5},
	{Char: "i", Romanization: "i", IPA: "/i/", AudioKey: "vi-i", Group: "vowel", SortOrder: 6},
	{Char: "o", Romanization: "o", IPA: "/ɔ/", AudioKey: "vi-o", Group: "vowel", SortOrder: 7},
	{Char: "ô", Romanization: "ô", IPA: "/o/", AudioKey: "vi-ô", Group: "vowel", SortOrder: 8},
	{Char: "ơ", Romanization: "ơ", IPA: "/əː/", AudioKey: "vi-ơ", Group: "vowel", SortOrder: 9},
	{Char: "u", Romanization: "u", IPA: "/u/", AudioKey: "vi-u", Group: "vowel", SortOrder: 10},
	{Char: "ư", Romanization: "ư", IPA: "/ɨ/", AudioKey: "vi-ư", Group: "vowel", SortOrder: 11},
	{Char: "y", Romanization: "y", IPA: "/i/", AudioKey: "vi-y", Group: "vowel", SortOrder: 12},

	// Consonants (phụ âm)
	{Char: "b", Romanization: "b", IPA: "/ɓ/", AudioKey: "vi-b", Group: "consonant", SortOrder: 13},
	{Char: "c", Romanization: "c", IPA: "/k/", AudioKey: "vi-c", Group: "consonant", SortOrder: 14},
	{Char: "d", Romanization: "d", IPA: "/z/", AudioKey: "vi-d", Group: "consonant", SortOrder: 15},
	{Char: "đ", Romanization: "đ", IPA: "/ɗ/", AudioKey: "vi-đ", Group: "consonant", SortOrder: 16},
	{Char: "g", Romanization: "g", IPA: "/ɣ/", AudioKey: "vi-g", Group: "consonant", SortOrder: 17},
	{Char: "h", Romanization: "h", IPA: "/h/", AudioKey: "vi-h", Group: "consonant", SortOrder: 18},
	{Char: "k", Romanization: "k", IPA: "/k/", AudioKey: "vi-k", Group: "consonant", SortOrder: 19},
	{Char: "l", Romanization: "l", IPA: "/l/", AudioKey: "vi-l", Group: "consonant", SortOrder: 20},
	{Char: "m", Romanization: "m", IPA: "/m/", AudioKey: "vi-m", Group: "consonant", SortOrder: 21},
	{Char: "n", Romanization: "n", IPA: "/n/", AudioKey: "vi-n", Group: "consonant", SortOrder: 22},
	{Char: "p", Romanization: "p", IPA: "/p/", AudioKey: "vi-p", Group: "consonant", SortOrder: 23},
	{Char: "q", Romanization: "q", IPA: "/k/", AudioKey: "vi-q", Group: "consonant", SortOrder: 24},
	{Char: "r", Romanization: "r", IPA: "/r/", AudioKey: "vi-r", Group: "consonant", SortOrder: 25},
	{Char: "s", Romanization: "s", IPA: "/ʂ/", AudioKey: "vi-s", Group: "consonant", SortOrder: 26},
	{Char: "t", Romanization: "t", IPA: "/t/", AudioKey: "vi-t", Group: "consonant", SortOrder: 27},
	{Char: "v", Romanization: "v", IPA: "/v/", AudioKey: "vi-v", Group: "consonant", SortOrder: 28},
	{Char: "x", Romanization: "x", IPA: "/s/", AudioKey: "vi-x", Group: "consonant", SortOrder: 29},

	// Vowel clusters (nguyên âm đôi/ba)
	{Char: "ai", Romanization: "ai", IPA: "/aːj/", AudioKey: "vi-ai", Group: "vowel-cluster", SortOrder: 30},
	{Char: "ao", Romanization: "ao", IPA: "/aːw/", AudioKey: "vi-ao", Group: "vowel-cluster", SortOrder: 31},
	{Char: "au", Romanization: "au", IPA: "/aw/", AudioKey: "vi-au", Group: "vowel-cluster", SortOrder: 32},
	{Char: "âu", Romanization: "âu", IPA: "/əw/", AudioKey: "vi-âu", Group: "vowel-cluster", SortOrder: 33},
	{Char: "ây", Romanization: "ây", IPA: "/əj/", AudioKey: "vi-ây", Group: "vowel-cluster", SortOrder: 34},
	{Char: "eo", Romanization: "eo", IPA: "/ɛw/", AudioKey: "vi-eo", Group: "vowel-cluster", SortOrder: 35},
	{Char: "êu", Romanization: "êu", IPA: "/ew/", AudioKey: "vi-êu", Group: "vowel-cluster", SortOrder: 36},
	{Char: "iê", Romanization: "iê", IPA: "/iə/", AudioKey: "vi-iê", Group: "vowel-cluster", SortOrder: 37},
	{Char: "oa", Romanization: "oa", IPA: "/wa/", AudioKey: "vi-oa", Group: "vowel-cluster", SortOrder: 38},
	{Char: "ôi", Romanization: "ôi", IPA: "/oj/", AudioKey: "vi-ôi", Group: "vowel-cluster", SortOrder: 39},
	{Char: "ui", Romanization: "ui", IPA: "/uj/", AudioKey: "vi-ui", Group: "vowel-cluster", SortOrder: 40},
	{Char: "uô", Romanization: "uô", IPA: "/uə/", AudioKey: "vi-uô", Group: "vowel-cluster", SortOrder: 41},
	{Char: "ươ", Romanization: "ươ", IPA: "/ɨə/", AudioKey: "vi-ươ", Group: "vowel-cluster", SortOrder: 42},

	// Consonant clusters (phụ âm ghép)
	{Char: "ch", Romanization: "ch", IPA: "/c/", AudioKey: "vi-ch", Group: "consonant-cluster", SortOrder: 43},
	{Char: "gh", Romanization: "gh", IPA: "/ɣ/", AudioKey: "vi-gh", Group: "consonant-cluster", SortOrder: 44},
	{Char: "gi", Romanization: "gi", IPA: "/z/", AudioKey: "vi-gi", Group: "consonant-cluster", SortOrder: 45},
	{Char: "kh", Romanization: "kh", IPA: "/x/", AudioKey: "vi-kh", Group: "consonant-cluster", SortOrder: 46},
	{Char: "ng", Romanization: "ng", IPA: "/ŋ/", AudioKey: "vi-ng", Group: "consonant-cluster", SortOrder: 47},
	{Char: "ngh", Romanization: "ngh", IPA: "/ŋ/", AudioKey: "vi-ngh", Group: "consonant-cluster", SortOrder: 48},
	{Char: "nh", Romanization: "nh", IPA: "/ɲ/", AudioKey: "vi-nh", Group: "consonant-cluster", SortOrder: 49},
	{Char: "ph", Romanization: "ph", IPA: "/f/", AudioKey: "vi-ph", Group: "consonant-cluster", SortOrder: 50},
	{Char: "th", Romanization: "th", IPA: "/tʰ/", AudioKey: "vi-th", Group: "consonant-cluster", SortOrder: 51},
	{Char: "tr", Romanization: "tr", IPA: "/ʈ/", AudioKey: "vi-tr", Group: "consonant-cluster", SortOrder: 52},
}

// Vietnamese 6 tones.
var viTones = []Tone{
	{Number: 1, Name: "thanh ngang", Diacritic: "◌", Description: "平声·中平调 (33)", ExampleWord: "ma", ExampleIPA: "/ma˧/", AudioKey: "vi-tone-1", SortOrder: 1},
	{Number: 2, Name: "thanh sắc", Diacritic: "◌́", Description: "锐声·高升调 (35)", ExampleWord: "má", ExampleIPA: "/ma˧˥/", AudioKey: "vi-tone-2", SortOrder: 2},
	{Number: 3, Name: "thanh huyền", Diacritic: "◌̀", Description: "玄声·低降调 (21)", ExampleWord: "mà", ExampleIPA: "/ma˨˩/", AudioKey: "vi-tone-3", SortOrder: 3},
	{Number: 4, Name: "thanh hỏi", Diacritic: "◌̉", Description: "问声·降升调 (313)", ExampleWord: "mả", ExampleIPA: "/ma˧˩˧/", AudioKey: "vi-tone-4", SortOrder: 4},
	{Number: 5, Name: "thanh ngã", Diacritic: "◌̃", Description: "跌声·中断升调 (3ˀ5)", ExampleWord: "mã", ExampleIPA: "/ma˧ˀ˥/", AudioKey: "vi-tone-5", SortOrder: 5},
	{Number: 6, Name: "thanh nặng", Diacritic: "◌̣", Description: "重声·低短调 (2ˀ1)", ExampleWord: "mạ", ExampleIPA: "/ma˨˩ʔ/", AudioKey: "vi-tone-6", SortOrder: 6},
}
