# XinChao Beginner Learning System Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add structured beginner learning to XinChao — alphabet/phonetics basics, grammar lessons, and flashcard SRS — while integrating with the existing gamification, vocabulary, and pronunciation systems.

**Architecture:** Extend Go API with new learning modules (phonetics, grammar, flashcard), store curated static content in Go catalogs, add SRS scheduling in PostgreSQL, create dedicated miniapp pages, and reuse existing TTS/pronunciation for audio feedback.

**Tech Stack:** Go 1.26, Gin, GORM, PostgreSQL, Python FastAPI, UniApp, Vue 3, TypeScript, Pinia, Wot UI, pnpm.

## Global Constraints

- Target `mp-weixin` first; Web follows after miniapp validation.
- All static learning content (alphabets, grammar points) lives in Go catalogs — no AI generation dependency for core content.
- SRS algorithm uses SM-2 (SuperMemo 2) — proven, simple, no external dependency.
- Audio playback reuses existing `/api/pronunciation/tts` endpoint.
- New gamification task types and achievements integrate with the existing points/levels system.
- Existing REST API conventions apply: `{code, message, data}` envelope, JWT auth, language codes `vi|ja|en`.
- Preserve all existing Web and miniapp behavior.

## Why This Matters

Current XinChao is conversation-first — users jump straight into scene dialogues. Absolute beginners (A0) need:
- **Sound foundation**: Vietnamese tones can't be learned from text; Japanese kana is prerequisite to any conversation.
- **Grammar scaffolding**: Without grammar patterns, users memorize phrases without understanding structure.
- **Systematic review**: Vocabulary saved from conversations needs scheduled repetition to stick, not just a flat list.

---

## Learning Content Scope

### Vietnamese (vi) — Target: A0→A1

| Module | Content | Count |
|--------|---------|-------|
| Alphabet | 29 letters with pronunciation, 6 tones, 11 vowel clusters, 10 consonant clusters | ~56 items |
| Grammar | 30 beginner points (classifiers, tenses, negation, question words, word order, etc.) | 30 lessons |
| Word Decks | 8 pre-built decks (greetings, numbers, food, family, colors, time, body, verbs) | ~200 words |

### Japanese (ja) — Target: N5

| Module | Content | Count |
|--------|---------|-------|
| 五十音図 | Hiragana 46 + Katakana 46, stroke order, romaji, audio | 92 kana |
| Grammar | 30 beginner points (particles は/が/を/に/で, です/ます, te-form, adjectives, counters, etc.) | 30 lessons |
| Word Decks | 8 pre-built decks (greetings, numbers, food, family, time, places, verbs, adjectives) | ~200 words |

### English (en) — Target: A0→A1

| Module | Content | Count |
|--------|---------|-------|
| Phonics | 26 letters, 44 phonemes (IPA), vowel digraphs, consonant blends | ~50 items |
| Grammar | 30 beginner points (be/have/do, tenses, articles, prepositions, modals, etc.) | 30 lessons |
| Word Decks | 8 pre-built decks (greetings, numbers, food, family, colors, time, body, verbs) | ~200 words |

---

## Task Breakdown

### Task 1: Database Migration and SRS Core

**Files:**
- Create: `server-go/migrations/009_beginner_learning.sql`
- Create: `server-go/internal/flashcard/model.go`
- Create: `server-go/internal/flashcard/repository.go`
- Create: `server-go/internal/flashcard/srs.go`
- Create: `server-go/internal/flashcard/srs_test.go`

**Interfaces:**
- Produces: `flashcard.ReviewCard`, `flashcard.Deck`, `flashcard.SM2Schedule`.
- Produces: DB tables `flashcard_decks`, `flashcard_cards`, `flashcard_reviews`.

- [ ] **Step 1: Write migration**

