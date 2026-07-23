# XinChao WeChat Miniapp Core Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver a WeChat-only XinChao miniapp with account and WeChat authentication, three-language scene practice, streaming text/voice chat, pronunciation scoring, vocabulary, statistics, profile, and account binding.

**Architecture:** Extend the shared Go API instead of creating a miniapp BFF. Keep the existing Web REST and Socket.IO paths, add a WeChat-friendly NDJSON stream, and isolate WeChat platform APIs behind miniapp adapters. Python remains the AI transcription, scoring, TTS, and chat provider.

**Tech Stack:** Go 1.26, Gin, GORM, PostgreSQL, Python FastAPI, OpenAI-compatible SDK, UniApp, Vue 3, TypeScript, Pinia, Wot UI, pnpm.

## Global Constraints

- Target and verify only `mp-weixin`; no H5/App compatibility promise.
- Username is 4–32 ASCII letters, digits, or underscores; password is 8–72 characters.
- Languages are exactly `vi`, `ja`, and `en`.
- Voice recordings are at most 30 seconds and 10 MB and are never persisted.
- WeChat speech plugin is optional; Whisper is the default and fallback.
- Existing Web REST and Socket.IO behavior must remain available.
- Preserve unrelated working-tree changes.

---

### Task 1: Secure Authentication and Account Binding

**Files:**
- Modify: `server-go/migrations/008_wechat_login.sql`
- Modify: `server-go/internal/user/model.go`
- Modify: `server-go/internal/user/repository.go`
- Modify: `server-go/internal/auth/service.go`
- Modify: `server-go/internal/auth/handler.go`
- Modify: `server-go/internal/user/handler.go`
- Modify: `server-go/cmd/server/main.go`
- Test: `server-go/internal/auth/service_test.go`

**Interfaces:**
- Produces: `POST /api/auth/register`, `POST /api/auth/username-login`, `POST /api/auth/wechat`, `POST /api/user/bind/account`, and `POST /api/user/bind/wechat`.
- Produces: `auth.Service.Register`, `BindAccount`, `BindWechat`, and injected `WechatClient`.

- [ ] **Step 1: Write failing authentication tests**

```go
func TestRegisterHashesPassword(t *testing.T) {
    svc := newTestService(t)
    _, u, err := svc.Register("learner_1", "secret123")
    require.NoError(t, err)
    require.NotEqual(t, "secret123", u.PasswordHash)
    require.NoError(t, bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte("secret123")))
}

func TestBindWechatRejectsIdentityOwnedByAnotherUser(t *testing.T) {
    svc := newTestServiceWithWechat(t, "owned-openid")
    err := svc.BindWechat(existingAccountID, "code")
    require.ErrorIs(t, err, ErrIdentityConflict)
}
```

- [ ] **Step 2: Run tests and verify RED**

Run: `cd server-go && go test ./internal/auth -run 'TestRegister|TestBindWechat' -v`  
Expected: FAIL because `Register`, `PasswordHash`, and `BindWechat` do not exist.

- [ ] **Step 3: Correct the migration and model**

```sql
ALTER TABLE users ALTER COLUMN email DROP NOT NULL;
ALTER TABLE users ADD COLUMN IF NOT EXISTS username TEXT;
ALTER TABLE users ADD COLUMN IF NOT EXISTS password_hash TEXT;
ALTER TABLE users ADD COLUMN IF NOT EXISTS wechat_id TEXT;
ALTER TABLE users ADD COLUMN IF NOT EXISTS preferred_language VARCHAR(2) NOT NULL DEFAULT 'vi';
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_username ON users (username) WHERE username IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_wechat_id ON users (wechat_id) WHERE wechat_id IS NOT NULL;
```

```go
type User struct {
    ID                int64     `gorm:"primaryKey;autoIncrement" json:"id"`
    Email             *string   `gorm:"uniqueIndex" json:"email"`
    Username          *string   `gorm:"column:username" json:"username"`
    PasswordHash      string    `gorm:"column:password_hash" json:"-"`
    WechatID          *string   `gorm:"column:wechat_id" json:"-"`
    PreferredLanguage string    `gorm:"column:preferred_language;default:vi" json:"preferred_language"`
    Nickname          string    `json:"nickname"`
    Avatar            string    `json:"avatar"`
}
```

- [ ] **Step 4: Implement auth service and handlers**

