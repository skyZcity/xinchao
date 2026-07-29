# WeChat Mini Program Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use compose:subagent (recommended) or compose:execute to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a WeChat Mini Program frontend (unibest + wot-ui-v2) to the XinChao project with WeChat one-click login and debug test accounts.

**Architecture:** New `miniapp/` directory with unibest framework connects to existing Go backend. Backend gets new `/api/auth/wechat` and `/api/auth/test-login` endpoints. Database adds `wechat_id` column to users table.

**Tech Stack:** unibest (Vue3 + Vite5 + uniapp), wot-ui-v2, Go (Gin + GORM), PostgreSQL

## Global Constraints

- Go backend must compile: `cd server-go && go build ./cmd/server/`
- Test login endpoint only available when `server.mode == "debug"`
- WeChat AppID/Secret use placeholder values (user will provide later)
- Miniapp API base URL points to existing Go backend
- Follow existing code patterns (Gin handler → service → repository)

---

### Task 1: Database Migration — Add wechat_id to users

**Covers:** [S1] Database changes

**Files:**
- Create: `server-go/migrations/008_wechat_login.sql`
- Modify: `docker-compose.yml` (add migration mount)

**Interfaces:**
- Produces: `wechat_id TEXT DEFAULT ''` column on `users` table, with unique index

- [ ] **Step 1: Create migration file**

```sql
-- server-go/migrations/008_wechat_login.sql
ALTER TABLE users ADD COLUMN IF NOT EXISTS wechat_id TEXT DEFAULT '';
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_wechat_id ON users (wechat_id) WHERE wechat_id != '';
```

- [ ] **Step 2: Add migration to docker-compose.yml**

Read `docker-compose.yml`, find the postgres volume mounts section, and add:
```yaml
- ./server-go/migrations/008_wechat_login.sql:/docker-entrypoint-initdb.d/008_wechat_login.sql
```

- [ ] **Step 3: Update User model**

In `server-go/internal/user/model.go`, add `WechatID` field to the `User` struct:

```go
type User struct {
    ID        int64     `json:"id" gorm:"primaryKey"`
    Email     string    `json:"email" gorm:"uniqueIndex"`
    Nickname  string    `json:"nickname"`
    Avatar    string    `json:"avatar"`
    GoogleID  string    `json:"google_id" gorm:"column:google_id"`
    WechatID  string    `json:"wechat_id" gorm:"column:wechat_id"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}
```

- [ ] **Step 4: Add GetByWechatID and CreateByWechat to user repository**

In `server-go/internal/user/repository.go`, add:

```go
func (r *Repository) GetByWechatID(wechatID string) (*User, error) {
    var user User
    err := r.db.Where("wechat_id = ?", wechatID).First(&user).Error
    if err != nil {
        return nil, err
    }
    return &user, nil
}

func (r *Repository) CreateByWechat(wechatID, nickname, avatar string) (*User, error) {
    user := &User{
        WechatID: wechatID,
        Nickname: nickname,
        Avatar:   avatar,
    }
    err := r.db.Create(user).Error
    return user, err
}
```

- [ ] **Step 5: Verify Go builds**

Run: `cd server-go && go build ./cmd/server/`
Expected: No errors

- [ ] **Step 6: Commit**

```bash
git add server-go/migrations/008_wechat_login.sql server-go/internal/user/ docker-compose.yml
git commit -m "feat: add wechat_id column and user repository methods"
```

---

### Task 2: Go Backend — WeChat Config & Login Handler

**Covers:** [S2] Backend WeChat login API

**Files:**
- Modify: `server-go/internal/config/config.go` — add WechatConfig
- Modify: `server-go/configs/config.yaml` — add wechat section
- Modify: `server-go/internal/auth/service.go` — add LoginByWechat method
- Modify: `server-go/internal/auth/handler.go` — add LoginByWechat handler
- Modify: `server-go/cmd/server/main.go` — wire new handler + route
- Modify: `.env` and `.env.example` — add WECHAT_APPID, WECHAT_SECRET

**Interfaces:**
- Consumes: `user.Repository.GetByWechatID()`, `user.Repository.CreateByWechat()` from Task 1
- Produces: `POST /api/auth/wechat` endpoint accepting `{ code: string }`, returning `{ token, user }`

- [ ] **Step 1: Add WechatConfig to config.go**

In `server-go/internal/config/config.go`, add after `GoogleConfig`:

```go
type WechatConfig struct {
    AppID  string `yaml:"appid"`
    Secret string `yaml:"secret"`
}
```

Add to the `Config` struct:
```go
Wechat WechatConfig `yaml:"wechat"`
```

Add env overrides in `envOverride`:
```go
if v := os.Getenv("WECHAT_APPID"); v != "" {
    c.Wechat.AppID = v
}
if v := os.Getenv("WECHAT_SECRET"); v != "" {
    c.Wechat.Secret = v
}
```

- [ ] **Step 2: Update config.yaml**

Add to `server-go/configs/config.yaml`:
```yaml
wechat:
  appid: ""
  secret: ""