```sql
-- 009_beginner_learning.sql

-- Flashcard decks (pre-built + user-created)
CREATE TABLE IF NOT EXISTS flashcard_decks (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT REFERENCES users(id) ON DELETE CASCADE,  -- NULL = pre-built global deck
    title       VARCHAR(200) NOT NULL,
    language    VARCHAR(2) NOT NULL CHECK (language IN ('vi','ja','en')),
    description TEXT DEFAULT '',
    is_prebuilt BOOLEAN DEFAULT FALSE,
    sort_order  INT DEFAULT 0,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_decks_lang ON flashcard_decks(language);

-- Individual flashcard
CREATE TABLE IF NOT EXISTS flashcard_cards (
    id           BIGSERIAL PRIMARY KEY,
    deck_id      BIGINT NOT NULL REFERENCES flashcard_decks(id) ON DELETE CASCADE,
    front_text   VARCHAR(500) NOT NULL,      -- target language word/phrase
    back_text    VARCHAR(500) NOT NULL,       -- translation (Chinese)
    pronunciation VARCHAR(300) DEFAULT '',
    example_sentence VARCHAR(500) DEFAULT '',
    sort_order   INT DEFAULT 0,
    created_at   TIMESTAMPTZ DEFAULT NOW()
);

-- SRS review state per user per card
CREATE TABLE IF NOT EXISTS flashcard_reviews (
    id           BIGSERIAL PRIMARY KEY,
    user_id      BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    card_id      BIGINT NOT NULL REFERENCES flashcard_cards(id) ON DELETE CASCADE,
    deck_id      BIGINT NOT NULL REFERENCES flashcard_decks(id) ON DELETE CASCADE,
    ease_factor  REAL NOT NULL DEFAULT 2.5,     -- SM-2 easiness
    interval     INT NOT NULL DEFAULT 0,         -- days until next review
    repetitions  INT NOT NULL DEFAULT 0,         -- consecutive correct reviews
    next_review  DATE NOT NULL DEFAULT CURRENT_DATE,
    last_review  TIMESTAMPTZ,
    created_at   TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(user_id, card_id)
);
CREATE INDEX IF NOT EXISTS idx_reviews_next ON flashcard_reviews(user_id, next_review);
CREATE INDEX IF NOT EXISTS idx_reviews_deck ON flashcard_reviews(user_id, deck_id);
```

- [ ] **Step 2: Implement SM-2 scheduler with tests**

```go
// srs.go — SM-2 algorithm
// quality: 0 (complete blackout) to 5 (perfect response)
// returns new ease_factor, interval (days), repetitions

func SM2Schedule(quality int, prevEaseFactor float64, prevInterval int, prevRepetitions int) (float64, int, int) {
    if quality < 3 {
        // Forgot — reset
        return max(1.3, prevEaseFactor-0.2), 1, 0
    }
    // Remembered — advance
    ef := prevEaseFactor + (0.1 - float64(5-quality)*(0.08+float64(5-quality)*0.02))
    ef = max(1.3, ef)
    var interval int
    switch prevRepetitions {
    case 0: interval = 1
    case 1: interval = 6
    default: interval = int(math.Round(float64(prevInterval) * ef))
    }
    return ef, interval, prevRepetitions + 1
}
```

- [ ] **Step 3: Write SM-2 unit tests**

```go
func TestSM2PerfectRecallAdvancesInterval(t *testing.T) {
    ef, interval, reps := SM2Schedule(5, 2.5, 6, 1)
    require.Equal(t, 2, reps)
    require.Greater(t, ef, 2.5)
    require.Greater(t, interval, 6)
}

func TestSM2ForgottenResetsInterval(t *testing.T) {
    ef, interval, reps := SM2Schedule(1, 2.5, 10, 5)
    require.Greater(t, interval, 0)
    require.Equal(t, 0, reps)
    require.Less(t, ef, 2.5)
}

func TestSM2EaseFloor(t *testing.T) {
    ef, _, _ := SM2Schedule(1, 1.3, 1, 0)
    require.Equal(t, 1.3, ef) // never below floor
}
```

- [ ] **Step 4: Run tests and verify**

Run: `cd server-go && go test ./internal/flashcard -run TestSM2 -v`
Expected: PASS.

---

### Task 2: Phonetics Catalog (Alphabet & Tones)

**Files:**
- Create: `server-go/internal/phonetics/catalog.go`
- Create: `server-go/internal/phonetics/catalog_test.go`
- Create: `server-go/internal/phonetics/handler.go`

**Interfaces:**
- Produces: `GET /api/phonetics/:lang/alphabet` — letter/character list with pronunciation metadata.
- Produces: `GET /api/phonetics/:lang/tones` — tone/intonation patterns (where applicable).
- Produces: `GET /api/phonetics/:lang/phonics` — phoneme mappings (English).

- [ ] **Step 1: Design the data model**