```go
var (
    usernamePattern = regexp.MustCompile(`^[A-Za-z0-9_]{4,32}$`)
    ErrInvalidCredentials = errors.New("invalid username or password")
    ErrIdentityConflict = errors.New("identity already belongs to another user")
)

func (s *Service) Register(username, password string) (string, *user.User, error)
func (s *Service) LoginByUsername(username, password string) (string, *user.User, error)
func (s *Service) BindAccount(userID int64, username, password string) error
func (s *Service) BindWechat(userID int64, code string) error
```

Use `bcrypt.GenerateFromPassword`, `bcrypt.CompareHashAndPassword`, `errors.Is(err, gorm.ErrRecordNotFound)`, and an injected HTTP client with a 10-second timeout for `code2session`.

- [ ] **Step 5: Register routes and return binding state in the profile**

```go
authGroup.POST("/register", authHandler.Register)
api.POST("/user/bind/account", userHandler.BindAccount)
api.POST("/user/bind/wechat", userHandler.BindWechat)
```

Profile response includes `has_account`, `has_wechat`, and `preferred_language`; it never includes password hash or openid.

- [ ] **Step 6: Run auth tests**

Run: `cd server-go && go test ./internal/auth ./internal/user -v`  
Expected: PASS.

---

### Task 2: Shared Scene Catalog and Three-Language Conversations

**Files:**
- Create: `server-go/internal/scene/catalog.go`
- Create: `server-go/internal/scene/handler.go`
- Create: `server-go/internal/scene/handler_test.go`
- Modify: `server-go/internal/chat/handler.go`
- Modify: `server-go/internal/chat/repository.go`
- Modify: `server-go/internal/chat/service.go`
- Modify: `server-go/cmd/server/main.go`

**Interfaces:**
- Produces: `scene.List(group string) []Scene`, `scene.Get(key string) (Scene, bool)`.
- Produces: `GET /api/scenes`, `GET /api/scenes/:key`.
- Extends: `POST /api/chat/session` with `target_language`.

- [ ] **Step 1: Write failing scene tests**

```go
func TestListScenesFiltersGroup(t *testing.T) {
    got := List("travel")
    require.NotEmpty(t, got)
    for _, item := range got { require.Equal(t, "travel", item.Group) }
}

func TestCreateConversationRejectsUnsupportedLanguage(t *testing.T) {
    // POST {"scene":"dining","target_language":"fr"}
    require.Equal(t, http.StatusBadRequest, recorder.Code)
}
```

- [ ] **Step 2: Run tests and verify RED**

Run: `cd server-go && go test ./internal/scene ./internal/chat -run 'TestListScenes|TestCreateConversationRejects' -v`  
Expected: FAIL because the scene package and language validation do not exist.

- [ ] **Step 3: Implement the 20-scene catalog**

```go
type Keyword struct { Vi, Ja, En string }
type Scene struct {
    Key string `json:"key"`; Icon string `json:"icon"`; Name string `json:"name"`
    Description string `json:"description"`; Group string `json:"group"`
    Difficulty int `json:"difficulty"`; Duration string `json:"duration"`
    Keywords []Keyword `json:"keywords"`
}
```

Move the current 20 records from `web/src/data/scenes.ts` into the Go catalog without changing keys.

- [ ] **Step 4: Persist the target language**

```go
func (r *Repository) CreateConversation(userID int64, sceneKey, targetLanguage string) (*Conversation, error) {
    conv := &Conversation{UserID: userID, Scene: sceneKey, TargetLanguage: targetLanguage}
    return conv, r.db.Create(conv).Error
}
```

Validate `scene.Get(req.Scene)` and `vi|ja|en` before creating a conversation.

- [ ] **Step 5: Run tests**

Run: `cd server-go && go test ./internal/scene ./internal/chat -v`  
Expected: PASS.

---

### Task 3: NDJSON Streaming and Vocabulary Ownership

**Files:**
- Modify: `server-go/internal/chat/handler.go`
- Modify: `server-go/internal/chat/repository.go`
- Modify: `server-go/internal/chat/service.go`
- Create: `server-go/internal/chat/stream_handler_test.go`
- Modify: `server-go/cmd/server/main.go`

**Interfaces:**
- Produces: `POST /api/chat/stream` emitting `token`, `done`, and `error` NDJSON events.
- Produces: `DELETE /api/vocabulary/:id`.

- [ ] **Step 1: Write failing stream and ownership tests**