```

- [ ] **Step 3: Update .env and .env.example**

Add to both `.env` and `.env.example`:
```
WECHAT_APPID=
WECHAT_SECRET=
```

- [ ] **Step 4: Add LoginByWechat to auth service**

In `server-go/internal/auth/service.go`, add the WeChat code2session logic:

```go
import (
    "encoding/json"
    "fmt"
    "net/http"
)

type wechatSessionResp struct {
    OpenID     string `json:"openid"`
    SessionKey string `json:"session_key"`
    UnionID    string `json:"unionid"`
    ErrCode    int    `json:"errcode"`
    ErrMsg     string `json:"errmsg"`
}

func (s *Service) LoginByWechat(code string) (*LoginResult, error) {
    // Exchange code for openid via WeChat API
    url := fmt.Sprintf(
        "https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code",
        s.wechatAppID, s.wechatSecret, code,
    )
    resp, err := http.Get(url)
    if err != nil {
        return nil, fmt.Errorf("failed to call wechat api: %w", err)
    }
    defer resp.Body.Close()

    var session wechatSessionResp
    if err := json.NewDecoder(resp.Body).Decode(&session); err != nil {
        return nil, fmt.Errorf("failed to decode wechat response: %w", err)
    }
    if session.ErrCode != 0 || session.OpenID == "" {
        return nil, fmt.Errorf("wechat error: %s (code: %d)", session.ErrMsg, session.ErrCode)
    }

    // Find or create user by wechat openid
    user, err := s.userRepo.GetByWechatID(session.OpenID)
    if err != nil {
        // User not found, create new
        user, err = s.userRepo.CreateByWechat(session.OpenID, "", "")
        if err != nil {
            return nil, fmt.Errorf("failed to create wechat user: %w", err)
        }
    }

    // Generate JWT
    token, err := jwt.GenerateToken(s.jwtSecret, user.ID, 72*time.Hour)
    if err != nil {
        return nil, fmt.Errorf("failed to generate token: %w", err)
    }

    return &LoginResult{
        Token: token,
        User: UserInfo{
            ID:       user.ID,
            Email:    user.Email,
            Nickname: user.Nickname,
            Avatar:   user.Avatar,
        },
    }, nil
}
```

Note: The `Service` struct needs `wechatAppID` and `wechatSecret` fields. Update the constructor:

```go
type Service struct {
    userRepo      *user.Repository
    jwtSecret     string
    googleClientID string
    wechatAppID   string
    wechatSecret  string
}

func NewService(userRepo *user.Repository, jwtSecret, googleClientID, wechatAppID, wechatSecret string) *Service {
    return &Service{
        userRepo:       userRepo,
        jwtSecret:      jwtSecret,
        googleClientID: googleClientID,
        wechatAppID:    wechatAppID,
        wechatSecret:   wechatSecret,
    }
}
```

Also ensure `LoginResult` and `UserInfo` types exist (check if they already do from the Google login flow, otherwise define them).

- [ ] **Step 5: Add LoginByWechat handler**

In `server-go/internal/auth/handler.go`, add:

```go
type WechatLoginRequest struct {
    Code string `json:"code" binding:"required"`
}

