package phonetics

import (
	"testing"
)

func TestVietnameseAlphabetCount(t *testing.T) {
	if len(viAlphabet) < 52 {
		t.Fatalf("expected >= 52 Vietnamese letters/clusters, got %d", len(viAlphabet))
	}
}

func TestVietnameseAlphabetAudioKeys(t *testing.T) {
	for _, l := range viAlphabet {
		if l.AudioKey == "" {
			t.Fatalf("letter %q has empty audio_key", l.Char)
		}
		if l.IPA == "" {
			t.Fatalf("letter %q has empty ipa", l.Char)
		}
		if l.Romanization == "" {
			t.Fatalf("letter %q has empty romanization", l.Char)
		}
	}
}

func TestVietnameseTonesCount(t *testing.T) {
	if len(viTones) != 6 {
		t.Fatalf("expected 6 Vietnamese tones, got %d", len(viTones))
	}
}

func TestVietnameseTonesAudioKeys(t *testing.T) {
	for i, tone := range viTones {
		if tone.AudioKey == "" {
			t.Fatalf("tone %d has empty audio_key", i+1)
		}
		if tone.ExampleWord == "" {
			t.Fatalf("tone %d has empty example_word", i+1)
		}
	}
}

func TestJapaneseHiraganaCount(t *testing.T) {
	count := 0
	for _, k := range jaKana {
		if k.Group == "hiragana" {
			count++
		}
	}
	if count < 46 {
		t.Fatalf("expected >= 46 hiragana, got %d", count)
	}
}

func TestJapaneseKatakanaCount(t *testing.T) {
	count := 0
	for _, k := range jaKana {
		if k.Group == "katakana" {
			count++
		}
	}
	if count < 46 {
		t.Fatalf("expected >= 46 katakana, got %d", count)
	}
}

func TestJapaneseKanaAudioKeys(t *testing.T) {
	for _, k := range jaKana {
		if k.AudioKey == "" {
			t.Fatalf("kana %q has empty audio_key", k.Char)
		}
		if k.Romanization == "" {
			t.Fatalf("kana %q has empty romanization", k.Char)
		}
	}
}

func TestEnglishPhonicsCount(t *testing.T) {
	if len(enPhonics) < 40 {
		t.Fatalf("expected >= 40 English phonemes, got %d", len(enPhonics))
	}
}

func TestEnglishPhonicsAudioKeys(t *testing.T) {
	for _, p := range enPhonics {
		if p.AudioKey == "" {
			t.Fatalf("phoneme %q has empty audio_key", p.Char)
		}
		if p.IPA == "" {
			t.Fatalf("phoneme %q has empty ipa", p.Char)
		}
	}
}

func TestGetAlphabetSupportedLanguages(t *testing.T) {
	for _, lang := range []string{"vi", "ja", "en"} {
		cat := GetAlphabet(lang)
		if cat == nil {
			t.Fatalf("expected alphabet for %s, got nil", lang)
		}
	}
}

func TestGetAlphabetUnsupportedLanguage(t *testing.T) {
	cat := GetAlphabet("fr")
	if cat != nil {
		t.Fatal("expected nil for unsupported language fr")
	}
}

func TestGetTonesVietnamese(t *testing.T) {
	cat := GetTones("vi")
	if cat == nil {
		t.Fatal("expected tones for vi")
	}
}

func TestGetTonesJapanese(t *testing.T) {
	cat := GetTones("ja")
	if cat != nil {
		t.Fatal("expected nil tones for ja (Japanese has no lexical tones)")
	}
}

func TestGetKanaByScript(t *testing.T) {
	hiragana := GetKanaByScript("hiragana")
	if len(hiragana) < 46 {
		t.Fatalf("expected >= 46 hiragana, got %d", len(hiragana))
	}
	for _, k := range hiragana {
		if k.Group != "hiragana" {
			t.Fatalf("expected all hiragana, got group=%q for %q", k.Group, k.Char)
		}
	}

	katakana := GetKanaByScript("katakana")
	if len(katakana) < 46 {
		t.Fatalf("expected >= 46 katakana, got %d", len(katakana))
	}
	for _, k := range katakana {
		if k.Group != "katakana" {
			t.Fatalf("expected all katakana, got group=%q for %q", k.Group, k.Char)
		}
	}
}