```go
package phonetics

type Letter struct {
    Char         string `json:"char"`          // "a", "あ", "ア"
    Romanization string `json:"romanization"`  // "a" (pinyin-like)
    IPA          string `json:"ipa"`           // "/aː/"
    AudioKey     string `json:"audio_key"`     // TTS request key: "vi-alphabet-a"
    StrokeURL    string `json:"stroke_url"`    // optional stroke order GIF
    Group        string `json:"group"`         // "vowel", "consonant", "hiragana-a-row"
    SortOrder    int    `json:"sort_order"`
}

type Tone struct {
    Number       int    `json:"number"`        // 1-6 for Vietnamese
    Name         string `json:"name"`          // "thanh ngang", "thanh sắc"
    Diacritic    string `json:"diacritic"`     // "◌̄", "◌́"
    Description  string `json:"description"`
    ExampleWord  string `json:"example_word"`  // "ma", "má"
    ExampleIPA   string `json:"example_ipa"`
    AudioKey     string `json:"audio_key"`
    SortOrder    int    `json:"sort_order"`
}

type Category struct {
    Key         string   `json:"key"`          // "alphabet", "tones", "phonics"
    Name        string   `json:"name"`          // "字母表", "声调", "音标"
    Description string   `json:"description"`
    Items       any      `json:"items"`         // []Letter or []Tone
}
```

- [ ] **Step 2: Implement Vietnamese catalog (29 letters + 6 tones)**

```go
var viAlphabet = []Letter{
    {Char: "a", Romanization: "a", IPA: "/aː/", AudioKey: "vi-a", Group: "vowel", SortOrder: 1},
    {Char: "ă", Romanization: "ă", IPA: "/a/",  AudioKey: "vi-ă", Group: "vowel", SortOrder: 2},
    {Char: "â", Romanization: "â", IPA: "/ə/",  AudioKey: "vi-â", Group: "vowel", SortOrder: 3},
    // ... 26 more letters + vowel clusters (ai, ao, au, âu, ...) + consonant clusters (ch, gh, gi, kh, ng, ngh, nh, ph, th, tr)
}

var viTones = []Tone{
    {Number: 1, Name: "thanh ngang", Diacritic: "◌",   Description: "平声·中平", ExampleWord: "ma", ExampleIPA: "/ma˧/", AudioKey: "vi-tone-1", SortOrder: 1},
    {Number: 2, Name: "thanh sắc",   Diacritic: "◌́",  Description: "锐声·高升", ExampleWord: "má", ExampleIPA: "/ma˧˥/", AudioKey: "vi-tone-2", SortOrder: 2},
    {Number: 3, Name: "thanh huyền", Diacritic: "◌̀",  Description: "玄声·低降", ExampleWord: "mà", ExampleIPA: "/ma˨˩/", AudioKey: "vi-tone-3", SortOrder: 3},
    {Number: 4, Name: "thanh hỏi",   Diacritic: "◌̉",  Description: "问声·降升", ExampleWord: "mả", ExampleIPA: "/ma˧˩˧/", AudioKey: "vi-tone-4", SortOrder: 4},
    {Number: 5, Name: "thanh ngã",   Diacritic: "◌̃",  Description: "跌声·中断升", ExampleWord: "mã", ExampleIPA: "/ma˧ˀ˥/", AudioKey: "vi-tone-5", SortOrder: 5},
    {Number: 6, Name: "thanh nặng",  Diacritic: "◌̣",  Description: "重声·低短", ExampleWord: "mạ", ExampleIPA: "/ma˨˩ʔ/", AudioKey: "vi-tone-6", SortOrder: 6},
}
```

- [ ] **Step 3: Implement Japanese catalog (Hiragana 46 + Katakana 46)**

```go
var jaHiragana = []Letter{
    // Vowels (あ行)
    {Char: "あ", Romanization: "a",  IPA: "/a/",  AudioKey: "ja-a",  Group: "hiragana-a-row",  SortOrder: 1},
    {Char: "い", Romanization: "i",  IPA: "/i/",  AudioKey: "ja-i",  Group: "hiragana-a-row",  SortOrder: 2},
    {Char: "う", Romanization: "u",  IPA: "/ɯ/",  AudioKey: "ja-u",  Group: "hiragana-a-row",  SortOrder: 3},
    {Char: "え", Romanization: "e",  IPA: "/e/",  AudioKey: "ja-e",  Group: "hiragana-a-row",  SortOrder: 4},
    {Char: "お", Romanization: "o",  IPA: "/o/",  AudioKey: "ja-o",  Group: "hiragana-a-row",  SortOrder: 5},
    // K (か行), S (さ行), T (た行), N (な行), H (は行), M (ま行), Y (や行), R (ら行), W (わ行), ん
    // + dakuten (が, ざ, だ, ば, ぱ rows)
}

var jaKatakana = []Letter{
    // Same structure, Group: "katakana-a-row" etc.
}
```

- [ ] **Step 4: Implement English phonics catalog**

