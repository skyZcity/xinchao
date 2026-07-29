package phonetics

// English IPA phonemes (44 sounds).
var enPhonics = []Letter{
	// Short vowels
	{Char: "æ", Romanization: "short a", IPA: "/æ/", AudioKey: "en-ae", Group: "vowel-short", SortOrder: 1},
	{Char: "e", Romanization: "short e", IPA: "/e/", AudioKey: "en-e", Group: "vowel-short", SortOrder: 2},
	{Char: "ɪ", Romanization: "short i", IPA: "/ɪ/", AudioKey: "en-ih", Group: "vowel-short", SortOrder: 3},
	{Char: "ɒ", Romanization: "short o", IPA: "/ɒ/", AudioKey: "en-oh", Group: "vowel-short", SortOrder: 4},
	{Char: "ʌ", Romanization: "short u", IPA: "/ʌ/", AudioKey: "en-uh", Group: "vowel-short", SortOrder: 5},
	{Char: "ʊ", Romanization: "short oo", IPA: "/ʊ/", AudioKey: "en-uu", Group: "vowel-short", SortOrder: 6},
	{Char: "ə", Romanization: "schwa", IPA: "/ə/", AudioKey: "en-schwa", Group: "vowel-short", SortOrder: 7},

	// Long vowels
	{Char: "ɑː", Romanization: "long a", IPA: "/ɑː/", AudioKey: "en-ah", Group: "vowel-long", SortOrder: 8},
	{Char: "iː", Romanization: "long e", IPA: "/iː/", AudioKey: "en-ee", Group: "vowel-long", SortOrder: 9},
	{Char: "ɔː", Romanization: "long o", IPA: "/ɔː/", AudioKey: "en-aw", Group: "vowel-long", SortOrder: 10},
	{Char: "uː", Romanization: "long oo", IPA: "/uː/", AudioKey: "en-oo", Group: "vowel-long", SortOrder: 11},
	{Char: "ɜː", Romanization: "long er", IPA: "/ɜː/", AudioKey: "en-er", Group: "vowel-long", SortOrder: 12},

	// Diphthongs
	{Char: "eɪ", Romanization: "ay", IPA: "/eɪ/", AudioKey: "en-ay", Group: "diphthong", SortOrder: 13},
	{Char: "aɪ", Romanization: "eye", IPA: "/aɪ/", AudioKey: "en-eye", Group: "diphthong", SortOrder: 14},
	{Char: "ɔɪ", Romanization: "oy", IPA: "/ɔɪ/", AudioKey: "en-oy", Group: "diphthong", SortOrder: 15},
	{Char: "əʊ", Romanization: "oh", IPA: "/əʊ/", AudioKey: "en-oh", Group: "diphthong", SortOrder: 16},
	{Char: "aʊ", Romanization: "ow", IPA: "/aʊ/", AudioKey: "en-ow", Group: "diphthong", SortOrder: 17},
	{Char: "ɪə", Romanization: "ear", IPA: "/ɪə/", AudioKey: "en-ear", Group: "diphthong", SortOrder: 18},
	{Char: "eə", Romanization: "air", IPA: "/eə/", AudioKey: "en-air", Group: "diphthong", SortOrder: 19},
	{Char: "ʊə", Romanization: "ure", IPA: "/ʊə/", AudioKey: "en-ure", Group: "diphthong", SortOrder: 20},

	// Voiceless consonants
	{Char: "p", Romanization: "p", IPA: "/p/", AudioKey: "en-p", Group: "consonant-voiceless", SortOrder: 21},
	{Char: "t", Romanization: "t", IPA: "/t/", AudioKey: "en-t", Group: "consonant-voiceless", SortOrder: 22},
	{Char: "k", Romanization: "k", IPA: "/k/", AudioKey: "en-k", Group: "consonant-voiceless", SortOrder: 23},
	{Char: "f", Romanization: "f", IPA: "/f/", AudioKey: "en-f", Group: "consonant-voiceless", SortOrder: 24},
	{Char: "θ", Romanization: "th", IPA: "/θ/", AudioKey: "en-th", Group: "consonant-voiceless", SortOrder: 25},
	{Char: "s", Romanization: "s", IPA: "/s/", AudioKey: "en-s", Group: "consonant-voiceless", SortOrder: 26},
	{Char: "ʃ", Romanization: "sh", IPA: "/ʃ/", AudioKey: "en-sh", Group: "consonant-voiceless", SortOrder: 27},
	{Char: "tʃ", Romanization: "ch", IPA: "/tʃ/", AudioKey: "en-ch", Group: "consonant-voiceless", SortOrder: 28},

	// Voiced consonants
	{Char: "b", Romanization: "b", IPA: "/b/", AudioKey: "en-b", Group: "consonant-voiced", SortOrder: 29},
	{Char: "d", Romanization: "d", IPA: "/d/", AudioKey: "en-d", Group: "consonant-voiced", SortOrder: 30},
	{Char: "g", Romanization: "g", IPA: "/g/", AudioKey: "en-g", Group: "consonant-voiced", SortOrder: 31},
	{Char: "v", Romanization: "v", IPA: "/v/", AudioKey: "en-v", Group: "consonant-voiced", SortOrder: 32},
	{Char: "ð", Romanization: "th", IPA: "/ð/", AudioKey: "en-dh", Group: "consonant-voiced", SortOrder: 33},
	{Char: "z", Romanization: "z", IPA: "/z/", AudioKey: "en-z", Group: "consonant-voiced", SortOrder: 34},
	{Char: "ʒ", Romanization: "zh", IPA: "/ʒ/", AudioKey: "en-zh", Group: "consonant-voiced", SortOrder: 35},
	{Char: "dʒ", Romanization: "j", IPA: "/dʒ/", AudioKey: "en-j", Group: "consonant-voiced", SortOrder: 36},

	// Nasals
	{Char: "m", Romanization: "m", IPA: "/m/", AudioKey: "en-m", Group: "consonant-nasal", SortOrder: 37},
	{Char: "n", Romanization: "n", IPA: "/n/", AudioKey: "en-n", Group: "consonant-nasal", SortOrder: 38},
	{Char: "ŋ", Romanization: "ng", IPA: "/ŋ/", AudioKey: "en-ng", Group: "consonant-nasal", SortOrder: 39},

	// Liquids and glides
	{Char: "h", Romanization: "h", IPA: "/h/", AudioKey: "en-h", Group: "consonant-other", SortOrder: 40},
	{Char: "l", Romanization: "l", IPA: "/l/", AudioKey: "en-l", Group: "consonant-other", SortOrder: 41},
	{Char: "r", Romanization: "r", IPA: "/r/", AudioKey: "en-r", Group: "consonant-other", SortOrder: 42},
	{Char: "w", Romanization: "w", IPA: "/w/", AudioKey: "en-w", Group: "consonant-other", SortOrder: 43},
	{Char: "j", Romanization: "y", IPA: "/j/", AudioKey: "en-y", Group: "consonant-other", SortOrder: 44},
}
