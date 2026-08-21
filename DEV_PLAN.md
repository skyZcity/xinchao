# XinChao 开发计划

> 更新于 2026-08-18。Phase 1-11 已完成。PWA 离线支持 + GitHub Actions CI/CD 落地，全栈可离线学习 + 自动化回归保障。

---

## 一、当前状态

### 功能矩阵

| 模块 | 状态 | 备注 |
|------|------|------|
| 认证（邮箱验证码 / Google OAuth / JWT） | ✅ | |
| AI 对话（6 场景 / Socket.IO 流式 / LangGraph） | ✅ | 20 个场景，parallel context lookups |
| RAG 知识库（pgvector / 向量检索） | ✅ | 流式 PDF/URL 上传，embedding 缓存 |
| 生词本 / 学习统计（O(1) 累计读）/ 学习档案 | ✅ | 每 20 条消息触发一次档案更新 |
| 会员体系（Free/Pro / Stripe / Redis 缓存） | ✅ | 5 min TTL，写失效 |
| 发音评分（Whisper + 文本相似度） | ✅ | 流式音频代理 |
| 游戏化（每日任务 / 成就 / 积分等级） | ✅ | 全量接入；成就计数器全维护；CheckAchievements 异步重评 |
| AI 课程生成 | ✅ | 缓存 |
| 用户自定义 LLM 配置 | ✅ | |
| Docker Compose 五服务 + Nginx | ✅ | |
| 闪卡 SRS（SM-2 单轮 UPSERT，~1800 预置卡） | ✅ | vi 24组/599卡，ja 26组/589卡，en 23组/605卡 |
| 语法学习中心（vi/ja/en 110 点，AI 练习，缓存 1h） | ✅ | RelatedIDs 已全部审计有效；**SRS 复习已接入**（Phase 7.2） |
| 字母/音韵（vi 字母+六声调，ja 五十音，en IPA） | ✅ | |
| 日语学习中心（学习路径 / JLPT / 动词变形 / 假名配对） | ✅ | 6 阶段路径，JLPT N5-N1，词汇卡组进度条 |
| Learn 门户（/learn 聚合四大模块，待复习横幅） | ✅ | 闪卡 + 语法双待复习横幅（Phase 7.2） |
| **统一学习路径 + 弱项推荐（/api/learn/path）** | ✅ | 跨模块进度聚合 + AI 弱项检测 + 下一步推荐（Phase 7.3） |
| Furigana 注音工具（`漢{かん}字{じ}` → `<ruby>`） | ✅ | MessageCard/Flashcard/Vocabulary 复用 |
| 前端测试（vitest + jsdom，53 测试） | ✅ | furigana / audio / i18n 三个模块 |
| PWA 离线支持（vite-plugin-pwa + IndexedDB 数据缓存） | ✅ | 83 资源预缓存，闪卡/语法离线可用（Phase 11） |
| CI/CD（GitHub Actions：lint → test → build → docker push） | ✅ | 三服务并行 CI + 多架构 release（Phase 11） |

### 技术栈

- **前端：** Vue 3 + Vite + TypeScript + Element Plus + Pinia + Vue Router + **vitest**
- **后端：** Go + Gin + GORM + Redis + JWT + Socket.IO
- **AI：** Python + FastAPI + LangChain + LangGraph
- **数据库：** PostgreSQL 16 + pgvector
- **部署：** Docker Compose + Nginx

### 测试状态

- Go：10 个测试包全绿（auth/chat/flashcard/grammar/learn/phonetics/pronunciation/scene/srs/user/jwt）
- Python：16 个测试（grammar_exercise 缓存+JSON 提取 14 个，pronunciation 2 个）
- 前端：53 个测试全绿（furigana 12 / audio 21 / i18n 20）

### 内容资产盘点

