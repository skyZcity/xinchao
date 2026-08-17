# XinChao 开发计划

> 更新于 2026-08-17。Phase 1-6 已完成，工作区干净。

---

## 一、当前状态（Phase 1-6 ✅）

### 功能矩阵

| 模块 | 状态 | 备注 |
|------|------|------|
| 认证（邮箱验证码 / Google OAuth / JWT） | ✅ | |
| AI 对话（6 场景 / Socket.IO 流式 / LangGraph） | ✅ | 20 个场景，parallel context lookups |
| RAG 知识库（pgvector / 向量检索） | ✅ | 流式 PDF/URL 上传，embedding 缓存 |
| 生词本 / 学习统计（O(1) 累计读）/ 学习档案 | ✅ | 每 20 条消息触发一次档案更新 |
| 会员体系（Free/Pro / Stripe / Redis 缓存） | ✅ | 5 min TTL，写失效 |
| 发音评分（Whisper + 文本相似度） | ✅ | 流式音频代理 |
| 游戏化（每日任务 / 成就 / 积分等级） | ⚠️ | 仅闪卡事件接入；聊天/语法/字母未触发（见 Gap-1） |
| AI 课程生成 | ✅ | 缓存 |
| 用户自定义 LLM 配置 | ✅ | |
| Docker Compose 五服务 + Nginx | ✅ | |
| 闪卡 SRS（SM-2 单轮 UPSERT，~1800 预置卡） | ✅ | vi 24组/599卡，ja 26组/589卡，en 23组/605卡 |
| 语法学习中心（vi/ja/en 110 点，AI 练习，缓存 1h） | ✅ | RelatedIDs 已全部审计有效 |
| 字母/音韵（vi 字母+六声调，ja 五十音，en IPA） | ✅ | |
| 日语学习中心（学习路径 / JLPT / 动词变形 / 假名配对） | ✅ | |
| Learn 门户（/learn 聚合四大模块，待复习横幅） | ✅ | |
| Furigana 注音工具（`漢{かん}字{じ}` → `<ruby>`） | ✅ | MessageCard/Flashcard/Vocabulary 复用 |

### 技术栈

- **前端：** Vue 3 + Vite + TypeScript + Element Plus + Pinia + Vue Router
- **后端：** Go + Gin + GORM + Redis + JWT + Socket.IO
- **AI：** Python + FastAPI + LangChain + LangGraph
- **数据库：** PostgreSQL 16 + pgvector
- **部署：** Docker Compose + Nginx

### 测试状态

- Go：9 个测试包全绿（auth/chat/flashcard/grammar/phonetics/pronunciation/scene/user/jwt）
- Python：16 个测试（grammar_exercise 缓存+JSON 提取 14 个，pronunciation 2 个）
- 前端：无测试框架（无 vitest/jest）

---

## 二、已识别的 Gap

| 编号 | Gap | 影响 | 修复难度 |
|------|-----|------|----------|
| **G-1** | **游戏化事件未全量接入**：`RecordAction` 仅闪卡触发；聊天发消息、存生词、学语法、学字母均未触发每日任务和成就 | 每日任务"发送5条消息""学3个生词"等永远无法完成；成就"百句突破""词汇收集者"无法解锁 | 低（在 chat service recordSideEffects 和 grammar handler 中补调 `RecordAction`） |
| **G-2** | **成就统计字段未维护**：`AchievementStats.TotalCardsReviewed`、`GrammarPointsLearned`、`DecksCompleted`、`AlphabetCompletedVI/JA` 无写入路径，`CheckAchievements` 永远判 false | "百词斩""语法入门""五十音达人"等新手成就永不触发 | 低（在对应 action 处理时 increment 计数器） |
| **G-3** | **语法无 SRS 复习**：语法点学完即止，没有间隔重复机制；闪卡 SRS 只覆盖词汇 | 语法遗忘率高，学习闭环不完整 | 中（需新增 grammar_reviews 表 + SM-2 调度 + 复习 UI） |
| **G-4** | **无听力理解练习**：平台只有发音评分（说），没有听力理解（听） | 语言学习四大技能缺一 | 中（TTS 生成音频 + 选择题/听写 UI） |
| **G-5** | **无统一学习路径**：各模块（字母/语法/闪卡/对话）彼此孤立，用户不知道下一步该学什么 | 新手迷茫，留存率低 | 中（跨模块进度聚合 + 推荐引擎） |
| **G-6** | **无 JLPT/VSTEP 模考**：日语和越南语能力考是核心用户目标，但无模拟测试 | 错失高价值用户群 | 中（题库 + 计时 + 评分 + 弱点分析） |
| **G-7** | **无 PWA / 离线支持**：纯 Web SPA，无离线能力，闪卡/语法无法在无网时使用 | 移动端体验差，通勤场景流失 | 中（Vite PWA 插件 + IndexedDB 缓存） |
| **G-8** | **无 CI/CD**：无自动化测试/构建/部署流水线 | 每次发布手工操作，回归风险高 | 中（GitHub Actions：lint → test → build → docker push） |
| **G-9** | **前端无测试**：Vue 组件无单元测试，UI 回归全靠手工 | 重构恐惧，bug 漏到生产 | 中（引入 vitest + @vue/test-utils，先覆盖 furigana/util） |
| **G-10** | **无弱项检测与个性化推荐**：学习档案有 summary/weaknesses，但未驱动任何推荐或练习 | AI 能力未充分利用 | 中（从 chat Correction + grammar exercise 错误中提取弱项 → 推荐语法/闪卡） |