```go
func TestWriteStreamEventUsesOneJSONLine(t *testing.T) {
    var buf bytes.Buffer
    require.NoError(t, writeStreamEvent(&buf, StreamEvent{Type: "token", Content: "Xin"}))
    require.Equal(t, "{\"type\":\"token\",\"content\":\"Xin\"}\n", buf.String())
}

func TestDeleteVocabularyScopesToUser(t *testing.T) {
    affected, err := repo.DeleteVocabulary(otherUserID, vocabID)
    require.NoError(t, err)
    require.False(t, affected)
}
```

- [ ] **Step 2: Run tests and verify RED**

Run: `cd server-go && go test ./internal/chat -run 'TestWriteStreamEvent|TestDeleteVocabulary' -v`  
Expected: FAIL because the helpers do not exist.

- [ ] **Step 3: Implement stream output**

```go
type StreamEvent struct {
    Type string `json:"type"`
    Content string `json:"content,omitempty"`
    Data *AIMessageOutput `json:"data,omitempty"`
    Code string `json:"code,omitempty"`
    Message string `json:"message,omitempty"`
}

func writeStreamEvent(w io.Writer, event StreamEvent) error {
    payload, err := json.Marshal(event)
    if err != nil { return err }
    _, err = w.Write(append(payload, '\n'))
    return err
}
```

Set NDJSON/no-buffer headers and call `http.Flusher.Flush()` for each callback from `SendMessageStream`.

- [ ] **Step 4: Implement vocabulary deletion and duplicate reuse**

Use `WHERE id = ? AND user_id = ?` for deletion. Before insert, search by `user_id` and the three language fields and return the existing row when found.

- [ ] **Step 5: Run chat tests**

Run: `cd server-go && go test ./internal/chat -v`  
Expected: PASS.

---

### Task 4: Voice Transcription, Scoring, and TTS Proxy

**Files:**
- Modify: `server-go/internal/pronunciation/handler.go`
- Create: `server-go/internal/pronunciation/handler_test.go`
- Modify: `server-go/cmd/server/main.go`
- Modify: `ai-service/app/api/pronunciation.py`
- Modify: `ai-service/app/services/pronunciation.py`
- Test: `ai-service/tests/test_pronunciation_api.py`

**Interfaces:**
- Produces: `POST /api/pronunciation/transcribe`, `POST /api/pronunciation/evaluate`, `POST /api/pronunciation/tts`.

- [ ] **Step 1: Write failing proxy tests**

```go
func TestTranscribePassesLanguageToAI(t *testing.T) {
    // upload a small MP3 with language=ja to an httptest upstream
    require.Equal(t, "ja", upstreamLanguage)
}

func TestAudioLargerThanLimitReturns413(t *testing.T) {
    require.Equal(t, http.StatusRequestEntityTooLarge, recorder.Code)
}
```

- [ ] **Step 2: Run tests and verify RED**

Run: `cd server-go && go test ./internal/pronunciation -v`  
Expected: FAIL because `Transcribe` and request limits are missing.

- [ ] **Step 3: Implement the bounded multipart proxy**

```go
const maxAudioBytes = 10 << 20

func normalizeLanguage(value string) (string, bool) {
    switch value { case "vi", "ja", "en": return value, true }
    return "", false
}
```

Use `http.MaxBytesReader`, validate MIME/extension, a shared `http.Client{Timeout: 45 * time.Second}`, propagate language, and never write the upload to disk.

- [ ] **Step 4: Add TTS**

```python
@router.post("/pronunciation/tts")
async def tts_endpoint(request: TTSRequest):
    audio = synthesize_speech(request.text, request.language)
    return Response(audio, media_type="audio/mpeg")
```

Limit text to 500 characters and map `vi`, `ja`, `en` to supported voices/instructions.

- [ ] **Step 5: Run pronunciation tests**

Run: `cd server-go && go test ./internal/pronunciation -v`  
Run: `cd ai-service && pytest tests/test_pronunciation_api.py -q`  
Expected: PASS.

---

### Task 5: Miniapp Foundation, Typed API, and Authentication

**Files:**
- Modify: `miniapp/tsconfig.json`
- Modify: `miniapp/package.json`
- Modify: `miniapp/manifest.config.ts`
- Modify: `miniapp/src/http/http.ts`
- Modify: `miniapp/src/http/interceptor.ts`
- Create: `miniapp/src/api/contracts.ts`
- Create: `miniapp/src/api/auth.ts`
- Create: `miniapp/src/api/user.ts`
- Create: `miniapp/src/store/auth.ts`
- Modify: `miniapp/src/router/interceptor.ts`
- Rewrite: `miniapp/src/pages/login/index.vue`
- Create: `miniapp/src/pages/register/index.vue`
- Test: `miniapp/src/utils/ndjson.test.ts`