| 资产 | 数量 | 位置 |
|------|------|------|
| 场景（Scene） | 20 个 | `server-go/internal/scene/catalog.go` |
| 语法点（vi/ja/en） | 110 点（vi 30 / ja 50 / en 30） | `server-go/internal/grammar/*_data.go` |
| 闪卡卡组 | 73 组（vi 24 / ja 26 / en 23） | `server-go/internal/flashcard/seed_*.go` |
| 闪卡卡片 | ~1793 张（vi 599 / ja 589 / en 605） | 同上 |
| 每日任务模板 | 7 个 | `server-go/internal/gamification/model.go` |
| 成就徽章 | 17 个 | 同上 |

---

## 二、已识别的 Gap

| 编号 | Gap | 影响 | 修复难度 | 优先级 |
|------|-----|------|----------|--------|
| ~~**G-1**~~ | ~~**游戏化事件未全量接入**~~ | ~~每日任务永远无法完成；成就无法解锁~~ | ~~低~~ ✅ Phase 7.1 已修复 |
| ~~**G-2**~~ | ~~**成就统计字段未维护**~~ | ~~新手成就永不触发~~ | ~~低~~ ✅ Phase 7.1 已修复 |
| ~~**G-9**~~ | ~~**前端无测试**~~ | ~~UI 回归全靠手工~~ | ~~中~~ ✅ Phase 7.4 已修复 |
| ~~**G-3**~~ | ~~**语法无 SRS 复习**~~ | ~~语法遗忘率高，学习闭环不完整~~ | ~~中~~ ✅ Phase 7.2 已修复 |
| ~~**G-5**~~ | ~~**无统一学习路径**~~ | ~~新手迷茫，留存率低~~ | ~~中~~ ✅ Phase 7.3 已修复 |
| ~~**G-10**~~ | ~~**无弱项检测与个性化推荐**~~ | ~~AI 能力未充分利用~~ | ~~中~~ ✅ Phase 7.3 已修复 |
| **G-4** | ~~无听力理解练习~~：平台只有发音评分（说），没有听力理解（听） | 语言学习四大技能缺一 | ~~中~~ | ✅ Phase 8 已交付 |
| **G-6** | **无 JLPT/VSTEP 模考**：日语和越南语能力考是核心用户目标，但无模拟测试 | 错失高价值用户群 | 中（题库 + 计时 + 评分 + 弱点分析） | P1 |
| ~~**G-7**~~ | ~~**无 PWA / 离线支持**~~ | ~~移动端体验差，通勤场景流失~~ | ~~中~~ ✅ Phase 11 已修复 |
| ~~**G-8**~~ | ~~**无 CI/CD**~~ | ~~每次发布手工操作，回归风险高~~ | ~~中~~ ✅ Phase 11 已修复 |

---

## 三、Phase 7 剩余工作

### Phase 7.2：语法 SRS 复习（G-3）— ✅ 已完成

**提交：** `3d3bc63 feat(grammar-srs): Phase 7.2 — grammar spaced repetition review`

**完成内容：**
- 提取共享 SM-2 调度包 `internal/srs/`（flashcard 和 grammar 共用）
- 新增 migration 0023（grammar_reviews 表，复合索引 user_id + next_review）
- 单轮 SM-2 UPSERT（与闪卡相同的原子 read-compute-write 模式）
- `GET /api/grammar/:lang/due`：查询待复习语法点（含 title/pattern/explanation 元数据）
- `POST /api/grammar/:lang/review`：记录复习质量，SM-2 调度
- 新增每日任务类型 `review_grammar`（target 5, reward 10）
- GrammarDetail.vue 加入复习按钮 + 下次复习时间显示
- Learn.vue 语法待复习横幅（绿色，与闪卡横幅并列）
- GrammarReview.vue 完整复习流（自测 → 显示解释 → 质量 0-5 评分 → 进度条 → 完成摘要）
- 路由 `/learn/grammar/review`

### Phase 7.3：统一学习路径与弱项推荐（G-5 + G-10）— ✅ 已完成

**提交：** `feat(learn-path): Phase 7.3 — unified learning path + weak-point recommendations`

