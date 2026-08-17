# XinChao 开发计划

> 基于 2026-08-16 工作区状态整理（大量未提交改动）。

---

## 一、当前状态总览

### 已完成（Phase 1-5 + 性能优化波）

| 模块 | 状态 |
|------|------|
| 认证（邮箱验证码 / Google OAuth / JWT） | ✅ |
| AI 对话（6 场景 / Socket.IO 流式 / LangGraph 工作流） | ✅ |
| RAG 知识库（pgvector / 向量检索 / 注入对话） | ✅ |
| 生词本 / 学习统计 / 学习档案 | ✅ |
| 会员体系（Free/Pro / Stripe） | ✅ |
| 发音评分（Whisper 转写 + 文本相似度） | ✅ |
| 游戏化（每日任务 / 成就 / 积分等级） | ✅ |
| AI 课程生成 | ✅ |
| 用户自定义 LLM 配置 | ✅ |
| Docker Compose 五服务编排 + Nginx | ✅ |
| 复合索引 / 排序覆盖索引 / 去重唯一索引（迁移 0016-0021） | ✅ 已写迁移，docker-compose 已挂载 |

### 当前进行中（"初学者学习"扩展 — 未提交）

本次改动横跨全栈 83 个文件（+2955 / -2400 行），围绕**多语言初学者学习体系**展开：

| 方向 | 后端 | 前端 | 进度 |
|------|------|------|------|
| 闪卡 SRS 系统 | handler/service/repository 完整；SM-2 调度、批量 SRS、gamification 事件挂钩 | Flashcards / FlashcardReview / FlashcardStudy / VocabularyQuiz | 后端完成，前端待联调 |
| 语法学习中心 | vi/ja/en 三语目录（ja_data.go 591 行）；AI 练习生成（带短缓存）；verb conjugation | Grammar / GrammarDetail / VerbConjugation | 后端完成，前端待联调 |
| 字母/音韵学习 | 越南语字母表+六声调、日语五十音（平/片假名）、英语 IPA 音标；init 缓存 | Alphabet / KanaMatch | 后端完成，前端待联调 |
| 日语学习中心 | 复用 phonetics/grammar/flashcard 接口 | Japanese.vue（学习路径 / JLPT 级别 / 词汇卡组 / 动词变形 / 假名配对） | 前端已建 |
| Learn 学习门户 | — | Learn.vue（聚合字母/语法/闪卡/日语四大模块，显示待复习数） | 前端已建 |
| Furigana 注音工具 | — | furigana.ts（`漢{かん}字{じ}` → `<ruby>`），MessageCard/Flashcard/Vocabulary 复用 | 完成 |

---

## 二、待完成任务

### P0 — 上线前必须完成

1. **提交当前改动**
   - 83 个修改文件 + 7 个新文件尚未 commit。
   - 建议分多个原子提交：`perf(indexes)` / `feat(flashcard-srs)` / `feat(grammar)` / `feat(phonetics)` / `feat(learn-portal)` / `feat(japanese-center)`。
   - 迁移文件 0016-0021 已在 docker-compose 挂载，确认生产 DB 执行顺序。

2. **闪卡预置数据 seeding**
   - 启动时 `SeedPrebuiltDecks()` 会运行，但需要实际卡组内容（越南语 N5/N4 词表、日语 JLPT 词表）。
   - 确认 `flashcard_decks` / `flashcard_cards` 的种子数据来源（是从 vocabulary 导入还是独立维护）。
   - 验收：新用户首次进入「智能卡片复习」能看到可复习卡组。

3. **前端-后端联调**
   - 闪卡：`GetDueCards` → 复习 → `SubmitReview`（quality 0-5）→ SRS 调度 → 下次到期时间正确。
   - 语法：`ListGrammar` → `GrammarDetail` → `GenerateExercises`（AI 流）→ 练习交互 → 判分。
   - 字母/假名：`GetAlphabet` / `GetKana` 数据渲染 + KanaMatch 配对游戏逻辑。
   - 验收：Learn 门户各入口可完整走通。

### P1 — 上线前应当完成

