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

	// === DAKUTEN (濁音) — Hiragana ===
	// が行 (ga-row)
	{Char: "が", Romanization: "ga", IPA: "/ɡa/", AudioKey: "ja-ga", Group: "hiragana", SortOrder: 93},
	{Char: "ぎ", Romanization: "gi", IPA: "/ɡi/", AudioKey: "ja-gi", Group: "hiragana", SortOrder: 94},
	{Char: "ぐ", Romanization: "gu", IPA: "/ɡɯ/", AudioKey: "ja-gu", Group: "hiragana", SortOrder: 95},
	{Char: "げ", Romanization: "ge", IPA: "/ɡe/", AudioKey: "ja-ge", Group: "hiragana", SortOrder: 96},
	{Char: "ご", Romanization: "go", IPA: "/ɡo/", AudioKey: "ja-go", Group: "hiragana", SortOrder: 97},
	// ざ行 (za-row)
	{Char: "ざ", Romanization: "za", IPA: "/za/", AudioKey: "ja-za", Group: "hiragana", SortOrder: 98},
	{Char: "じ", Romanization: "ji", IPA: "/dʑi/", AudioKey: "ja-ji", Group: "hiragana", SortOrder: 99},
	{Char: "ず", Romanization: "zu", IPA: "/zɯ/", AudioKey: "ja-zu", Group: "hiragana", SortOrder: 100},
	{Char: "ぜ", Romanization: "ze", IPA: "/ze/", AudioKey: "ja-ze", Group: "hiragana", SortOrder: 101},
	{Char: "ぞ", Romanization: "zo", IPA: "/zo/", AudioKey: "ja-zo", Group: "hiragana", SortOrder: 102},
	// だ行 (da-row)
	{Char: "だ", Romanization: "da", IPA: "/da/", AudioKey: "ja-da", Group: "hiragana", SortOrder: 103},
	{Char: "ぢ", Romanization: "di", IPA: "/dʑi/", AudioKey: "ja-di", Group: "hiragana", SortOrder: 104},
	{Char: "づ", Romanization: "du", IPA: "/dʑɯ/", AudioKey: "ja-du", Group: "hiragana", SortOrder: 105},
	{Char: "で", Romanization: "de", IPA: "/de/", AudioKey: "ja-de", Group: "hiragana", SortOrder: 106},
	{Char: "ど", Romanization: "do", IPA: "/do/", AudioKey: "ja-do", Group: "hiragana", SortOrder: 107},
	// ば行 (ba-row)
	{Char: "ば", Romanization: "ba", IPA: "/ba/", AudioKey: "ja-ba", Group: "hiragana", SortOrder: 108},
	{Char: "び", Romanization: "bi", IPA: "/bi/", AudioKey: "ja-bi", Group: "hiragana", SortOrder: 109},
	{Char: "ぶ", Romanization: "bu", IPA: "/bɯ/", AudioKey: "ja-bu", Group: "hiragana", SortOrder: 110},
	{Char: "べ", Romanization: "be", IPA: "/be/", AudioKey: "ja-be", Group: "hiragana", SortOrder: 111},
	{Char: "ぼ", Romanization: "bo", IPA: "/bo/", AudioKey: "ja-bo", Group: "hiragana", SortOrder: 112},

	// === HANDAKUTEN (半濁音) — Hiragana ===
	// ぱ行 (pa-row)
	{Char: "ぱ", Romanization: "pa", IPA: "/pa/", AudioKey: "ja-pa", Group: "hiragana", SortOrder: 113},
	{Char: "ぴ", Romanization: "pi", IPA: "/pi/", AudioKey: "ja-pi", Group: "hiragana", SortOrder: 114},
	{Char: "ぷ", Romanization: "pu", IPA: "/pɯ/", AudioKey: "ja-pu", Group: "hiragana", SortOrder: 115},
	{Char: "ぺ", Romanization: "pe", IPA: "/pe/", AudioKey: "ja-pe", Group: "hiragana", SortOrder: 116},
	{Char: "ぽ", Romanization: "po", IPA: "/po/", AudioKey: "ja-po", Group: "hiragana", SortOrder: 117},

	// === DAKUTEN (濁音) — Katakana ===
	// ガ行 (ga-row)
	{Char: "ガ", Romanization: "ga", IPA: "/ɡa/", AudioKey: "ja-ga", Group: "katakana", SortOrder: 118},
	{Char: "ギ", Romanization: "gi", IPA: "/ɡi/", AudioKey: "ja-gi", Group: "katakana", SortOrder: 119},
	{Char: "グ", Romanization: "gu", IPA: "/ɡɯ/", AudioKey: "ja-gu", Group: "katakana", SortOrder: 120},
	{Char: "ゲ", Romanization: "ge", IPA: "/ɡe/", AudioKey: "ja-ge", Group: "katakana", SortOrder: 121},
	{Char: "ゴ", Romanization: "go", IPA: "/ɡo/", AudioKey: "ja-go", Group: "katakana", SortOrder: 122},
	// ザ行 (za-row)
	{Char: "ザ", Romanization: "za", IPA: "/za/", AudioKey: "ja-za", Group: "katakana", SortOrder: 123},
	{Char: "ジ", Romanization: "ji", IPA: "/dʑi/", AudioKey: "ja-ji", Group: "katakana", SortOrder: 124},
	{Char: "ズ", Romanization: "zu", IPA: "/zɯ/", AudioKey: "ja-zu", Group: "katakana", SortOrder: 125},
	{Char: "ゼ", Romanization: "ze", IPA: "/ze/", AudioKey: "ja-ze", Group: "katakana", SortOrder: 126},
	{Char: "ゾ", Romanization: "zo", IPA: "/zo/", AudioKey: "ja-zo", Group: "katakana", SortOrder: 127},
	// ダ行 (da-row)
	{Char: "ダ", Romanization: "da", IPA: "/da/", AudioKey: "ja-da", Group: "katakana", SortOrder: 128},
	{Char: "ヂ", Romanization: "di", IPA: "/dʑi/", AudioKey: "ja-di", Group: "katakana", SortOrder: 129},
	{Char: "ヅ", Romanization: "du", IPA: "/dʑɯ/", AudioKey: "ja-du", Group: "katakana", SortOrder: 130},
	{Char: "デ", Romanization: "de", IPA: "/de/", AudioKey: "ja-de", Group: "katakana", SortOrder: 131},
	{Char: "ド", Romanization: "do", IPA: "/do/", AudioKey: "ja-do", Group: "katakana", SortOrder: 132},
	// バ行 (ba-row)
	{Char: "バ", Romanization: "ba", IPA: "/ba/", AudioKey: "ja-ba", Group: "katakana", SortOrder: 133},
	{Char: "ビ", Romanization: "bi", IPA: "/bi/", AudioKey: "ja-bi", Group: "katakana", SortOrder: 134},
	{Char: "ブ", Romanization: "bu", IPA: "/bɯ/", AudioKey: "ja-bu", Group: "katakana", SortOrder: 135},
	{Char: "ベ", Romanization: "be", IPA: "/be/", AudioKey: "ja-be", Group: "katakana", SortOrder: 136},
	{Char: "ボ", Romanization: "bo", IPA: "/bo/", AudioKey: "ja-bo", Group: "katakana", SortOrder: 137},

	// === HANDAKUTEN (半濁音) — Katakana ===
	// パ行 (pa-row)
	{Char: "パ", Romanization: "pa", IPA: "/pa/", AudioKey: "ja-pa", Group: "katakana", SortOrder: 138},
	{Char: "ピ", Romanization: "pi", IPA: "/pi/", AudioKey: "ja-pi", Group: "katakana", SortOrder: 139},
	{Char: "プ", Romanization: "pu", IPA: "/pɯ/", AudioKey: "ja-pu", Group: "katakana", SortOrder: 140},
	{Char: "ペ", Romanization: "pe", IPA: "/pe/", AudioKey: "ja-pe", Group: "katakana", SortOrder: 141},
	{Char: "ポ", Romanization: "po", IPA: "/po/", AudioKey: "ja-po", Group: "katakana", SortOrder: 142},

	// === YOON (拗音) — Hiragana ===
	{Char: "きゃ", Romanization: "kya", IPA: "/kʲa/", AudioKey: "ja-kya", Group: "hiragana", SortOrder: 143},
	{Char: "きゅ", Romanization: "kyu", IPA: "/kʲɯ/", AudioKey: "ja-kyu", Group: "hiragana", SortOrder: 144},
	{Char: "きょ", Romanization: "kyo", IPA: "/kʲo/", AudioKey: "ja-kyo", Group: "hiragana", SortOrder: 145},
	{Char: "しゃ", Romanization: "sha", IPA: "/ɕa/", AudioKey: "ja-sha", Group: "hiragana", SortOrder: 146},
	{Char: "しゅ", Romanization: "shu", IPA: "/ɕɯ/", AudioKey: "ja-shu", Group: "hiragana", SortOrder: 147},
	{Char: "しょ", Romanization: "sho", IPA: "/ɕo/", AudioKey: "ja-sho", Group: "hiragana", SortOrder: 148},
	{Char: "ちゃ", Romanization: "cha", IPA: "/tɕa/", AudioKey: "ja-cha", Group: "hiragana", SortOrder: 149},
	{Char: "ちゅ", Romanization: "chu", IPA: "/tɕɯ/", AudioKey: "ja-chu", Group: "hiragana", SortOrder: 150},
	{Char: "ちょ", Romanization: "cho", IPA: "/tɕo/", AudioKey: "ja-cho", Group: "hiragana", SortOrder: 151},
	{Char: "にゃ", Romanization: "nya", IPA: "/ɲa/", AudioKey: "ja-nya", Group: "hiragana", SortOrder: 152},
	{Char: "にゅ", Romanization: "nyu", IPA: "/ɲɯ/", AudioKey: "ja-nyu", Group: "hiragana", SortOrder: 153},
	{Char: "にょ", Romanization: "nyo", IPA: "/ɲo/", AudioKey: "ja-nyo", Group: "hiragana", SortOrder: 154},
	{Char: "ひゃ", Romanization: "hya", IPA: "/ça/", AudioKey: "ja-hya", Group: "hiragana", SortOrder: 155},
	{Char: "ひゅ", Romanization: "hyu", IPA: "/çɯ/", AudioKey: "ja-hyu", Group: "hiragana", SortOrder: 156},
	{Char: "ひょ", Romanization: "hyo", IPA: "/ço/", AudioKey: "ja-hyo", Group: "hiragana", SortOrder: 157},
	{Char: "みゃ", Romanization: "mya", IPA: "/mʲa/", AudioKey: "ja-mya", Group: "hiragana", SortOrder: 158},
	{Char: "みゅ", Romanization: "myu", IPA: "/mʲɯ/", AudioKey: "ja-myu", Group: "hiragana", SortOrder: 159},
	{Char: "みょ", Romanization: "myo", IPA: "/mʲo/", AudioKey: "ja-myo", Group: "hiragana", SortOrder: 160},
	{Char: "りゃ", Romanization: "rya", IPA: "/ɾʲa/", AudioKey: "ja-rya", Group: "hiragana", SortOrder: 161},
	{Char: "りゅ", Romanization: "ryu", IPA: "/ɾʲɯ/", AudioKey: "ja-ryu", Group: "hiragana", SortOrder: 162},
	{Char: "りょ", Romanization: "ryo", IPA: "/ɾʲo/", AudioKey: "ja-ryo", Group: "hiragana", SortOrder: 163},
	// Dakuten yoon
	{Char: "ぎゃ", Romanization: "gya", IPA: "/ɡʲa/", AudioKey: "ja-gya", Group: "hiragana", SortOrder: 164},
	{Char: "ぎゅ", Romanization: "gyu", IPA: "/ɡʲɯ/", AudioKey: "ja-gyu", Group: "hiragana", SortOrder: 165},
	{Char: "ぎょ", Romanization: "gyo", IPA: "/ɡʲo/", AudioKey: "ja-gyo", Group: "hiragana", SortOrder: 166},
	{Char: "じゃ", Romanization: "ja", IPA: "/dʑa/", AudioKey: "ja-ja", Group: "hiragana", SortOrder: 167},
	{Char: "じゅ", Romanization: "ju", IPA: "/dʑɯ/", AudioKey: "ja-ju", Group: "hiragana", SortOrder: 168},
	{Char: "じょ", Romanization: "jo", IPA: "/dʑo/", AudioKey: "ja-jo", Group: "hiragana", SortOrder: 169},
	{Char: "びゃ", Romanization: "bya", IPA: "/bʲa/", AudioKey: "ja-bya", Group: "hiragana", SortOrder: 170},
	{Char: "びゅ", Romanization: "byu", IPA: "/bʲɯ/", AudioKey: "ja-byu", Group: "hiragana", SortOrder: 171},
	{Char: "びょ", Romanization: "byo", IPA: "/bʲo/", AudioKey: "ja-byo", Group: "hiragana", SortOrder: 172},
	{Char: "ぴゃ", Romanization: "pya", IPA: "/pʲa/", AudioKey: "ja-pya", Group: "hiragana", SortOrder: 173},
	{Char: "ぴゅ", Romanization: "pyu", IPA: "/pʲɯ/", AudioKey: "ja-pyu", Group: "hiragana", SortOrder: 174},
	{Char: "ぴょ", Romanization: "pyo", IPA: "/pʲo/", AudioKey: "ja-pyo", Group: "hiragana", SortOrder: 175},

	// === YOON (拗音) — Katakana ===
	{Char: "キャ", Romanization: "kya", IPA: "/kʲa/", AudioKey: "ja-kya", Group: "katakana", SortOrder: 176},
	{Char: "キュ", Romanization: "kyu", IPA: "/kʲɯ/", AudioKey: "ja-kyu", Group: "katakana", SortOrder: 177},
	{Char: "キョ", Romanization: "kyo", IPA: "/kʲo/", AudioKey: "ja-kyo", Group: "katakana", SortOrder: 178},
	{Char: "シャ", Romanization: "sha", IPA: "/ɕa/", AudioKey: "ja-sha", Group: "katakana", SortOrder: 179},
	{Char: "シュ", Romanization: "shu", IPA: "/ɕɯ/", AudioKey: "ja-shu", Group: "katakana", SortOrder: 180},
	{Char: "ショ", Romanization: "sho", IPA: "/ɕo/", AudioKey: "ja-sho", Group: "katakana", SortOrder: 181},
	{Char: "チャ", Romanization: "cha", IPA: "/tɕa/", AudioKey: "ja-cha", Group: "katakana", SortOrder: 182},
	{Char: "チュ", Romanization: "chu", IPA: "/tɕɯ/", AudioKey: "ja-chu", Group: "katakana", SortOrder: 183},
	{Char: "チョ", Romanization: "cho", IPA: "/tɕo/", AudioKey: "ja-cho", Group: "katakana", SortOrder: 184},
	{Char: "ニャ", Romanization: "nya", IPA: "/ɲa/", AudioKey: "ja-nya", Group: "katakana", SortOrder: 185},
	{Char: "ニュ", Romanization: "nyu", IPA: "/ɲɯ/", AudioKey: "ja-nyu", Group: "katakana", SortOrder: 186},
	{Char: "ニョ", Romanization: "nyo", IPA: "/ɲo/", AudioKey: "ja-nyo", Group: "katakana", SortOrder: 187},
	{Char: "ヒャ", Romanization: "hya", IPA: "/ça/", AudioKey: "ja-hya", Group: "katakana", SortOrder: 188},
	{Char: "ヒュ", Romanization: "hyu", IPA: "/çɯ/", AudioKey: "ja-hyu", Group: "katakana", SortOrder: 189},
	{Char: "ヒョ", Romanization: "hyo", IPA: "/ço/", AudioKey: "ja-hyo", Group: "katakana", SortOrder: 190},
	{Char: "ミャ", Romanization: "mya", IPA: "/mʲa/", AudioKey: "ja-mya", Group: "katakana", SortOrder: 191},
	{Char: "ミュ", Romanization: "myu", IPA: "/mʲɯ/", AudioKey: "ja-myu", Group: "katakana", SortOrder: 192},
	{Char: "ミョ", Romanization: "myo", IPA: "/mʲo/", AudioKey: "ja-myo", Group: "katakana", SortOrder: 193},
	{Char: "リャ", Romanization: "rya", IPA: "/ɾʲa/", AudioKey: "ja-rya", Group: "katakana", SortOrder: 194},
	{Char: "リュ", Romanization: "ryu", IPA: "/ɾʲɯ/", AudioKey: "ja-ryu", Group: "katakana", SortOrder: 195},
	{Char: "リョ", Romanization: "ryo", IPA: "/ɾʲo/", AudioKey: "ja-ryo", Group: "katakana", SortOrder: 196},
	// Dakuten yoon
	{Char: "ギャ", Romanization: "gya", IPA: "/ɡʲa/", AudioKey: "ja-gya", Group: "katakana", SortOrder: 197},
	{Char: "ギュ", Romanization: "gyu", IPA: "/ɡʲɯ/", AudioKey: "ja-gyu", Group: "katakana", SortOrder: 198},
	{Char: "ギョ", Romanization: "gyo", IPA: "/ɡʲo/", AudioKey: "ja-gyo", Group: "katakana", SortOrder: 199},
	{Char: "ジャ", Romanization: "ja", IPA: "/dʑa/", AudioKey: "ja-ja", Group: "katakana", SortOrder: 200},
	{Char: "ジュ", Romanization: "ju", IPA: "/dʑɯ/", AudioKey: "ja-ju", Group: "katakana", SortOrder: 201},
	{Char: "ジョ", Romanization: "jo", IPA: "/dʑo/", AudioKey: "ja-jo", Group: "katakana", SortOrder: 202},
	{Char: "ビャ", Romanization: "bya", IPA: "/bʲa/", AudioKey: "ja-bya", Group: "katakana", SortOrder: 203},
	{Char: "ビュ", Romanization: "byu", IPA: "/bʲɯ/", AudioKey: "ja-byu", Group: "katakana", SortOrder: 204},
	{Char: "ビョ", Romanization: "byo", IPA: "/bʲo/", AudioKey: "ja-byo", Group: "katakana", SortOrder: 205},
	{Char: "ピャ", Romanization: "pya", IPA: "/pʲa/", AudioKey: "ja-pya", Group: "katakana", SortOrder: 206},
	{Char: "ピュ", Romanization: "pyu", IPA: "/pʲɯ/", AudioKey: "ja-pyu", Group: "katakana", SortOrder: 207},
	{Char: "ピョ", Romanization: "pyo", IPA: "/pʲo/", AudioKey: "ja-pyo", Group: "katakana", SortOrder: 208},
}