**后端：**
- 新增 `internal/learn/` 包（service + handler），聚合跨模块数据
- `GET /api/learn/path` 返回：
  - `completed_modules`：字母（vi/ja 标记位）/ 语法（grammar_reviews 计数 / 目录总量）/ 闪卡（BatchDeckStats learned%）/ 对话（累计会话数）
  - `recommended_next`：规则引擎 — 取学习路径中第一个未完成模块
  - `today_todo`：闪卡待复习数 + 语法待复习数 + 每日任务进度
  - `weak_points`：从 learning_profiles.weaknesses 文本中关键词匹配语法 topic（中英双语），输出推荐语法点
- 语法仓库新增 `CountReviewedByLang`（按 lang 前缀 LIKE 过滤）和 `DueCount`
- 语法服务新增 `CountReviewedByLang` / `GrammarDueCount`
- 共享 SM-2 包 `internal/srs/` 复用（flashcard + grammar）

**前端：**
- `api/learn.ts` 新增 `getLearningPath` 及 ModuleProgress / Recommendation / TodayTodo / WeakPoint 类型
- Home.vue：新增"今日学习"卡片（推荐下一步 + 闪卡/语法待复习统计），登录后展示
- Learn.vue：新增"学习路径"进度条（字母 → 语法 → 闪卡 → 对话），按当前语言过滤，含下一步推荐横幅
- Stats.vue：新增"弱项分析与推荐"板块，从学习档案 weaknesses 提取，点击直达对应语法练习

**验收：** 新用户看到"从越南语字母开始"；学完字母后推荐"基础语法"；聊天中频繁被纠正量词后（weaknesses 含"量词/classifier"关键词）Stats 页推荐"量词"语法点

---

### Phase 7.4：前端测试框架（G-9）— ✅ 已完成

**完成内容：**
- vitest + jsdom 测试框架搭建（setup file 中 mock speechSynthesis / Audio / URL）
- furigana 模块 12 个测试（注音转换、ruby 标签生成、边界情况）
- audio 模块 21 个测试（TTS 模式、速率选择、语音偏好、stopAll）
- i18n 模块 20 个测试（t() / tLang() / setUILang / useUI）
- 53 个测试全绿，为后续前端改动提供回归保障

### Phase 11：平台与 DevOps（G-7 + G-8）— ✅ 已完成

**提交：** `feat(pwa-ci): Phase 11 — PWA offline support + GitHub Actions CI/CD`

**PWA（G-7）：**
- `vite-plugin-pwa`（workbox generateSW）：83 个静态资源预缓存（~1.2 MB），应用壳离线可用
- `src/utils/offline.ts`：IndexedDB 数据缓存层（`xinchao-offline` DB，5 分钟 TTL）
  - `cacheDecks` / `cacheCards` / `cacheGrammarPoints` — 网络成功时镜像写入
  - `getDecksFromCache` / `getCardsFromCache` / `getGrammarFromCache` — 离线降级读取
  - `fetchWithOfflineFallback` — 统一包装函数（网络优先 → 缓存降级 → 抛 OFFLINE_NO_CACHE）
- `api/learn.ts`：`listDecks` / `listCards` / `listGrammarPoints` 接入离线降级
- `public/offline.html`：离线兜底页（显示状态 + 自动重连检测）
- `index.html`：PWA meta 标签（theme-color、apple-touch-icon、description）
- `vite.config.ts`：VitePWA 插件配置（manifest + workbox runtimeCaching network-first API）

**CI/CD（G-8）：**
- `.github/workflows/ci.yml`：push main / PR 触发，三服务并行：
  - Go：`go vet` + `go test -race` + `go build` + Docker 冒烟构建
  - Python：`py_compile` + Docker 冒烟构建
  - Web：vue-tsc（容忍 4 个预存错误）+ vitest + vite build + Docker 冒烟构建
  - pnpm store 缓存（key 基于 pnpm-lock.yaml）
- `.github/workflows/release.yml`：语义化 tag（v*.*.*）触发：
  - 多架构（linux/amd64, linux/arm64）Docker 镜像构建 + 推送 Docker Hub
  - Buildx registry cache 加速
  - GitHub Release 自动生成（changelog from git log）
- `DEPLOY.md`：首次设置指南（Docker Hub secrets、打 tag 发布流程、PWA 测试方法）

---

## 四、Phase 8+ 路线图