func (h *Handler) LoginByWechat(c *gin.Context) {
    var req WechatLoginRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
        return
    }

    result, err := h.service.LoginByWechat(req.Code)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, result)
}
```

- [ ] **Step 6: Wire into main.go**

In `server-go/cmd/server/main.go`, update the auth service constructor call:
```go
authService := auth.NewService(userRepo, cfg.JWT.Secret, cfg.Google.ClientID, cfg.Wechat.AppID, cfg.Wechat.Secret)
```

Add route (alongside existing auth routes):
```go
authGroup.POST("/auth/wechat", authHandler.LoginByWechat)
```

- [ ] **Step 7: Verify Go builds**

Run: `cd server-go && go build ./cmd/server/`
Expected: No errors

- [ ] **Step 8: Commit**

```bash
git add server-go/internal/config/ server-go/internal/auth/ server-go/cmd/server/main.go server-go/configs/config.yaml .env .env.example
git commit -m "feat: add WeChat login API endpoint"
```

---

### Task 3: Go Backend — Test Login Handler

**Covers:** [S3] Test accounts

**Files:**
- Modify: `server-go/internal/config/config.go` — add TestUsers config
- Modify: `server-go/internal/auth/handler.go` — add TestLogin handler
- Modify: `server-go/cmd/server/main.go` — wire test login route
- Modify: `server-go/configs/config.yaml` — add test users

**Interfaces:**
- Produces: `POST /api/auth/test-login` endpoint (debug mode only) accepting `{ username: string }`, returning `{ token, user }`

- [ ] **Step 1: Add TestUsers to config**

In `server-go/internal/config/config.go`, add:

```go
type TestUserConfig struct {
    Username string `yaml:"username"`
    Nickname string `yaml:"nickname"`
}
```

Add to Config struct:
```go
TestUsers []TestUserConfig `yaml:"test_users"`
```

- [ ] **Step 2: Add test users to config.yaml**

Add to `server-go/configs/config.yaml`:
```yaml
test_users:
  - username: test1
    nickname: "测试用户1"
  - username: test2
    nickname: "测试用户2"
  - username: test3
    nickname: "测试用户3"
```

- [ ] **Step 3: Add TestLogin handler**

In `server-go/internal/auth/handler.go`, add:

```go
type TestLoginRequest struct {
    Username string `json:"username" binding:"required"`
}

func (h *Handler) TestLogin(serverMode string, testUsers []config.TestUserConfig) gin.HandlerFunc {
    return func(c *gin.Context) {
        if serverMode != "debug" {
            c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
            return
        }

        var req TestLoginRequest
        if err := c.ShouldBindJSON(&req); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
            return
        }

        // Find test user
        var nickname string
        found := false
        for _, u := range testUsers {
            if u.Username == req.Username {
                nickname = u.Nickname
                found = true
                break
            }
        }
        if !found {
            c.JSON(http.StatusBadRequest, gin.H{"error": "invalid test user"})
            return
        }

        // Find or create user by email (test users use fake email)
        email := req.Username + "@test.local"
        result, err := h.service.LoginOrCreateByEmail(email)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
            return
        }

        // Update nickname if new user
        if result.User.Nickname == "" {
            result.User.Nickname = nickname
        }

        c.JSON(http.StatusOK, result)
    }
}
```

- [ ] **Step 4: Wire into main.go**

In `server-go/cmd/server/main.go`, add the test login route:
```go
authGroup.POST("/auth/test-login", authHandler.TestLogin(cfg.Server.Mode, cfg.TestUsers))
```

- [ ] **Step 5: Verify Go builds**

Run: `cd server-go && go build ./cmd/server/`
Expected: No errors

- [ ] **Step 6: Commit**

```bash
git add server-go/internal/config/ server-go/internal/auth/ server-go/cmd/server/main.go server-go/configs/config.yaml
git commit -m "feat: add test login endpoint (debug mode only)"
```

---

### Task 4: Create unibest Project with wot-ui-v2

**Covers:** [S4] Miniapp project setup

**Files:**
- Create: `miniapp/` (entire unibest project via CLI)

**Interfaces:**
- Produces: Working unibest project at `miniapp/` with wot-ui-v2 configured

- [ ] **Step 1: Create unibest project**

Run:
```bash
cd /Volumes/out4mac/sources2/zimujun-diy/xinchao
pnpm create unibest miniapp
```

If prompted for features, select:
- UI: wot-ui
- Platform: WeChat Mini Program (mp-weixin)

- [ ] **Step 2: Install dependencies**

Run:
```bash
cd miniapp
pnpm install
```

- [ ] **Step 3: Add wot-ui-v2 if not already included**

Check if `@wot-ui/ui` is in `package.json`. If not:
```bash
pnpm add @wot-ui/ui
pnpm add sass@^1.98.0 -D
```

Configure easycom in `src/pages.json`:
```json
{
  "easycom": {
    "autoscan": true,
    "custom": {
      "^wd-(.*)": "@wot-ui/ui/components/wd-$1/wd-$1.vue"
    }
  }
}
```

- [ ] **Step 4: Add login feature**

Run:
```bash
pnpm create unibest add login
```

This adds login-related pages and utilities from the unibest template.

- [ ] **Step 5: Configure API base URL**

Create or update `miniapp/src/utils/request.ts` (or the existing request config) to point to the Go backend:

```typescript
// API base URL for the Go backend
export const BASE_URL = 'http://192.168.31.171:8080'
```

Note: The exact file depends on unibest's structure (may be in `src/utils/http.ts` or `src/config/index.ts`). Adapt to the actual unibest request module pattern.

- [ ] **Step 6: Verify project runs**

Run:
```bash
cd miniapp
pnpm dev:mp
```
Expected: WeChat DevTools opens and shows the app (may need WeChat DevTools installed)

- [ ] **Step 7: Commit**

```bash
git add miniapp/
git commit -m "feat: init unibest project with wot-ui-v2"
```

---

### Task 5: Miniapp — Login Page with WeChat One-Click Login

**Covers:** [S5] WeChat login flow, [S3] Test login UI

**Files:**
- Create/Modify: `miniapp/src/pages/login/index.vue` — login page
- Create: `miniapp/src/api/auth.ts` — auth API calls
- Create: `miniapp/src/stores/user.ts` — Pinia user store

**Interfaces:**
- Consumes: `POST /api/auth/wechat` and `POST /api/auth/test-login` from Tasks 2-3
- Produces: Login page with WeChat button + test login button

- [ ] **Step 1: Create auth API module**

Create `miniapp/src/api/auth.ts`:

```typescript
import { http } from '@/utils/http'