```go
var enPhonics = []Letter{
    // Vowels
    {Char: "a", Romanization: "short a", IPA: "/æ/", AudioKey: "en-æ", Group: "vowel-short", SortOrder: 1},
    {Char: "a", Romanization: "long a",  IPA: "/eɪ/", AudioKey: "en-eɪ", Group: "vowel-long", SortOrder: 2},
    // Consonants, digraphs (ch, sh, th, ph, wh), blends (bl, cr, st, ...)
}
```

- [ ] **Step 5: Implement handlers**

```go
// GET /api/phonetics/:lang/alphabet
// GET /api/phonetics/:lang/tones    (404 for Japanese and English — no tones)
// GET /api/phonetics/:lang/phonics  (404 for Vietnamese and Japanese — no IPA phonics)
```

- [ ] **Step 6: Run tests**

Run: `cd server-go && go test ./internal/phonetics -v`
Expected: PASS. Every letter/character has non-empty `AudioKey`; tones cover all 6 for Vietnamese; hiragana and katakana each have ≥46 entries.

---

### Task 3: Grammar Catalog

**Files:**
- Create: `server-go/internal/grammar/catalog.go`
- Create: `server-go/internal/grammar/catalog_test.go`
- Create: `server-go/internal/grammar/handler.go`

**Interfaces:**
- Produces: `GET /api/grammar/:lang/points` — list all grammar points for language.
- Produces: `GET /api/grammar/:lang/points/:id` — single grammar point with examples.
- Produces: `GET /api/grammar/:lang/points?level=beginner&topic=particles` — filtered list.

- [ ] **Step 1: Design the data model**

```go
package grammar

type GrammarPoint struct {
    ID           string         `json:"id"`          // "vi-classifier"
    Language     string         `json:"language"`    // "vi", "ja", "en"
    Title        string         `json:"title"`        // "量词 (Classifiers)"
    Level        string         `json:"level"`        // "beginner", "intermediate", "advanced"
    Topic        string         `json:"topic"`        // "classifiers", "tense", "particles", "word-order"
    Explanation  string         `json:"explanation"`  // Markdown explanation
    Pattern      string         `json:"pattern"`      // Formula: "Số + classifier + Danh từ"
    Examples     []GrammarExample `json:"examples"`
    Notes        string         `json:"notes"`        // Common mistakes, usage tips
    RelatedIDs   []string       `json:"related_ids"`
    SortOrder    int            `json:"sort_order"`
}

type GrammarExample struct {
    Vietnamese string `json:"vietnamese"` // target language example
    Chinese    string `json:"chinese"`     // Chinese translation
    Pinyin     string `json:"pinyin"`      // Romanization/pronunciation
    AudioKey   string `json:"audio_key"`   // TTS key
}
```

- [ ] **Step 2: Implement 30 Vietnamese grammar points**

Topics: classifiers (cái, con, quả, ...), tenses (đã, đang, sẽ), negation (không, chưa), question words (gì, ai, ở đâu, khi nào, thế nào, tại sao), word order (SVO, adjective-after-noun), possession (của), plural (những, các), comparison (hơn, nhất, bằng), modal verbs (có thể, phải, nên, muốn), conjunctions (và, hoặc, nhưng, vì...nên..., nếu...thì...), prepositions (ở, trong, trên, dưới, trước, sau), measure words, time expressions, etc.

- [ ] **Step 3: Implement 30 Japanese grammar points**

Topics: です/ます forms, particles (は, が, を, に, で, へ, と, から, まで, より), demonstratives (これ/それ/あれ/どれ), adjectives (い/な), te-form, ta-form, nai-form, potential form, volitional form, counters (つ, 人, 枚, 冊, 匹, 本, 台), giving/receiving (あげる, くれる, もらう), conditionals (と, ば, たら, なら), passive/causative, honorific/humble, etc.

- [ ] **Step 4: Implement 30 English grammar points**

Topics: be/have/do, present/past/future tense, articles (a/an/the), prepositions (in/on/at/for/with), modals (can/must/should/will/would), comparatives/superlatives, countable/uncountable, pronouns, possessives, question formation, negation, conditionals (if/when), relative clauses, phrasal verbs, etc.

- [ ] **Step 5: Run tests**

Run: `cd server-go && go test ./internal/grammar -v`
Expected: PASS. All three languages have ≥30 grammar points. Every example has `vietnamese` + `chinese` + `pinyin`. Cross-referenced `RelatedIDs` point to existing IDs.

---

### Task 4: Flashcard API