### Phase 8：听力与口语（G-4）— ✅ 已完成

| 功能 | 描述 | 状态 |
|------|------|------|
| 听力理解练习 | TTS 生成音频 → 用户听音选义/听写；选择题 + 听写两种题型；`/learn/listening` | ✅ |
| 对话式口语练习 | 在现有发音评分基础上增加"跟读→AI 反馈→改进"循环 | 待做（stretch） |
| 影子跟读（Shadowing） | 播放原声 → 用户跟读 → 逐句对比评分 | 待做（stretch） |
| 听力词汇卡组 | 纯音频闪卡（正面播放音频，用户回想意思） | 待做（stretch） |

> 核心 MVP 已交付：确定性练习生成器（`internal/listening/generator.go`，从语法/闪卡目录提取例句，零 LLM 调用）+ Vue 练习页（语言/题型选择 → 播放 TTS → 答题 → 反馈 → 计分）。

### Phase 9：能力考模考（G-6）— ✅ 已完成

| 功能 | 描述 | 状态 |
|------|------|------|
| JLPT N5-N4 模考 | 词汇、语法、读解、听解四部分；计时模式；自动评分 | ✅ |
| VSTEP A2-B1 模考 | 越南语能力考模拟（听、说、读、写） | ✅（词汇/语法/阅读/听力四部分） |
| 弱点分析 | 按题型/知识点分解得分，推荐针对性练习 | ✅（< 60% 的部分标记为弱点） |
| 错题本 | 自动收集模考错题，生成专项闪卡 | ✅（自动保存，DB 存储；生成闪卡为 stretch） |

> 核心 MVP 已交付：确定性题目生成器（`internal/mockexam/generator.go`，从语法/闪卡目录提取，零 LLM 调用）+ 4 种题型（词汇/语法填空/读解/听解）+ 计时模考页（答题卡片/标记/调色板导航）+ 成绩页（各部分得分条 + 弱点分析 + 错题本）。

### Phase 10：社交与留存（部分 G-10）— ✅ 已完成

| 功能 | 描述 |
|------|------|
| 连续学习冻结卡 | 消耗积分购买"streak freeze"， missed day 不中断连续学习 |
| 每周挑战 | 自定义周目标（如"本周复习 50 张卡"），完成获额外积分 |
| 学习分享卡片 | 生成精美图片（学习时长/连续天数/成就），分享到社交网络 |
| 好友系统 | 添加好友、查看好友学习动态、好友排行榜 |

### Phase 11：平台与 DevOps（G-7 + G-8）— 1-2 周

| 功能 | 描述 |
|------|------|
| PWA 离线支持 | Vite PWA 插件；闪卡/语法离线可用（IndexedDB 缓存）；后台同步 |
| CI/CD | GitHub Actions：lint → test → build → docker push → deploy |
| 监控告警 | Prometheus + Grafana；关键指标（AI 延迟、错误率、DB 连接池） |
| 管理后台 | 内容管理（语法点 CRUD、场景管理、闪卡卡组管理）；用户管理 |

### Phase 12：内容扩展（持续）

| 方向 | 描述 |
|------|------|
| 语法点扩充 | vi/ja/en 各增至 200+ 点；按 JLPT/VSTEP 等级标注 |
| 场景扩充 | 从 20 个增至 40+；增加视频/图片素材 |
| 中文学习（HSK） | 新增中文作为目标语言（当前 vi/ja/en，可扩展到 zh） |
| 视频内容 | 真实场景对话视频 + 交互式字幕学习 |

---

## 五、Phase 依赖关系

```
Phase 7.1 (✅) ──→ Phase 7.2 (语法SRS) ──→ Phase 7.3 (学习路径)
                                            ↑
Phase 7.4 (✅) ─────────────────────────────┘
     (前端测试框架，为 7.2/7.3 的前端改动提供安全保障)

Phase 7.x (全部完成) ──→ Phase 11 (PWA+CI/CD) ──→ Phase 8 (听力) / Phase 9 (模考)
Phase 8 + Phase 9 (模考) ──→ Phase 10 (社交)
Phase 11 (CI/CD) ──→ 所有后续 Phase 的部署自动化
```