/** WeChat one-click login */
export function loginByWechat(code: string) {
  return http.post<{ token: string; user: UserInfo }>('/auth/wechat', { code })
}

/** Test login (debug only) */
export function testLogin(username: string) {
  return http.post<{ token: string; user: UserInfo }>('/auth/test-login', { username })
}

export interface UserInfo {
  id: number
  email: string
  nickname: string
  avatar: string
}
```

Note: Adjust the import path based on how unibest's HTTP module is structured. The `http` utility may be from `@/utils/http` or `@/utils/request`.

- [ ] **Step 2: Create user store**

Create `miniapp/src/stores/user.ts`:

```typescript
import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { UserInfo } from '@/api/auth'

export const useUserStore = defineStore('user', () => {
  const token = ref(uni.getStorageSync('token') || '')
  const userInfo = ref<UserInfo | null>(null)

  function setToken(t: string) {
    token.value = t
    uni.setStorageSync('token', t)
  }

  function setUserInfo(info: UserInfo) {
    userInfo.value = info
  }

  function logout() {
    token.value = ''
    userInfo.value = null
    uni.removeStorageSync('token')
  }

  function isLoggedIn() {
    return !!token.value
  }

  return { token, userInfo, setToken, setUserInfo, logout, isLoggedIn }
})
```

- [ ] **Step 3: Create login page**

Create or modify `miniapp/src/pages/login/index.vue`:

```vue
<template>
  <view class="login-page">
    <view class="login-header">
      <image class="logo" src="/static/logo.png" mode="aspectFit" />
      <text class="title">XinChao 越南语陪练</text>
      <text class="subtitle">开始你的越南语学习之旅</text>
    </view>

    <view class="login-actions">
      <!-- WeChat One-Click Login -->
      <wd-button
        type="primary"
        block
        :loading="wechatLoading"
        @click="handleWechatLogin"
      >
        微信一键登录
      </wd-button>

      <!-- Test Login (debug only) -->
      <view class="test-login-section">
        <wd-divider content="测试账号" />
        <view class="test-users">
          <wd-button
            v-for="user in testUsers"
            :key="user.username"
            type="info"
            plain
            size="small"
            :loading="testLoading === user.username"
            @click="handleTestLogin(user.username)"
          >
            {{ user.nickname }}
          </wd-button>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { loginByWechat, testLogin } from '@/api/auth'