**Files:**
- Create: `server-go/internal/flashcard/handler.go`
- Create: `server-go/internal/flashcard/service.go`
- Create: `server-go/internal/flashcard/handler_test.go`

**Interfaces:**
- Produces: `GET /api/flashcard/decks` — list available decks (pre-built + user-created).
- Produces: `POST /api/flashcard/decks` — create user deck.
- Produces: `GET /api/flashcard/decks/:id/cards` — list cards in deck.
- Produces: `GET /api/flashcard/review?deck_id=X&limit=20` — due cards for review.
- Produces: `POST /api/flashcard/review` — submit review quality (0-5) → updates SRS state.
- Produces: `GET /api/flashcard/stats?deck_id=X` — review statistics.
- Produces: `POST /api/flashcard/decks/:id/add-from-vocabulary` — bulk-add cards from user's saved vocabulary.

- [ ] **Step 1: Write failing handler tests**

```go
func TestReviewDueCardsSortedByNextReview(t *testing.T) {
    // Seed cards with staggered next_review dates
    // GET /flashcard/review?limit=10 returns oldest-due first
}

func TestReviewQualityUpdatesSRS(t *testing.T) {
    // POST /flashcard/review with quality=5
    // Verify ease_factor increased, interval advanced, next_review > today
}

func TestAddFromVocabularySkipsDuplicates(t *testing.T) {
    // POST /decks/1/add-from-vocabulary
    // Cards whose front_text already exists in deck are skipped
}
```

- [ ] **Step 2: Run and see RED**

Run: `cd server-go && go test ./internal/flashcard -v`
Expected: FAIL (handler does not exist).

- [ ] **Step 3: Implement handlers and service**

```go
// service.go
func (s *Service) GetDueCards(userID, deckID int64, limit int) ([]ReviewCard, error) {
    // SELECT fc.*, fr.ease_factor, fr.interval, fr.repetitions
    // FROM flashcard_reviews fr
    // JOIN flashcard_cards fc ON fr.card_id = fc.id
    // WHERE fr.user_id = ? AND fr.deck_id = ? AND fr.next_review <= CURRENT_DATE
    // ORDER BY fr.next_review ASC
    // LIMIT ?
}

func (s *Service) SubmitReview(userID, cardID, deckID int64, quality int) error {
    // Load existing review state
    // Calculate new SM-2 values
    // UPSERT flashcard_reviews
    // Fire "review_completed" event for gamification
}

func (s *Service) AddFromVocabulary(userID, deckID int64) (int, error) {
    // Load user's vocabulary for deck's language
    // INSERT INTO flashcard_cards (deck_id, front_text, back_text, pronunciation)
    // ON CONFLICT DO NOTHING (skip duplicates)
    // For each new card, create flashcard_reviews row
    // Return count of added cards
}
```

- [ ] **Step 4: Seed 8 pre-built decks per language**

```go
// Pre-built decks live in a catalog file (like scenes)
// FlashcardSeedDecks returns []Deck with cards for each language
// Example: "Vietnamese Basics — Greetings" with 25 cards
// The seed runs on first migration or via a POST /admin/seed-decks endpoint
```

- [ ] **Step 5: Run flashcard tests**

Run: `cd server-go && go test ./internal/flashcard -v`
Expected: PASS.

---

### Task 5: Gamification Integration

**Files:**
- Modify: `server-go/internal/gamification/model.go`
- Modify: `server-go/internal/gamification/handler.go`
- Modify: `server-go/internal/gamification/service.go`

**Interfaces:**
- Produces: New task types `learn_alphabet`, `learn_grammar`, `review_cards`, `complete_deck`.
- Produces: New achievements `alphabet_master`, `grammar_apprentice`, `card_collector`, `srs_streak`.

- [ ] **Step 1: Add new task templates and badge definitions**

```go
// New task templates
{"learn_alphabet", 1, 15},     // Complete one alphabet section
{"learn_grammar", 1, 10},      // Complete one grammar lesson
{"review_cards", 5, 10},       // Review 5 flashcards
{"complete_deck", 1, 20},      // Complete an entire deck

// New achievements
{"alphabet_master_vi", "越南语字母大师", "完成越南语全部字母学习"},
{"alphabet_master_ja", "五十音达人", "完成平假名和片假名学习"},
{"grammar_10", "语法入门", "学习 10 个语法点"},
{"grammar_30", "语法进阶", "学习 30 个语法点"},
{"card_100", "百词斩", "累计复习 100 张单词卡"},
{"card_500", "五百词", "累计复习 500 张单词卡"},
{"deck_complete_3", "三套卡组", "完成 3 套单词卡学习"},
{"srs_streak_7", "记忆达人", "连续 7 天使用单词卡复习"},
```