---

## 三、Phase 7 规划

### Phase 7.1：修复游戏化断连（G-1 + G-2）— 1-2 天

**目标：** 让每日任务和成就系统真正运转起来。

**任务：**
1. **聊天事件接入**：在 `chat/service.go recordSideEffects` 中，用户消息保存后调 `gamificationSvc.RecordAction(userID, "send_message")`；生词自动保存后调 `RecordAction(userID, "save_vocabulary")`
2. **语法事件接入**：在 `grammar/handler.go GenerateExercises` 成功后调 `RecordAction(userID, "learn_grammar")`
3. **字母事件接入**：在 `phonetics/handler.go` 或前端完成字母学习时调 `RecordAction(userID, "learn_alphabet")`
4. **成就计数器维护**：
   - `TotalCardsReviewed`：在 flashcard `SubmitReview` 时 increment 累计计数器（类似 `IncrementCumulative`）
   - `GrammarPointsLearned`：在 grammar exercise 完成时 increment（去重：同一语法点只计一次）
   - `AlphabetCompletedVI/JA`：在字母学习完成时 set flag（vi 29 字母全部学过 / ja 平假名+片假名全部学过）
5. **验证**：新注册用户走完"发消息→存词→复习闪卡→学语法"流程，确认每日任务进度条更新、成就弹出

**验收：** 发送 5 条消息后"send_messages"任务完成；复习 5 张卡后"review_cards"任务完成；累计 100 条消息后"百句突破"成就弹出

### Phase 7.2：语法 SRS 复习（G-3）— 3-4 天

**目标：** 语法点像闪卡一样有间隔重复复习，形成完整学习闭环。

**后端：**
1. 新增迁移：`grammar_reviews` 表（user_id, grammar_id, ease_factor, interval, repetitions, next_review, last_review），复合索引 `(user_id, next_review)`
2. `POST /api/grammar/:lang/review`：记录语法点复习质量（0-5），SM-2 调度（复用 flashcard 的 SQL UPSERT 模式）
3. `GET /api/grammar/:lang/due`：查询待复习语法点
4. 游戏化挂钩：复习语法点触发 `RecordAction(userID, "review_grammar")`

**前端：**
1. GrammarDetail 页增加"加入复习"按钮 + 下次复习时间显示
2. Learn 门户增加"语法待复习"横幅（与闪卡待复习并列）
3. 新增 GrammarReview.vue：语法点复习流（展示语法点 → 用户自测 → 标记掌握程度）

**验收：** 学完一个语法点后加入复习；下次登录时 Learn 门户显示语法待复习数；完成复习后下次时间正确推算

### Phase 7.3：统一学习路径与弱项推荐（G-5 + G-10）— 4-5 天

**目标：** 把孤立的模块串成一条清晰的学习路径，AI 驱动个性化推荐。