**Interfaces:**
- Produces: one-token auth store with `token`, `user`, `loginWechat`, `loginAccount`, `register`, and `logout`.
- Produces: generic `request<T>()` that unwraps `{code,message,data}`.

- [ ] **Step 1: Add Vitest and write a failing NDJSON parser test**

```ts
it('keeps partial lines between chunks', () => {
  const parser = createNdjsonParser()
  expect(parser.push('{"type":"token","content":"X')).toEqual([])
  expect(parser.push('in"}\n')).toEqual([{ type: 'token', content: 'Xin' }])
})
```

- [ ] **Step 2: Run test and verify RED**

Run: `cd miniapp && pnpm vitest run src/utils/ndjson.test.ts`  
Expected: FAIL because `createNdjsonParser` does not exist.

- [ ] **Step 3: Fix template type configuration and implement request/auth state**

Remove the stale `wot-design-uni/global.d.ts` entry and use `@wot-ui/ui/global.d.ts`. Replace template refresh-token behavior with:

```ts
export interface AuthState { token: string; user: UserProfile | null }
export const useAuthStore = defineStore('auth', () => {
  const token = ref(uni.getStorageSync('token') || '')
  const user = ref<UserProfile | null>(uni.getStorageSync('user') || null)
  const isLoggedIn = computed(() => Boolean(token.value))
  function logout() { token.value = ''; user.value = null; uni.removeStorageSync('token'); uni.removeStorageSync('user') }
  return { token, user, isLoggedIn, logout }
})
```

- [ ] **Step 4: Implement production login and registration pages**

The login page exposes WeChat and username/password tabs. The registration page validates the exact global constraints and links back to login. Remove hardcoded test account buttons from production UI.

- [ ] **Step 5: Run foundation checks**

Run: `cd miniapp && pnpm vitest run && pnpm type-check`  
Expected: PASS.

---

### Task 6: Learning Dashboard, Scenes, and Streaming Chat

**Files:**
- Create: `miniapp/src/api/scenes.ts`
- Create: `miniapp/src/api/chat.ts`
- Create: `miniapp/src/platform/wechat/stream.ts`
- Create: `miniapp/src/platform/wechat/recorder.ts`
- Create: `miniapp/src/platform/wechat/speech-plugin.ts`
- Create: `miniapp/src/platform/wechat/audio.ts`
- Create: `miniapp/src/composables/useStreamingChat.ts`
- Create: `miniapp/src/components/SceneCard.vue`
- Create: `miniapp/src/components/MessageCard.vue`
- Create: `miniapp/src/components/PronunciationScore.vue`
- Rewrite: `miniapp/src/pages/index/index.vue`
- Create: `miniapp/src/pages/scenes/index.vue`
- Create: `miniapp/src/pages/scenes/detail.vue`
- Create: `miniapp/src/pages/chat/index.vue`
- Create: `miniapp/src/pages/conversations/index.vue`

**Interfaces:**
- Consumes: Task 2 scene APIs and Task 3 NDJSON stream.
- Produces: `startStreamingChat`, `recordAndRecognize`, `evaluateRecording`, and `playText`.

- [ ] **Step 1: Write failing stream adapter tests**

```ts
it('emits tokens before done', () => {
  const events = feedChunks(['{"type":"token","content":"Xin"}\n', '{"type":"done","data":{}}\n'])
  expect(events.map(event => event.type)).toEqual(['token', 'done'])
})
```

- [ ] **Step 2: Run test and verify RED**

Run: `cd miniapp && pnpm vitest run src/platform/wechat/stream.test.ts`  
Expected: FAIL because the adapter does not exist.

- [ ] **Step 3: Implement the dashboard and scene pages**

Load profile, recent conversation, summary, and vocabulary count independently. Persist current language in Pinia. Scene pages load from `/scenes`, not a local duplicate.

- [ ] **Step 4: Implement chat and voice workflow**

`useStreamingChat` appends the user message, appends an empty assistant message, applies each token, then replaces structured fields on `done`. Voice flow is record → plugin recognition or upload fallback → editable transcript → evaluate → send.

- [ ] **Step 5: Implement temporary TTS playback**

Download the authenticated TTS response to a temp path, play with `uni.createInnerAudioContext`, and destroy the context after completion.

- [ ] **Step 6: Run miniapp tests and type check**

