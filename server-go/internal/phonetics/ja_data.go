package phonetics

// Japanese Hiragana + Katakana (五十音図).
var jaKana = []Letter{
	// === HIRAGANA (平仮名) ===

	// あ行 (a-row) — vowels
	{Char: "あ", Romanization: "a", IPA: "/a/", AudioKey: "ja-a", Group: "hiragana", SortOrder: 1},
	{Char: "い", Romanization: "i", IPA: "/i/", AudioKey: "ja-i", Group: "hiragana", SortOrder: 2},
	{Char: "う", Romanization: "u", IPA: "/ɯ/", AudioKey: "ja-u", Group: "hiragana", SortOrder: 3},
	{Char: "え", Romanization: "e", IPA: "/e/", AudioKey: "ja-e", Group: "hiragana", SortOrder: 4},
	{Char: "お", Romanization: "o", IPA: "/o/", AudioKey: "ja-o", Group: "hiragana", SortOrder: 5},

	// か行 (ka-row)
	{Char: "か", Romanization: "ka", IPA: "/ka/", AudioKey: "ja-ka", Group: "hiragana", SortOrder: 6},
	{Char: "き", Romanization: "ki", IPA: "/ki/", AudioKey: "ja-ki", Group: "hiragana", SortOrder: 7},
	{Char: "く", Romanization: "ku", IPA: "/kɯ/", AudioKey: "ja-ku", Group: "hiragana", SortOrder: 8},
	{Char: "け", Romanization: "ke", IPA: "/ke/", AudioKey: "ja-ke", Group: "hiragana", SortOrder: 9},
	{Char: "こ", Romanization: "ko", IPA: "/ko/", AudioKey: "ja-ko", Group: "hiragana", SortOrder: 10},

	// さ行 (sa-row)
	{Char: "さ", Romanization: "sa", IPA: "/sa/", AudioKey: "ja-sa", Group: "hiragana", SortOrder: 11},
	{Char: "し", Romanization: "shi", IPA: "/ɕi/", AudioKey: "ja-shi", Group: "hiragana", SortOrder: 12},
	{Char: "す", Romanization: "su", IPA: "/sɯ/", AudioKey: "ja-su", Group: "hiragana", SortOrder: 13},
	{Char: "せ", Romanization: "se", IPA: "/se/", AudioKey: "ja-se", Group: "hiragana", SortOrder: 14},
	{Char: "そ", Romanization: "so", IPA: "/so/", AudioKey: "ja-so", Group: "hiragana", SortOrder: 15},

	// た行 (ta-row)
	{Char: "た", Romanization: "ta", IPA: "/ta/", AudioKey: "ja-ta", Group: "hiragana", SortOrder: 16},
	{Char: "ち", Romanization: "chi", IPA: "/tɕi/", AudioKey: "ja-chi", Group: "hiragana", SortOrder: 17},
	{Char: "つ", Romanization: "tsu", IPA: "/tsɯ/", AudioKey: "ja-tsu", Group: "hiragana", SortOrder: 18},
	{Char: "て", Romanization: "te", IPA: "/te/", AudioKey: "ja-te", Group: "hiragana", SortOrder: 19},
	{Char: "と", Romanization: "to", IPA: "/to/", AudioKey: "ja-to", Group: "hiragana", SortOrder: 20},

	// な行 (na-row)
	{Char: "な", Romanization: "na", IPA: "/na/", AudioKey: "ja-na", Group: "hiragana", SortOrder: 21},
	{Char: "に", Romanization: "ni", IPA: "/ɲi/", AudioKey: "ja-ni", Group: "hiragana", SortOrder: 22},
	{Char: "ぬ", Romanization: "nu", IPA: "/nɯ/", AudioKey: "ja-nu", Group: "hiragana", SortOrder: 23},
	{Char: "ね", Romanization: "ne", IPA: "/ne/", AudioKey: "ja-ne", Group: "hiragana", SortOrder: 24},
	{Char: "の", Romanization: "no", IPA: "/no/", AudioKey: "ja-no", Group: "hiragana", SortOrder: 25},

	// は行 (ha-row)
	{Char: "は", Romanization: "ha", IPA: "/ha/", AudioKey: "ja-ha", Group: "hiragana", SortOrder: 26},
	{Char: "ひ", Romanization: "hi", IPA: "/çi/", AudioKey: "ja-hi", Group: "hiragana", SortOrder: 27},
	{Char: "ふ", Romanization: "fu", IPA: "/ɸɯ/", AudioKey: "ja-fu", Group: "hiragana", SortOrder: 28},
	{Char: "へ", Romanization: "he", IPA: "/he/", AudioKey: "ja-he", Group: "hiragana", SortOrder: 29},
	{Char: "ほ", Romanization: "ho", IPA: "/ho/", AudioKey: "ja-ho", Group: "hiragana", SortOrder: 30},

	// ま行 (ma-row)
	{Char: "ま", Romanization: "ma", IPA: "/ma/", AudioKey: "ja-ma", Group: "hiragana", SortOrder: 31},
	{Char: "み", Romanization: "mi", IPA: "/mi/", AudioKey: "ja-mi", Group: "hiragana", SortOrder: 32},
	{Char: "む", Romanization: "mu", IPA: "/mɯ/", AudioKey: "ja-mu", Group: "hiragana", SortOrder: 33},
	{Char: "め", Romanization: "me", IPA: "/me/", AudioKey: "ja-me", Group: "hiragana", SortOrder: 34},
	{Char: "も", Romanization: "mo", IPA: "/mo/", AudioKey: "ja-mo", Group: "hiragana", SortOrder: 35},

	// や行 (ya-row)
	{Char: "や", Romanization: "ya", IPA: "/ja/", AudioKey: "ja-ya", Group: "hiragana", SortOrder: 36},
	{Char: "ゆ", Romanization: "yu", IPA: "/jɯ/", AudioKey: "ja-yu", Group: "hiragana", SortOrder: 37},
	{Char: "よ", Romanization: "yo", IPA: "/jo/", AudioKey: "ja-yo", Group: "hiragana", SortOrder: 38},

	// ら行 (ra-row)
	{Char: "ら", Romanization: "ra", IPA: "/ɾa/", AudioKey: "ja-ra", Group: "hiragana", SortOrder: 39},
	{Char: "り", Romanization: "ri", IPA: "/ɾi/", AudioKey: "ja-ri", Group: "hiragana", SortOrder: 40},
	{Char: "る", Romanization: "ru", IPA: "/ɾɯ/", AudioKey: "ja-ru", Group: "hiragana", SortOrder: 41},
	{Char: "れ", Romanization: "re", IPA: "/ɾe/", AudioKey: "ja-re", Group: "hiragana", SortOrder: 42},
	{Char: "ろ", Romanization: "ro", IPA: "/ɾo/", AudioKey: "ja-ro", Group: "hiragana", SortOrder: 43},

	// わ行 (wa-row) + ん
	{Char: "わ", Romanization: "wa", IPA: "/wa/", AudioKey: "ja-wa", Group: "hiragana", SortOrder: 44},
	{Char: "を", Romanization: "wo", IPA: "/o/", AudioKey: "ja-wo", Group: "hiragana", SortOrder: 45},
	{Char: "ん", Romanization: "n", IPA: "/N/", AudioKey: "ja-n", Group: "hiragana", SortOrder: 46},

	// === KATAKANA (片仮名) ===

	// ア行 (a-row)
	{Char: "ア", Romanization: "a", IPA: "/a/", AudioKey: "ja-a", Group: "katakana", SortOrder: 47},
	{Char: "イ", Romanization: "i", IPA: "/i/", AudioKey: "ja-i", Group: "katakana", SortOrder: 48},
	{Char: "ウ", Romanization: "u", IPA: "/ɯ/", AudioKey: "ja-u", Group: "katakana", SortOrder: 49},
	{Char: "エ", Romanization: "e", IPA: "/e/", AudioKey: "ja-e", Group: "katakana", SortOrder: 50},
	{Char: "オ", Romanization: "o", IPA: "/o/", AudioKey: "ja-o", Group: "katakana", SortOrder: 51},

	// カ行 (ka-row)
	{Char: "カ", Romanization: "ka", IPA: "/ka/", AudioKey: "ja-ka", Group: "katakana", SortOrder: 52},
	{Char: "キ", Romanization: "ki", IPA: "/ki/", AudioKey: "ja-ki", Group: "katakana", SortOrder: 53},
	{Char: "ク", Romanization: "ku", IPA: "/kɯ/", AudioKey: "ja-ku", Group: "katakana", SortOrder: 54},
	{Char: "ケ", Romanization: "ke", IPA: "/ke/", AudioKey: "ja-ke", Group: "katakana", SortOrder: 55},
	{Char: "コ", Romanization: "ko", IPA: "/ko/", AudioKey: "ja-ko", Group: "katakana", SortOrder: 56},

	// サ行 (sa-row)
	{Char: "サ", Romanization: "sa", IPA: "/sa/", AudioKey: "ja-sa", Group: "katakana", SortOrder: 57},
	{Char: "シ", Romanization: "shi", IPA: "/ɕi/", AudioKey: "ja-shi", Group: "katakana", SortOrder: 58},
	{Char: "ス", Romanization: "su", IPA: "/sɯ/", AudioKey: "ja-su", Group: "katakana", SortOrder: 59},
	{Char: "セ", Romanization: "se", IPA: "/se/", AudioKey: "ja-se", Group: "katakana", SortOrder: 60},
	{Char: "ソ", Romanization: "so", IPA: "/so/", AudioKey: "ja-so", Group: "katakana", SortOrder: 61},

	// タ行 (ta-row)
	{Char: "タ", Romanization: "ta", IPA: "/ta/", AudioKey: "ja-ta", Group: "katakana", SortOrder: 62},
	{Char: "チ", Romanization: "chi", IPA: "/tɕi/", AudioKey: "ja-chi", Group: "katakana", SortOrder: 63},
	{Char: "ツ", Romanization: "tsu", IPA: "/tsɯ/", AudioKey: "ja-tsu", Group: "katakana", SortOrder: 64},
	{Char: "テ", Romanization: "te", IPA: "/te/", AudioKey: "ja-te", Group: "katakana", SortOrder: 65},
	{Char: "ト", Romanization: "to", IPA: "/to/", AudioKey: "ja-to", Group: "katakana", SortOrder: 66},

	// ナ行 (na-row)
	{Char: "ナ", Romanization: "na", IPA: "/na/", AudioKey: "ja-na", Group: "katakana", SortOrder: 67},
	{Char: "ニ", Romanization: "ni", IPA: "/ɲi/", AudioKey: "ja-ni", Group: "katakana", SortOrder: 68},
	{Char: "ヌ", Romanization: "nu", IPA: "/nɯ/", AudioKey: "ja-nu", Group: "katakana", SortOrder: 69},
	{Char: "ネ", Romanization: "ne", IPA: "/ne/", AudioKey: "ja-ne", Group: "katakana", SortOrder: 70},
	{Char: "ノ", Romanization: "no", IPA: "/no/", AudioKey: "ja-no", Group: "katakana", SortOrder: 71},

	// ハ行 (ha-row)
	{Char: "ハ", Romanization: "ha", IPA: "/ha/", AudioKey: "ja-ha", Group: "katakana", SortOrder: 72},
	{Char: "ヒ", Romanization: "hi", IPA: "/çi/", AudioKey: "ja-hi", Group: "katakana", SortOrder: 73},
	{Char: "フ", Romanization: "fu", IPA: "/ɸɯ/", AudioKey: "ja-fu", Group: "katakana", SortOrder: 74},
	{Char: "ヘ", Romanization: "he", IPA: "/he/", AudioKey: "ja-he", Group: "katakana", SortOrder: 75},
	{Char: "ホ", Romanization: "ho", IPA: "/ho/", AudioKey: "ja-ho", Group: "katakana", SortOrder: 76},

	// マ行 (ma-row)
	{Char: "マ", Romanization: "ma", IPA: "/ma/", AudioKey: "ja-ma", Group: "katakana", SortOrder: 77},
	{Char: "ミ", Romanization: "mi", IPA: "/mi/", AudioKey: "ja-mi", Group: "katakana", SortOrder: 78},
	{Char: "ム", Romanization: "mu", IPA: "/mɯ/", AudioKey: "ja-mu", Group: "katakana", SortOrder: 79},
	{Char: "メ", Romanization: "me", IPA: "/me/", AudioKey: "ja-me", Group: "katakana", SortOrder: 80},
	{Char: "モ", Romanization: "mo", IPA: "/mo/", AudioKey: "ja-mo", Group: "katakana", SortOrder: 81},

	// ヤ行 (ya-row)
	{Char: "ヤ", Romanization: "ya", IPA: "/ja/", AudioKey: "ja-ya", Group: "katakana", SortOrder: 82},
	{Char: "ユ", Romanization: "yu", IPA: "/jɯ/", AudioKey: "ja-yu", Group: "katakana", SortOrder: 83},
	{Char: "ヨ", Romanization: "yo", IPA: "/jo/", AudioKey: "ja-yo", Group: "katakana", SortOrder: 84},

	// ラ行 (ra-row)
	{Char: "ラ", Romanization: "ra", IPA: "/ɾa/", AudioKey: "ja-ra", Group: "katakana", SortOrder: 85},
	{Char: "リ", Romanization: "ri", IPA: "/ɾi/", AudioKey: "ja-ri", Group: "katakana", SortOrder: 86},
	{Char: "ル", Romanization: "ru", IPA: "/ɾɯ/", AudioKey: "ja-ru", Group: "katakana", SortOrder: 87},
	{Char: "レ", Romanization: "re", IPA: "/ɾe/", AudioKey: "ja-re", Group: "katakana", SortOrder: 88},
	{Char: "ロ", Romanization: "ro", IPA: "/ɾo/", AudioKey: "ja-ro", Group: "katakana", SortOrder: 89},

	// ワ行 (wa-row) + ン
	{Char: "ワ", Romanization: "wa", IPA: "/wa/", AudioKey: "ja-wa", Group: "katakana", SortOrder: 90},
	{Char: "ヲ", Romanization: "wo", IPA: "/o/", AudioKey: "ja-wo", Group: "katakana", SortOrder: 91},
	{Char: "ン", Romanization: "n", IPA: "/N/", AudioKey: "ja-n", Group: "katakana", SortOrder: 92},
}