4. **单元测试覆盖**
   - 目前仅 `catalog_test.go` 存在。优先补：
     - `flashcard/service.go`：SM-2 调度公式（边界：quality 0/5、首次复习、lapse）。
     - `flashcard/repository.go`：`GetDueCards` 查询、`EnsureReviewsForDeck` 幂等性。
     - `grammar_exercise.py`：JSON 提取（含多 brace 嵌套）、缓存 TTL、去重 key 稳定性。
     - `furigana.ts`：连续注音、尾部纯文本、转义。

5. **语法目录数据审查**
   - `vi_data.go`（~30 条）、`en_data.go`（~30 条）覆盖度是否满足 beginner 场景。
   - `ja_data.go`（591 行）数据量大，需抽样检查 `RelatedIDs` 引用是否都有效（避免前端死链）。
   - 补充语法点的 `SortOrder` 排序合理性。

6. **CLAUDE.md 更新**
   - 新增 API 路由表：`/api/grammar/*`、`/api/phonetics/*`、`/api/flashcard/*`。
   - 新增数据库表说明：`flashcard_decks`、`flashcard_cards`、`flashcard_reviews`（迁移 009 已建，需在迁移表中补充 0016-0021）。
   - 更新 Project Structure：`internal/flashcard`、`internal/grammar`、`internal/phonetics`。

### P2 — 上线后可迭代

7. **闪卡从词汇一键生成**
   - `POST /flashcard/decks/:id/add-from-vocabulary` 已存在，需验证：去重逻辑、批量写入性能、用户自定义卡组 vs 预置卡板的合并策略。

8. **语法 AI 练习质量**
   - 当前 `_EXERCISE_CACHE_TTL = 3600`，缓存 key 含 examples 签名。评估：同一语法点不同用户是否应共享缓存（节省成本）还是隔离（个性化）。
   - 增加降级：LLM 超时/格式异常时返回模板练习而非 500。

9. **日语动词变形表**
   - `VerbConjugation.vue` 当前数据源（静态 catalog 还是 AI 生成）需确认覆盖度（五段/一段/不规则）。

10. **学习进度持久化与可视化**
    - Learn 门户显示 `dueCount`，但各模块（字母/语法/闪卡）的学习进度尚未汇总到 `/stats` 页。考虑在 Stats 页增加「初学者学习」板块。

11. **多语言切换体验**
    - 当前语言通过路由参数 `:lang` 和 query `?lang=` 传递。考虑在 Learn 门户顶部增加语言切换器（vi/ja/en），避免用户在各子页重复选择。

---

## 三、建议提交顺序

```
1. perf: composite/sort-covering/dedup indexes (0016-0021)
2. feat(server): flashcard SRS — repository + service + handler + gamification hook
3. feat(server): grammar catalog + AI exercise generation + phonetics catalog
4. feat(web): Learn portal + Alphabet + KanaMatch + furigana util
5. feat(web): Flashcards — deck list / review / study / quiz flow
6. feat(web): Grammar — list / detail / AI exercises / verb conjugation
7. feat(web): Japanese learning center + seed data
8. docs: update CLAUDE.md + migration table
```

---

## 四、风险点

| 风险 | 说明 | 缓解 |
|------|------|------|
| 闪卡种子数据缺失 | 新用户进入闪卡页为空 | 提前准备 vi/ja 预置词表 CSV，启动时导入 |
| AI 练习生成延迟 | `GenerateExercises` 同步 LLM 调用，60s 超时 | 已有缓存；考虑流式返回或预生成 |
| 迁移 0020 唯一索引建失败 | 若 vocabulary 存在重复行，`CREATE UNIQUE INDEX` 会报错 | 上线前先跑一次 `SELECT user_id, vietnamese, chinese_text, COUNT(*) FROM vocabulary WHERE chinese_text!='' GROUP BY ... HAVING COUNT>1` 清理 |
| 日语 591 行 catalog 编译体积 | 静态数据打入二进制，启动内存占用 | 可接受；init 索引已 O(1) 查找 |
| 前端新视图未做响应式适配 | 大量新 Vue 组件 | 在移动端真机验收 |