import { useUserStore } from '@/stores/user'

const userStore = useUserStore()
const wechatLoading = ref(false)
const testLoading = ref('')

const testUsers = [
  { username: 'test1', nickname: '测试用户1' },
  { username: 'test2', nickname: '测试用户2' },
  { username: 'test3', nickname: '测试用户3' },
]

async function handleWechatLogin() {
  wechatLoading.value = true
  try {
    // Step 1: Get code from WeChat
    const loginRes = await new Promise<UniApp.LoginRes>((resolve, reject) => {
      uni.login({
        provider: 'weixin',
        success: resolve,
        fail: reject,
      })
    })

    // Step 2: Send code to backend
    const res = await loginByWechat(loginRes.code)

    // Step 3: Save token and navigate
    userStore.setToken(res.token)
    userStore.setUserInfo(res.user)
    uni.showToast({ title: '登录成功', icon: 'success' })
    setTimeout(() => {
      uni.switchTab({ url: '/pages/index/index' })
    }, 500)
  } catch (err: any) {
    uni.showToast({ title: err.message || '登录失败', icon: 'none' })
  } finally {
    wechatLoading.value = false
  }
}

async function handleTestLogin(username: string) {
  testLoading.value = username
  try {
    const res = await testLogin(username)
    userStore.setToken(res.token)
    userStore.setUserInfo(res.user)
    uni.showToast({ title: '登录成功', icon: 'success' })
    setTimeout(() => {
      uni.switchTab({ url: '/pages/index/index' })
    }, 500)
  } catch (err: any) {
    uni.showToast({ title: err.message || '登录失败', icon: 'none' })
  } finally {
    testLoading.value = ''
  }
}
</script>