**关键依赖说明：**
- Phase 7.2 的语法 SRS 数据（grammar_reviews）是 Phase 7.3 学习路径"今日待办"的数据源之一
- Phase 7.4 的前端测试已在 Phase 7.2/7.3 之前完成，为大规模前端改动提供安全保障
- Phase 11 的 CI/CD 应在 Phase 8+ 开始**之前**搭建，否则后续功能的回归风险随代码量增长
- Phase 8 的听力练习依赖 Phase 7.3 的学习路径（推荐"听力练习"作为下一步）

---

## 六、下一步行动

**立即执行（本周）：**
1. [x] **Phase 7.2**：语法 SRS 复习（G-3）— ✅ 已完成
2. [x] **Phase 7.3**：统一学习路径（G-5 + G-10）— ✅ 已完成
3. [x] **Phase 7.4**：前端测试框架（G-9）— ✅ 已完成
4. [x] **Phase 11**：PWA + CI/CD（G-7 + G-8）— ✅ 已完成

**下周：**
5. [x] **Phase 8**：听力与口语（G-4）— ✅ 已完成
6. [x] **Phase 9**：JLPT/VSTEP 能力考模考（G-6）— ✅ 已完成

**本月内：**
4. [x] **Phase 8**：听力与口语（G-4）— ✅ 已完成
5. [x] **Phase 9**：能力考模考（G-6）— ✅ 已完成
6. [x] **Phase 10**：社交与留存（G-10）— ✅ 已完成

---

## 七、风险与缓解

| 风险 | 缓解 |
|------|------|
| 语法 SRS 与闪卡 SRS 逻辑重复 | 提取 SM-2 调度为共享包（`internal/srs/`），flashcard 和 grammar 共用 |
| 听力练习需要大量音频资源 | 先用 TTS 动态生成，不预存音频文件；后续再考虑真人录音 |
| PWA 离线缓存与实时数据同步冲突 | 采用"离线优先 + 后台同步"策略；冲突时以服务端为准 |
| 能力考题库版权风险 | 使用 AI 生成模拟题（已有 course generation 基础设施），不直接复制真题 |
| 学习路径推荐引擎过度复杂 | MVP 阶段用规则引擎（基于进度 + weakpoints topic 匹配），不引入 ML；后续再考虑 AI 推荐 |
| 前端测试覆盖不足导致回归 | Phase 7.4 已建立框架；Phase 7.2/7.3 的前端改动需同步补充测试 |

---

## 八、技术债与优化项

| 编号 | 项目 | 影响 | 优先级 |
|------|------|------|--------|
| T-1 | `total_messages_all` 修复（Phase 7.1 已修复，需验证生产环境） | 成就触发准确性 | 高 |
| T-2 | 闪卡 SRS 单轮 UPSERT 在并发场景下的锁竞争 | 高并发性能 | 中 |
| T-3 | 语法练习 1h 缓存未考虑用户水平差异 | 练习质量 | 中 |
| T-4 | 学习档案每 20 条消息触发一次，高频用户可能延迟 | 档案更新及时性 | 低 |
| T-5 | 前端无 TypeScript 严格模式（`strict: false`） | 类型安全 | 低 |
| T-6 | Go 后端无结构化日志（zap/logrus） | 可观测性 | 中 |
| T-7 | Python AI 服务无请求超时 | 资源泄漏 | 中 |

---

## 九、指标与成功标准

| 指标 | 当前 | 目标（3 个月） |
|------|------|----------------|
| 次日留存 | 未知（无埋点） | > 40% |
| 7 日留存 | 未知 | > 25% |
| 日均消息数 | 未知 | > 20 |
| 闪卡复习完成率 | 未知 | > 60% |
| 语法 SRS 复习参与率 | 0%（无功能） | > 30% |
| 听力练习参与率 | 0%（无功能） | > 20% |
| 模考参与率 | 0%（无功能） | > 10% |

**注：** 需要先接入埋点（PostHog / Mixpanel）才能追踪上述指标。建议 Phase 11 CI/CD 完成后立即接入。