- [ ] **Step 2: Wire events from flashcard and grammar handlers**

```go
// In flashcard SubmitReview: gamification.RecordEvent(userID, "review_cards", ...)
// In grammar handler: gamification.RecordEvent(userID, "learn_grammar", ...)
```

- [ ] **Step 3: Run gamification tests**

Run: `cd server-go && go test ./internal/gamification -v`
Expected: PASS.

---

### Task 6: Miniapp Learning Pages

**Files:**
- Create: `miniapp/src/api/phonetics.ts`
- Create: `miniapp/src/api/grammar.ts`
- Create: `miniapp/src/api/flashcard.ts`
- Create: `miniapp/src/pages/learn/index.vue` — learning hub
- Create: `miniapp/src/pages/learn/alphabet.vue` — alphabet/phonetics viewer
- Create: `miniapp/src/pages/learn/tone-practice.vue` — tone listening + recording
- Create: `miniapp/src/pages/learn/grammar-list.vue` — grammar points by topic
- Create: `miniapp/src/pages/learn/grammar-detail.vue` — single grammar lesson
- Create: `miniapp/src/pages/learn/flashcard-decks.vue` — deck browser
- Create: `miniapp/src/pages/learn/flashcard-review.vue` — SRS review session
- Create: `miniapp/src/components/AlphabetCard.vue`
- Create: `miniapp/src/components/ToneWave.vue`
- Create: `miniapp/src/components/GrammarCard.vue`
- Create: `miniapp/src/components/FlashCard.vue`
- Modify: `miniapp/src/tabbar/config.ts`

**Interfaces:**
- Consumes: phonetics, grammar, flashcard APIs.
- Produces: learning hub → alphabet → tones → grammar → flashcard flow.

- [ ] **Step 1: Create learning hub (learn/index.vue)**

Home page for beginner learning. Shows:
- "今日学习进度" header with SRS due count
- Language switcher (vi/ja/en)
- Module cards: 字母入门 (📖), 语法学习 (📝), 单词卡复习 (🃏)
- Each card shows progress (N/M completed)

- [ ] **Step 2: Create alphabet page**

```
┌─────────────────────────────┐
│  ← 返回    越南语字母    🔊  │
├─────────────────────────────┤
│  [元音] [辅音] [声调] [组合]   │ ← segment tabs
├─────────────────────────────┤
│  ┌──────┐  ┌──────┐        │
│  │  a   │  │  ă   │        │ ← letter cards in grid
│  │ /aː/ │  │ /a/  │        │
│  │  🔊  │  │  🔊  │        │
│  └──────┘  └──────┘        │
│  ...more cards...           │
├─────────────────────────────┤
│  [开始测验]  ← check learning │
└─────────────────────────────┘
```

Features:
- Grid of letter/character cards with romanization + IPA
- Tap to hear pronunciation via TTS API
- Segment tabs (vowel/consonant/tone rows)
- Simple quiz: show character, user selects correct romanization
- Progress tracking per segment
- For Japanese: toggle between Hiragana and Katakana tabs

- [ ] **Step 3: Create tone practice page (Vietnamese specific)**

```
┌─────────────────────────────┐
│  声调练习 — 第2声 (锐声)     │
├─────────────────────────────┤
│         📢 má               │ ← big example word
│       /ma˧˥/                │
│                             │
│    ～～～～～～～～          │ ← tone contour visualization
│   /           \             │
│  /             \            │
│                             │
│  [🔊 播放] [🎤 跟读]        │ ← listen + record
│                             │
│  发音评分: ⭐⭐⭐⭐ 85%      │ ← reuse pronunciation scoring
│  反馈: 音调偏低了，再试试    │
└─────────────────────────────┘
```

Features:
- Per-tone listening + recording
- Reuses `/pronunciation/evaluate` for scoring
- Tone contour SVG visualization
- Swipe between 6 tones
- Gamification: complete all 6 tones → achievement

- [ ] **Step 4: Create grammar pages**

Grammar list page:
- Filter by level (beginner/intermediate/advanced) and topic
- Compact cards: title, short description, difficulty indicator
- Progress checkmark for completed lessons

