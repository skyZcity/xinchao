# XinChao Miniapp Bilingual Theme Refresh Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make Chinese comparison explicit throughout the WeChat learning experience and unify all core pages under one polished visual system.

**Architecture:** Extend the scene keyword response with a backward-compatible Chinese field, then render all learning cards with a consistent target-language/Chinese hierarchy. Define global visual tokens in the existing shared stylesheet and apply them to the existing Vue pages without adding dependencies or changing navigation.

**Tech Stack:** Go 1.26, Gin, UniApp, Vue 3, TypeScript, SCSS, Wot UI, pnpm.

## Global Constraints

- Verify only `mp-weixin`.
- Do not add a UI framework, image dependency, database migration, or network dependency.
- Every learning phrase must place its Chinese comparison directly beside or below the target-language content.
- Preserve existing authentication, streaming, recording, TTS, vocabulary, and statistics behavior.
- Preserve unrelated working-tree changes.

---

### Task 1: Chinese Scene Keyword Contract

**Files:**
- Modify: `server-go/internal/scene/catalog.go`
- Modify: `server-go/internal/scene/handler_test.go`
- Modify: `miniapp/src/api/contracts.ts`

**Interfaces:**
- Produces: `scene.Keyword{Vi, Ja, En, Zh string}` serialized as `vi`, `ja`, `en`, `zh`.
- Produces: `SceneKeyword.zh: string`.

- [ ] **Step 1: Write the failing catalog test**

```go
func TestEverySceneKeywordHasChineseComparison(t *testing.T) {
    for _, item := range List("all") {
        for _, word := range item.Keywords {
            if word.Zh == "" {
                t.Fatalf("scene %q has keyword without Chinese comparison", item.Key)
            }
        }
    }
}
```

- [ ] **Step 2: Verify the test fails**

Run: `docker build --target builder -t xinchao-server-go-test server-go && docker run --rm xinchao-server-go-test go test ./internal/scene -run TestEverySceneKeywordHasChineseComparison -v`  
Expected: FAIL because `Keyword.Zh` does not exist.

- [ ] **Step 3: Add the field and all Chinese values**

```go
type Keyword struct {
    Vi string `json:"vi"`
    Ja string `json:"ja"`
    En string `json:"en"`
    Zh string `json:"zh"`
}
```

Every catalog keyword receives a concise Chinese meaning, such as `{"Xin chào", "こんにちは", "Hello", "你好"}`.

- [ ] **Step 4: Update the miniapp contract and pass tests**

```ts
export interface SceneKeyword {
  vi: string
  ja: string
  en: string
  zh: string
}
```

Run: `docker run --rm xinchao-server-go-test go test ./internal/scene -v`  
Expected: PASS.

---

### Task 2: Shared Theme and Bilingual Learning Cards

**Files:**
- Modify: `miniapp/src/style/index.scss`
- Modify: `miniapp/src/uni.scss`
- Modify: `miniapp/pages.config.ts`
- Modify: `miniapp/src/components/MessageCard.vue`
- Modify: `miniapp/src/components/SceneCard.vue`
- Modify: `miniapp/src/pages/scenes/detail.vue`
- Modify: `miniapp/src/pages/vocabulary/index.vue`

**Interfaces:**
- Consumes: `SceneKeyword.zh`.
- Produces: global CSS variables `--xc-*` for color, radius, border, and shadow.
- Produces: `primaryText`, `pronunciationText`, and language-label rendering for AI messages.

- [ ] **Step 1: Define shared visual tokens**

```scss
page {
  --xc-primary: #ff6b45;
  --xc-primary-dark: #e95432;
  --xc-accent: #6d5ce7;
  --xc-ink: #202333;
  --xc-muted: #737b8c;
  --xc-surface: #fffdfa;
  --xc-border: rgba(84, 78, 110, 0.1);
  --xc-shadow: 0 12rpx 36rpx rgba(49, 42, 76, 0.08);
  color: var(--xc-ink);
  background: #f8f6f2;
}
```

Update Wot UI primary variables and navigation colors to the same warm orange.

- [ ] **Step 2: Give messages an explicit Chinese comparison block**

```vue
<text class="main-text">{{ primaryText(message, language) }}</text>
<text v-if="pronunciationText(message, language)" class="pronunciation">
  {{ pronunciationText(message, language) }}
</text>
<view class="translation">
  <text class="translation-label">中文对照</text>
  <text>{{ message.chinese }}</text>
</view>
```

Also show grammar and explanation in a restrained note card.

- [ ] **Step 3: Render scene and vocabulary cards bilingually**

Scene detail selects `vi|ja|en` from the current preference and places `word.zh` below it. Vocabulary keeps the current target phrase and Chinese as the primary pair, with other languages in a secondary section.

- [ ] **Step 4: Run miniapp static checks**

Run: `cd miniapp && pnpm lint && pnpm type-check`  
Expected: PASS.

---

### Task 3: Core Page Visual Unification

**Files:**
- Modify: `miniapp/src/pages/index/index.vue`
- Modify: `miniapp/src/pages/login/index.vue`
- Modify: `miniapp/src/pages/register/index.vue`
- Modify: `miniapp/src/pages/scenes/index.vue`
- Modify: `miniapp/src/pages/conversations/index.vue`
- Modify: `miniapp/src/pages/chat/index.vue`
- Modify: `miniapp/src/pages/stats/index.vue`
- Modify: `miniapp/src/pages/me/me.vue`
- Modify: `miniapp/src/pages/account/bind.vue`
- Modify: `miniapp/src/tabbar/config.ts`
- Modify: `miniapp/README.md`

**Interfaces:**
- Consumes: the `--xc-*` design tokens from Task 2.
- Preserves: every current page route and event handler.

- [ ] **Step 1: Unify page backgrounds and cards**

All pages use the shared canvas, 28rpx horizontal spacing, 26–30rpx card radius, a subtle border, and shared shadow. Remove unrelated green/blue/pink hero gradients; use orange for user/action surfaces and indigo for AI/information surfaces.

- [ ] **Step 2: Improve page hierarchy**

Add concise eyebrow labels, supporting copy, consistent section headers, language badges, and restrained icon wells. Keep primary actions high contrast and secondary actions neutral.

- [ ] **Step 3: Align navigation**

Set navigation background to `#fffdfa`, selected tab color to `#ff6b45`, unselected color to `#8a8794`, and tab background to `#fffdfa`.

- [ ] **Step 4: Document bilingual presentation**

Add a README section stating that chat, scene vocabulary, and saved vocabulary always show Chinese comparison and that the selected language controls the primary phrase.

- [ ] **Step 5: Run complete verification**

```bash
docker build --target builder -t xinchao-server-go-test server-go
docker run --rm xinchao-server-go-test go test ./...
cd miniapp
pnpm lint
pnpm vitest run --config vitest.config.ts
pnpm type-check
SKIP_OPEN_DEVTOOLS=true pnpm build:mp
```

Expected: all tests and checks pass, and `dist/build/mp-weixin/app.json` contains the four tabs `学习/对话/词汇/我的`.
