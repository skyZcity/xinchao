# XinChao 开发计划

> 更新于 2026-08-17。Phase 1-7.4 已完成，前端测试框架落地（53 个测试全绿）。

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
| 语法学习中心（vi/ja/en 110 点，AI 练习，缓存 1h） | ✅ | RelatedIDs 已全部审计有效；**无 SRS 复习**（见 G-3） |
| 字母/音韵（vi 字母+六声调，ja 五十音，en IPA） | ✅ | |
| 日语学习中心（学习路径 / JLPT / 动词变形 / 假名配对） | ✅ | 6 阶段路径，JLPT N5-N1，词汇卡组进度条 |
| Learn 门户（/learn 聚合四大模块，待复习横幅） | ✅ | 仅闪卡待复习横幅；**无语法待复习横幅**（见 G-3） |
| Furigana 注音工具（`漢{かん}字{じ}` → `<ruby>`） | ✅ | MessageCard/Flashcard/Vocabulary 复用 |
| 前端测试（vitest + jsdom，53 测试） | ✅ | furigana / audio / i18n 三个模块 |

### 技术栈

- **前端：** Vue 3 + Vite + TypeScript + Element Plus + Pinia + Vue Router + **vitest**
- **后端：** Go + Gin + GORM + Redis + JWT + Socket.IO
- **AI：** Python + FastAPI + LangChain + LangGraph
- **数据库：** PostgreSQL 16 + pgvector
- **部署：** Docker Compose + Nginx

### 测试状态

- Go：9 个测试包全绿（auth/chat/flashcard/grammar/phonetics/pronunciation/scene/user/jwt）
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
| **G-3** | **语法无 SRS 复习**：语法点学完即止，没有间隔重复机制；闪卡 SRS 只覆盖词汇 | 语法遗忘率高，学习闭环不完整 | 中（需新增 grammar_reviews 表 + SM-2 调度 + 复习 UI） | **P0** |
| **G-5** | **无统一学习路径**：各模块（字母/语法/闪卡/对话）彼此孤立，用户不知道下一步该学什么 | 新手迷茫，留存率低 | 中（跨模块进度聚合 + 推荐引擎；日语学习中心已有路径 UI 可复用） | **P0** |
| **G-10** | **无弱项检测与个性化推荐**：学习档案有 summary/weaknesses，但未驱动任何推荐或练习 | AI 能力未充分利用 | 中（从 chat Correction + grammar exercise 错误中提取弱项 → 推荐语法/闪卡） | **P0** |
| **G-4** | **无听力理解练习**：平台只有发音评分（说），没有听力理解（听） | 语言学习四大技能缺一 | 中（TTS 生成音频 + 选择题/听写 UI） | P1 |
| **G-6** | **无 JLPT/VSTEP 模考**：日语和越南语能力考是核心用户目标，但无模拟测试 | 错失高价值用户群 | 中（题库 + 计时 + 评分 + 弱点分析） | P1 |
| **G-7** | **无 PWA / 离线支持**：纯 Web SPA，无离线能力，闪卡/语法无法在无网时使用 | 移动端体验差，通勤场景流失 | 中（Vite PWA 插件 + IndexedDB 缓存） | P1 |
| **G-8** | **无 CI/CD**：无自动化测试/构建/部署流水线 | 每次发布手工操作，回归风险高 | 中（GitHub Actions：lint → test → build → docker push） | P1 |

---

## 三、Phase 7 剩余工作

### Phase 7.2：语法 SRS 复习（G-3）— 预计 3-4 天

**目标：** 语法点像闪卡一样有间隔重复复习，形成完整学习闭环。

**后端：**
1. 新增迁移：`grammar_reviews` 表（user_id, grammar_id, ease_factor, interval, repetitions, next_review, last_review），复合索引 `(user_id, next_review)`
2. 提取共享 SM-2 调度包 `internal/srs/`（flashcard 和 grammar 共用，避免逻辑重复）
3. `POST /api/grammar/:lang/review`：记录语法点复习质量（0-5），SM-2 调度
4. `GET /api/grammar/:lang/due`：查询待复习语法点
5. 游戏化挂钩：复习语法点触发 `RecordAction("review_grammar")`（需新增 task type）

**前端：**
1. GrammarDetail.vue 增加"加入复习"按钮 + 下次复习时间显示（若已加入）
2. Learn.vue 增加"语法待复习"横幅（与闪卡待复习并列）
3. 新增 GrammarReview.vue：语法点复习流（展示语法点 → 用户自测 → 标记掌握程度 0-5）
4. 路由：`/learn/grammar/review`

**验收：** 学完一个语法点后加入复习；下次登录时 Learn 门户显示语法待复习数；完成复习后下次时间正确推算

---

### Phase 7.3：统一学习路径与弱项推荐（G-5 + G-10）— 预计 4-5 天

**目标：** 把孤立的模块串成一条清晰的学习路径，AI 驱动个性化推荐。日语学习中心已有 6 阶段路径 UI，可作为模板扩展为跨语言统一路径。

**后端：**
1. `GET /api/learn/path`：返回用户当前学习路径，包含：
   - 已完成模块（字母/语法/闪卡进度，按语言区分）
   - 推荐下一步（基于学习档案 weakpoints + 未完成模块 + 当日待复习）
   - 今日待办（闪卡待复习数 + 语法待复习数 + 每日任务进度）
2. 弱项检测：从 chat Correction（AI 纠正的用户错误）和 grammar exercise 错误答案中提取高频错误模式，写入学习档案 weaknesses
3. 推荐引擎：根据 weakpoints 推荐对应的语法点 + 闪卡卡组（基于 topic 匹配）

**前端：**
1. Home.vue 增加"今日学习"卡片：展示待复习数 + 推荐下一步（调用 `/api/learn/path`）
2. Learn.vue 增加学习路径进度条（字母 → 语法 → 词汇 → 对话），复用 Japanese.vue 的 path-card 设计
3. Stats.vue 增加"弱项分析"板块（从学习档案 weaknesses 读取，展示高频错误模式 + 推荐练习）

**验收：** 新用户看到"从越南语字母开始"；学完字母后推荐"基础语法"；聊天中频繁被纠正量词后推荐"量词"语法点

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
1. [ ] **Phase 7.2**：语法 SRS 复习（G-3）— 最高用户价值的功能缺口
2. [ ] **Phase 7.3**：统一学习路径（G-5 + G-10）— 复用 Japanese.vue 的路径 UI

**下周：**
3. [ ] **Phase 11**：PWA + CI/CD（G-7 + G-8）— 在 Phase 8+ 之前搭建基础设施

**本月内：**
4. [ ] **Phase 8**：听力与口语（G-4）
5. [ ] **Phase 9**：能力考模考（G-6）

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