Grammar detail page:
```
┌─────────────────────────────┐
│  ← 返回    越南语量词        │
├─────────────────────────────┤
│  📝 解释                     │
│  越南语中，名词前需要用...    │
│                             │
│  🔤 结构                     │
│  Số + classifier + Danh từ  │
│  ┌──────────────────────┐   │
│  │ hai con mèo          │   │ ← highlighted pattern example
│  │ 两 只  猫              │   │ ← Chinese translation
│  │ 🔊                   │   │
│  └──────────────────────┘   │
│  ...more examples...        │
│                             │
│  💡 注意                     │
│  • 常用量词: cái (物品)...   │
│  • 不要遗漏量词              │
│                             │
│  [👍 已学会] [📎 加入复习]   │
└─────────────────────────────┘
```

- [ ] **Step 5: Create flashcard review page**

```
┌─────────────────────────────┐
│  ↶ 退出   3/20  越南语基础   │ ← progress bar
├─────────────────────────────┤
│                             │
│        Xin chào             │ ← front: target language word
│        /sin caw/            │ ← pronunciation hint
│                             │
│    [点击显示答案]            │ ← tap to flip
│                             │
├─────────────────────────────┤
│        ── 答案 ──           │
│        你好                 │ ← back: Chinese meaning
│        Hello                │ ← English equivalent
│  🔊 播放发音                 │
├─────────────────────────────┤
│                             │
│  [1 忘了] [2 困难] [3 一般]  │ ← SM-2 quality buttons
│  [4 较好] [5 完美]           │
│                             │
└─────────────────────────────┘
```

Features:
- Swipe or tap to flip card (front → back)
- Quality rating with 1-5 buttons (labeled in Chinese)
- Progress bar (N reviewed / M total in session)
- After all due cards reviewed: summary screen (N correct, time spent, points earned)
- Pull-to-refresh fetches more due cards
- Long-press card to hear pronunciation

- [ ] **Step 6: Create flashcard deck browser**

```
┌─────────────────────────────┐
│  单词卡        [+] 新建卡组  │
├─────────────────────────────┤
│  ┌──────────────────────┐   │
│  │ 📘 越南语基础问候     │   │ ← pre-built deck
│  │ 25 词 · 已学 12      │   │
│  │ ████████░░░░  48%    │   │ ← progress bar
│  └──────────────────────┘   │
│  ┌──────────────────────┐   │
│  │ 📙 日语·N5名词        │   │
│  │ 30 词 · 待复习 5     │   │
│  │ ██████████░░  67%    │   │
│  └──────────────────────┘   │
│  ...more decks...           │
│                             │
│  💡 从收藏词汇导入 →        │ ← quick-add from vocabulary
└─────────────────────────────┘
```

- [ ] **Step 7: Update tabbar — replace or extend**

Option A (recommended): Keep 4 tabs, replace "词汇" with "学习" that contains vocabulary as a sub-tab.
Option B: Move to 5-tab layout.

```
Tabbar:  📖学习  💬对话  📚词汇  👤我的
```

The 学习 tab opens the learning hub, which links to alphabet, grammar, flashcard, and vocabulary sub-pages.

- [ ] **Step 8: Run miniapp checks**

Run: `cd miniapp && pnpm lint && pnpm type-check && pnpm vitest run`
Expected: PASS.

---

### Task 7: AI-Assisted Grammar Exercises (Optional Enhancement)

**Files:**
- Create: `ai-service/app/services/grammar_exercise.py`
- Create: `ai-service/app/api/grammar_exercise.py`
- Modify: `server-go/internal/grammar/handler.go`

**Interfaces:**
- Produces: `POST /api/grammar/:lang/exercises` — generate practice exercises for a grammar point.
- Consumes: LLM API for exercise generation.

- [ ] **Step 1: Implement AI exercise generator**

```python
# grammar_exercise.py
# For a given grammar point, generate:
# - 3 fill-in-the-blank questions
# - 2 sentence construction prompts
# - 1 error correction exercise
# Format: JSON with questions, options, correct answers, explanations
```

- [ ] **Step 2: Implement proxy handler in Go**

```go
// POST /api/grammar/:lang/exercises
// Body: {"grammar_id": "vi-classifier"}
// Response: { "exercises": [...] }
```

- [ ] **Step 3: Integration in grammar detail page**

Add a "练习" button at the bottom of each grammar lesson that fetches and displays AI-generated exercises.

---

### Task 8: Seed Data and Migration Script

**Files:**
- Create: `server-go/internal/flashcard/seed.go`
- Create: `server-go/cmd/seed/main.go` (or a CLI flag)

**Interfaces:**
- Produces: `POST /api/admin/seed-beginner-content` (admin-only) or a migration script.

- [ ] **Step 1: Implement seed function**