Run: `cd miniapp && pnpm vitest run && pnpm type-check`  
Expected: PASS.

---

### Task 7: Vocabulary, Statistics, Profile, and Binding UI

**Files:**
- Create: `miniapp/src/api/vocabulary.ts`
- Create: `miniapp/src/api/stats.ts`
- Create: `miniapp/src/pages/vocabulary/index.vue`
- Create: `miniapp/src/pages/stats/index.vue`
- Rewrite: `miniapp/src/pages/me/me.vue`
- Create: `miniapp/src/pages/account/bind.vue`
- Modify: `miniapp/src/tabbar/config.ts`

**Interfaces:**
- Consumes: vocabulary, stats, profile, and binding APIs from Tasks 1 and 3.
- Produces: final four-tab app navigation.

- [ ] **Step 1: Implement typed APIs and empty/error states**

```ts
export function listVocabulary(params: { language: Language; limit?: number; cursor?: number })
export function deleteVocabulary(id: number)
export function getStatsSummary()
export function getDailyStats(days = 7)
```

- [ ] **Step 2: Implement vocabulary and statistics pages**

Vocabulary supports language filtering, pagination, playback, and deletion confirmation. Statistics displays today, total, streak, and a seven-day bar view using CSS rather than a chart dependency.

- [ ] **Step 3: Implement profile and binding**

Profile supports nickname/avatar update, shows binding state, opens the binding page, and logs out. Binding page shows only the missing identity action and maps HTTP 409 to a clear conflict message.

- [ ] **Step 4: Replace the template tabbar**

Use native WeChat tabbar entries: 学习, 对话, 词汇, 我的. Remove the role-based About entry and template TODOs.

- [ ] **Step 5: Verify the full miniapp build**

Run: `cd miniapp && pnpm lint && pnpm type-check && pnpm build:mp`  
Expected: all commands exit 0 and output exists at `miniapp/dist/build/mp-weixin`.

---

### Task 8: Operations and Product Documentation

**Files:**
- Rewrite: `miniapp/README.md`
- Create: `docs/miniapp/API.md`
- Create: `docs/miniapp/WECHAT_SETUP.md`
- Create: `docs/miniapp/DEPLOYMENT.md`
- Create: `docs/miniapp/TESTING.md`
- Create: `docs/miniapp/PHASE2.md`
- Modify: `nginx/nginx.conf`
- Modify: `.env.example`

**Interfaces:**
- Documents every first-phase API, error code, required environment variable, WeChat permission, deployment setting, and test case.

- [ ] **Step 1: Configure streaming proxy behavior**

```nginx
location = /api/chat/stream {
    proxy_pass http://server-go:8080;
    proxy_http_version 1.1;
    proxy_buffering off;
    proxy_cache off;
    proxy_read_timeout 120s;
}
```

- [ ] **Step 2: Add environment documentation**

Document `WECHAT_APPID`, `WECHAT_SECRET`, API/TTS configuration, public HTTPS API domain, and optional speech plugin AppID/version without including real secrets.

- [ ] **Step 3: Write developer, API, setup, deployment, testing, and phase-two documents**

Include exact commands, paths, request/response examples, privacy behavior, plugin fallback, database migration, and a manual WeChat Developer Tools acceptance matrix.

- [ ] **Step 4: Scan documents for placeholders**

Run: `rg -n 'TBD|TODO|待补充|example\\.com|your-' miniapp/README.md docs/miniapp`  
Expected: no unresolved placeholders except clearly labeled sample values in code blocks.

---

### Task 9: Final Verification

**Files:**
- Verify all modified files.

**Interfaces:**
- Produces: evidence that the core loop meets the design.

- [ ] **Step 1: Run backend tests**

Run: `cd server-go && go test ./...`  
Expected: PASS.

- [ ] **Step 2: Run AI tests**

Run: `cd ai-service && pytest -q`  
Expected: PASS.

- [ ] **Step 3: Run miniapp checks**

Run: `cd miniapp && pnpm vitest run && pnpm lint && pnpm type-check && pnpm build:mp`  
Expected: PASS.

- [ ] **Step 4: Review requirements against the design**

Confirm both login methods, registration, binding, three languages, 20 scenes, text stream, plugin fallback, Whisper, scoring, TTS, history, vocabulary, statistics, profile, privacy, docs, and phase-two plan are represented by code and tests.

- [ ] **Step 5: Inspect the final diff**

Run: `git status --short && git diff --check && git diff --stat`  
Expected: no whitespace errors; unrelated user changes remain untouched.