**后端：**
1. `GET /api/learn/path`：返回用户当前学习路径，包含：
   - 已完成模块（字母/语法/闪卡进度）
   - 推荐下一步（基于学习档案 weakpoints + 未完成模块）
   - 今日待办（闪卡待复习 + 语法待复习 + 每日任务进度）
2. 弱项检测：从 chat Correction（AI 纠正的用户错误）和 grammar exercise 错误答案中提取高频错误模式，写入学习档案 weaknesses
3. 推荐引擎：根据 weakpoints 推荐对应的语法点 + 闪卡卡组

**前端：**
1. Home.vue 增加"今日学习"卡片：展示待复习数 + 推荐下一步
2. Learn.vue 增加学习路径进度条（字母 → 语法 → 词汇 → 对话）
3. Stats.vue 增加"弱项分析"板块（从学习档案读取）

**验收：** 新用户看到"从越南语字母开始"；学完字母后推荐"基础语法"；聊天中频繁被纠正量词后推荐"量词"语法点

### Phase 7.4：前端测试框架 + furigana 测试（G-9）— 1-2 天

**目标：** 建立前端测试基础设施，覆盖核心工具函数。

**任务：**
1. 安装 vitest + @vue/test-utils + jsdom
2. 配置 `vitest.config.ts`（与 Vite 配置合并）
3. 编写测试：
   - `utils/furigana.ts`：连续注音、尾部纯文本、XSS 转义、空输入
   - `utils/audio.ts`：音频播放逻辑（mock HTMLAudioElement）
   - `i18n/ui.ts`：语言切换、localStorage 持久化、reactive 事件
4. 配置 `pnpm test` 脚本
5. CI 中加入 `pnpm test` 步骤

**验收：** `pnpm test` 通过；修改 furigana 逻辑后测试能捕获回归

---

## 四、Phase 8+ 路线图

### Phase 8：听力与口语（G-4）— 1-2 周

| 功能 | 描述 |
|------|------|
| 听力理解练习 | TTS 生成音频 → 用户听音选义/听写；选择题 + 填空两种题型 |
| 对话式口语练习 | 在现有发音评分基础上增加"跟读→AI 反馈→改进"循环 |
| 影子跟读（Shadowing） | 播放原声 → 用户跟读 → 逐句对比评分 |
| 听力词汇卡组 | 纯音频闪卡（正面播放音频，用户回想意思） |

### Phase 9：能力考模考（G-6）— 1-2 周

| 功能 | 描述 |
|------|------|
| JLPT N5-N4 模考 | 词汇、语法、读解、听解四部分；计时模式；自动评分 |
| VSTEP A2-B1 模考 | 越南语能力考模拟（听、说、读、写） |
| 弱点分析 | 按题型/知识点分解得分，推荐针对性练习 |
| 错题本 | 自动收集模考错题，生成专项闪卡 |

### Phase 10：社交与留存（部分 G-10）— 1 周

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

## 五、下一步行动

**立即执行（本周）：**
1. [ ] Phase 7.1：修复游戏化断连（G-1 + G-2）— 最高优先级，直接影响用户留存
2. [ ] Phase 7.4：前端测试框架（G-9）— 为后续开发提供安全保障

**下周：**
3. [ ] Phase 7.2：语法 SRS 复习（G-3）
4. [ ] Phase 7.3：统一学习路径（G-5 + G-10）

**本月内：**
5. [ ] Phase 8：听力与口语（G-4）
6. [ ] Phase 11：PWA + CI/CD（G-7 + G-8）

---

## 六、风险与缓解

| 风险 | 缓解 |
|------|------|
| 游戏化修复涉及多模块改动，可能引入回归 | 先写集成测试验证成就触发路径；分步提交 |
| 语法 SRS 与闪卡 SRS 逻辑重复 | 提取 SM-2 调度为共享包（`internal/srs/`），flashcard 和 grammar 共用 |
| 听力练习需要大量音频资源 | 先用 TTS 动态生成，不预存音频文件；后续再考虑真人录音 |
| PWA 离线缓存与实时数据同步冲突 | 采用"离线优先 + 后台同步"策略；冲突时以服务端为准 |
| 能力考题库版权风险 | 使用 AI 生成模拟题（已有 course generation 基础设施），不直接复制真题 |