```go
func SeedBeginnerContent(db *gorm.DB) error {
    // For each language (vi, ja, en):
    //   1. Create 8 pre-built decks
    //   2. Insert 200 cards across decks
    // This runs idempotently: skip if deck already exists for this language
}
```

- [ ] **Step 2: Run seed and verify**

```bash
# After migration 009 runs, seed the data
curl -X POST http://localhost:8080/api/admin/seed-beginner-content \
  -H "Authorization: Bearer <admin-token>"
```

---

### Task 9: Final Verification

- [ ] **Step 1: Run all backend tests**

Run: `cd server-go && go test ./...`
Expected: PASS (all new and existing tests).

- [ ] **Step 2: Run AI service tests**

Run: `cd ai-service && pytest -q`
Expected: PASS.

- [ ] **Step 3: Run miniapp full build**

Run: `cd miniapp && pnpm vitest run && pnpm lint && pnpm type-check && pnpm build:mp`
Expected: PASS with new learning pages in `dist/build/mp-weixin`.

- [ ] **Step 4: Manual acceptance in WeChat DevTools**

| Module | Operation | Expected |
|--------|-----------|----------|
| Learning Hub | Open from tabbar | Shows due count, 3 module cards with progress |
| Alphabet | Browse VN letters, tap 🔊 | Plays correct pronunciation via TTS |
| Alphabet | Browse JP kana, switch Hiragana/Katakana | All 92 kana visible with romaji |
| Tones | Listen to 6 VN tones, record and score | Score > 0, feedback is relevant |
| Grammar | Browse VN grammar, open a lesson | Explanation, pattern, examples, notes all visible |
| Grammar | Tap "已学会" button | Lesson marked complete, gamification event fired |
| Flashcards | Open a pre-built deck | Cards shown with front/back flip |
| Flashcards | Review 10 cards with quality ratings | SM-2 intervals updated, due count decreases |
| Flashcards | Complete session | Summary stats shown, points awarded |
| Vocabulary Import | Import vocab to flashcard deck | Duplicates skipped, count shown |
| Gamification | Check daily tasks after learning | New task types appear with progress |

- [ ] **Step 5: Inspect diff**

Run: `git diff --stat`
Expected: no unrelated changes; all new files under correct directories.

---

## Dependency Order

```
Task 1 (DB + SRS Core)
  ├─→ Task 2 (Phonetics Catalog) ──┐
  ├─→ Task 3 (Grammar Catalog) ────┤
  └─→ Task 4 (Flashcard API) ──────┤
                                    ├─→ Task 5 (Gamification)
                                    ├─→ Task 6 (Miniapp Pages)
                                    └─→ Task 7 (AI Exercises)

Task 8 (Seed Data) ← depends on Tasks 1-4
Task 9 (Verification) ← depends on all
```

### Recommended implementation order:
1. **Task 1** first (SRS core + migration) — foundation for everything
2. **Task 2 + 3 + 4** in parallel (phonetics, grammar catalogs, flashcard API) — all read-only catalogs and CRUD
3. **Task 5** (gamification) — wires into the events from Task 4
4. **Task 6** (miniapp pages) — biggest visual deliverable
5. **Task 7** (AI exercises) — nice-to-have enhancement
6. **Task 8** (seed data) — populates pre-built content
7. **Task 9** (verification) — final check

---

## Estimated Effort

| Task | Description | Rough Estimate |
|------|-------------|----------------|
| Task 1 | DB + SRS | 1-2 days |
| Task 2 | Phonetics catalog (3 langs) | 2-3 days |
| Task 3 | Grammar catalog (90 points) | 3-4 days |
| Task 4 | Flashcard API | 2-3 days |
| Task 5 | Gamification integration | 1 day |
| Task 6 | Miniapp pages (8 new pages, 4 components) | 4-5 days |
| Task 7 | AI exercises | 1-2 days |
| Task 8 | Seed data | 1 day |
| Task 9 | Verification + fixes | 1-2 days |
| **Total** | | **16-23 days** |

---

## Open Questions

1. **Tabbar layout**: 4 tabs (merge 词汇 into 学习) vs 5 tabs (add new 学习 tab)? → Recommend 4-tab merge for cleaner IA.
2. **Stroke order images**: For Japanese kana, do we host stroke order GIFs or use Unicode-only? → Recommend hosted SVGs (host alongside existing static assets).
3. **Pre-built deck language**: Should word cards show Chinese as the *back* text (first language of target users)? → Yes, Chinese on back, target language on front.
4. **Web parity**: Build miniapp-first, then port to Web? Or build both simultaneously? → Recommend miniapp-first per project direction; Web follows in a later phase.