<style scoped>
.login-page {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
  padding: 40rpx;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.login-header {
  display: flex;
  flex-direction: column;
  align-items: center;
  margin-bottom: 80rpx;
}

.logo {
  width: 160rpx;
  height: 160rpx;
  margin-bottom: 24rpx;
}

.title {
  font-size: 40rpx;
  font-weight: bold;
  color: #fff;
  margin-bottom: 12rpx;
}

.subtitle {
  font-size: 28rpx;
  color: rgba(255, 255, 255, 0.8);
}

.login-actions {
  width: 100%;
  padding: 0 20rpx;
}

.test-login-section {
  margin-top: 40rpx;
}

.test-users {
  display: flex;
  gap: 16rpx;
  justify-content: center;
  flex-wrap: wrap;
}
</style>
```

- [ ] **Step 4: Register login page in pages.json**

Ensure `miniapp/src/pages.json` includes:
```json
{
  "pages": [
    {
      "path": "pages/login/index",
      "style": {
        "navigationBarTitleText": "登录"
      }
    },
    {
      "path": "pages/index/index",
      "style": {
        "navigationBarTitleText": "首页"
      }
    }
  ]
}
```

If using unibest's file-based routing, the pages may auto-register. Check the actual routing config.

- [ ] **Step 5: Verify compilation**

Run: `cd miniapp && pnpm dev:mp`
Expected: Login page renders in WeChat DevTools with WeChat login button and test user buttons

- [ ] **Step 6: Commit**

```bash
git add miniapp/src/api/ miniapp/src/stores/ miniapp/src/pages/login/
git commit -m "feat: add login page with WeChat and test login"
```

---

### Task 6: Miniapp — Home Page & Navigation Guard

**Covers:** [S6] Post-login home page

**Files:**
- Create/Modify: `miniapp/src/pages/index/index.vue` — home page
- Modify: `miniapp/src/App.vue` — login check on launch

**Interfaces:**
- Consumes: `useUserStore` from Task 5
- Produces: Home page showing user info, basic navigation

- [ ] **Step 1: Create home page**

Create or modify `miniapp/src/pages/index/index.vue`:

```vue
<template>
  <view class="home-page">
    <view class="user-card" v-if="userStore.userInfo">
      <wd-avatar :src="userStore.userInfo.avatar || '/static/default-avatar.png'" size="80rpx" />
      <view class="user-info">
        <text class="nickname">{{ userStore.userInfo.nickname || '学习者' }}</text>
        <text class="email">{{ userStore.userInfo.email || '微信用户' }}</text>
      </view>
    </view>

    <view class="features">
      <wd-cell title="开始对话" is-link @click="goToChat">
        <template #icon>
          <text class="cell-icon"> </text>
        </template>
      </wd-cell>
      <wd-cell title="词汇本" is-link @click="goToVocabulary">
        <template #icon>
          <text class="cell-icon"> </text>
        </template>
      </wd-cell>
      <wd-cell title="学习统计" is-link @click="goToStats">
        <template #icon>
          <text class="cell-icon"> </text>
        </template>
      </wd-cell>
    </view>

    <wd-button type="error" plain block @click="handleLogout" class="logout-btn">
      退出登录
    </wd-button>
  </view>
</template>

<script setup lang="ts">
import { onShow } from '@dcloudio/uni-app'
import { useUserStore } from '@/stores/user'

const userStore = useUserStore()

onShow(() => {
  if (!userStore.isLoggedIn()) {
    uni.redirectTo({ url: '/pages/login/index' })
  }
})

function goToChat() {
  uni.showToast({ title: '即将开放', icon: 'none' })
}

function goToVocabulary() {
  uni.showToast({ title: '即将开放', icon: 'none' })
}

function goToStats() {
  uni.showToast({ title: '即将开放', icon: 'none' })
}

function handleLogout() {
  userStore.logout()
  uni.redirectTo({ url: '/pages/login/index' })
}
</script>

<style scoped>
.home-page {
  padding: 24rpx;
  min-height: 100vh;
  background: #f5f5f5;
}

.user-card {
  display: flex;
  align-items: center;
  padding: 32rpx;
  background: #fff;
  border-radius: 16rpx;
  margin-bottom: 24rpx;
}

.user-info {
  margin-left: 24rpx;
}

.nickname {
  font-size: 32rpx;
  font-weight: bold;
  display: block;
}

.email {
  font-size: 24rpx;
  color: #999;
  display: block;
  margin-top: 4rpx;
}

.features {
  background: #fff;
  border-radius: 16rpx;
  overflow: hidden;
}

.cell-icon {
  margin-right: 12rpx;
}

.logout-btn {
  margin-top: 40rpx;
}
</style>
```

- [ ] **Step 2: Add App.vue login guard**

In `miniapp/src/App.vue`, add an `onLaunch` check:

```typescript
import { useUserStore } from '@/stores/user'

onLaunch(() => {
  const userStore = useUserStore()
  // If not on login page and not logged in, redirect to login
  const pages = getCurrentPages()
  if (pages.length > 0) {
    const currentPage = '/' + pages[pages.length - 1].route
    if (currentPage !== '/pages/login/index' && !userStore.isLoggedIn()) {
      uni.redirectTo({ url: '/pages/login/index' })
    }
  }
})
```

- [ ] **Step 3: Verify full flow**

Run: `cd miniapp && pnpm dev:mp`
Test: Open in WeChat DevTools → should see login page → click test user → should navigate to home page → verify user info displayed

- [ ] **Step 4: Commit**

```bash
git add miniapp/src/pages/index/ miniapp/src/App.vue
git commit -m "feat: add home page with user info and navigation guard"
```

---

### Task 7: Integration Verification

**Covers:** All spec sections

- [ ] **Step 1: Start Go backend**

```bash
cd server-go && go run ./cmd/server/
```

- [ ] **Step 2: Test WeChat login endpoint (with curl)**

```bash
curl -X POST http://localhost:8080/api/auth/wechat \
  -H "Content-Type: application/json" \
  -d '{"code":"test_code"}'
```
Expected: Error from WeChat API (since code is invalid), but endpoint responds

- [ ] **Step 3: Test test-login endpoint**

```bash
curl -X POST http://localhost:8080/api/auth/test-login \
  -H "Content-Type: application/json" \
  -d '{"username":"test1"}'
```
Expected: Returns `{ token: "..." }` with valid JWT

- [ ] **Step 4: Run miniapp**

```bash
cd miniapp && pnpm dev:mp
```
Verify in WeChat DevTools:
1. Login page shows
2. Test user buttons work
3. Login succeeds and navigates to home
4. Home page shows user info

- [ ] **Step 5: Final commit**

```bash
git add -A
git commit -m "feat: complete WeChat miniapp with login and test accounts"
```
