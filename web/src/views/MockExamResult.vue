<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getExamHistory } from '@/api/mockexam'
import type { ExamResult } from '@/api/mockexam'
import AppHeader from '@/components/AppHeader.vue'

const route = useRoute()
const router = useRouter()

const loading = ref(true)
const result = ref<ExamResult | null>(null)
const submitError = ref('')

// Try to load from history if no session id in query.
const sessionId = Number(route.query.id || 0)

onMounted(async () => {
  if (!sessionId) {
    // No session — load most recent from history.
    try {
      const hist = await getExamHistory()
      if (hist.sessions && hist.sessions.length > 0) {
        router.replace({ path: '/learn/mock-exam/result', query: { id: hist.sessions[0].id } })
        return
      }
    } catch { /* ignore */ }
    loading.value = false
    return
  }

  // Re-submit with empty answers to fetch result (idempotent — session already completed).
  // Actually the backend rejects re-submission. Instead, we should store the result.
  // For MVP simplicity, re-fetch via a dedicated endpoint would be ideal, but we
  // don't have one. Workaround: load from history and display.
  try {
    const hist = await getExamHistory()
    const found = hist.sessions.find((s: any) => s.id === sessionId)
    if (found) {
      result.value = {
        session_id: found.id,
        exam_type: found.exam_type,
        level: found.level,
        total_questions: found.total_questions || 0,
        correct_count: found.correct_count || 0,
        score_percent: found.total_questions ? Math.round(found.correct_count / found.total_questions * 100) : 0,
        section_scores: typeof found.section_scores === 'string' ? JSON.parse(found.section_scores || '{}') : (found.section_scores || {}),
        weak_points: [],
        wrong_questions: [],
      }
    }
  } catch {
    submitError.value = '加载成绩失败'
  }
  loading.value = false
})

function sectionEntries() {
  if (!result.value) return []
  const scores = result.value.section_scores as Record<string, string>
  return Object.entries(scores).map(([key, val]) => {
    const [c, t] = val.split('/').map(Number)
    const pct = t ? Math.round(c / t * 100) : 0
    return { key, label: labelOf(key), correct: c, total: t, pct }
  })
}

function labelOf(key: string) {
  const map: Record<string, string> = {
    vocab: '词汇', grammar: '语法', reading: '读解', listening: '听解',
  }
  return map[key] || key
}

function scoreColor(pct: number) {
  if (pct >= 80) return '#10B981'
  if (pct >= 60) return '#3B82F6'
  if (pct >= 40) return '#F59E0B'
  return '#EF4444'
}
</script>

<template>
  <div class="result-page">
    <AppHeader />

    <div class="result-container">
      <div v-if="loading" class="centered">加载中…</div>

      <div v-else-if="submitError" class="centered">
        <p>{{ submitError }}</p>
        <button class="back-btn" @click="router.push('/learn/mock-exam')">返回</button>
      </div>

      <div v-else-if="!result" class="centered">
        <p>没有找到考试成绩。请先参加一场模考。</p>
        <button class="back-btn" @click="router.push('/learn/mock-exam')">去模考</button>
      </div>

      <template v-else>
        <!-- Score hero -->
        <div class="score-hero">
          <div class="score-icon">📊</div>
          <h1 class="score-title">{{ result.exam_type.toUpperCase() }} {{ result.level }} 成绩</h1>
          <div class="score-big">
            <span class="score-number">{{ result.score_percent }}</span>
            <span class="score-unit">分</span>
          </div>
          <p class="score-detail">
            {{ result.correct_count }} / {{ result.total_questions }} 正确
          </p>
        </div>

        <!-- Section breakdown -->
        <div class="section-card">
          <h2 class="section-card-title">各部分得分</h2>
          <div class="section-rows">
            <div
              v-for="s in sectionEntries()"
              :key="s.key"
              class="section-row"
            >
              <div class="section-row-left">
                <span class="section-label">{{ s.label }}</span>
                <span class="section-score">{{ s.correct }} / {{ s.total }}</span>
              </div>
              <div class="section-row-right">
                <div class="bar-track">
                  <div class="bar-fill" :style="{ width: s.pct + '%', background: scoreColor(s.pct) }"></div>
                </div>
                <span class="bar-pct" :style="{ color: scoreColor(s.pct) }">{{ s.pct }}%</span>
              </div>
            </div>
          </div>
        </div>

        <!-- Weak points -->
        <div v-if="result.weak_points.length > 0" class="section-card">
          <h2 class="section-card-title">⚠️ 弱点分析</h2>
          <div class="weak-list">
            <div v-for="wp in result.weak_points" :key="wp.section" class="weak-item">
              <span class="weak-label">{{ wp.label }}</span>
              <span class="weak-score">{{ wp.score }}（{{ wp.percent }}%）</span>
              <span class="weak-advice">建议针对性练习</span>
            </div>
          </div>
        </div>

        <!-- Wrong answers / 错题本 -->
        <div v-if="result.wrong_questions.length > 0" class="section-card">
          <h2 class="section-card-title">
            错题本（{{ result.wrong_questions.length }}）
            <span class="wrong-hint">已自动保存</span>
          </h2>
          <div class="wrong-list">
            <div v-for="(wq, i) in result.wrong_questions" :key="i" class="wrong-item">
              <div class="wrong-header">
                <span class="wrong-type">{{ wq.type }}</span>
                <span v-if="wq.jlpt_level" class="wrong-level">{{ wq.jlpt_level }}</span>
              </div>
              <p class="wrong-question">{{ wq.question }}</p>
              <div class="wrong-answers">
                <span class="wa-user">你的答案：{{ wq.user_answer }}</span>
                <span class="wa-correct">正确答案：{{ wq.correct_answer }}</span>
              </div>
              <p v-if="wq.explanation" class="wrong-explanation">{{ wq.explanation }}</p>
            </div>
          </div>
        </div>

        <div v-else class="section-card">
          <h2 class="section-card-title">🎉 全部正确！</h2>
        </div>

        <!-- Actions -->
        <div class="actions-row">
          <button class="action-btn primary" @click="router.push('/learn/mock-exam')">再来一套</button>
          <button class="action-btn secondary" @click="router.push('/learn')">返回学习中心</button>
        </div>
      </template>
    </div>
  </div>
</template>

<style scoped>
.result-page {
  min-height: 100vh;
  background: var(--color-bg);
}
.result-container {
  max-width: 680px;
  margin: 0 auto;
  padding: 24px 16px 56px;
}
.centered {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 50vh;
  color: var(--color-text-secondary);
  gap: 12px;
  text-align: center;
}

/* ── Score hero ───────────────────────────────────────── */
.score-hero {
  background: white;
  border-radius: 16px;
  padding: 32px 24px;
  text-align: center;
  margin-bottom: 16px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.06);
}
.score-icon { font-size: 40px; margin-bottom: 4px; }
.score-title {
  font-size: 18px;
  font-weight: 800;
  color: #0F172A;
  margin: 0 0 16px;
}
.score-big { margin-bottom: 4px; }
.score-number {
  font-size: 64px;
  font-weight: 900;
  color: #6D5CE7;
  line-height: 1;
}
.score-unit {
  font-size: 22px;
  font-weight: 700;
  color: #9CA3AF;
  margin-left: 4px;
}
.score-detail { font-size: 14px; color: #6B7280; margin: 0; }

/* ── Section card ─────────────────────────────────────── */
.section-card {
  background: white;
  border-radius: 14px;
  padding: 22px 20px;
  margin-bottom: 12px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.06);
}
.section-card-title {
  font-size: 15px;
  font-weight: 800;
  color: #0F172A;
  margin: 0 0 16px;
}
.wrong-hint {
  font-size: 12px;
  font-weight: 600;
  color: #10B981;
  margin-left: 8px;
}

/* Section rows */
.section-rows { display: flex; flex-direction: column; gap: 12px; }
.section-row { }
.section-row-left {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 5px;
}
.section-label { font-size: 14px; font-weight: 700; color: #374151; }
.section-score { font-size: 13px; color: #9CA3AF; font-weight: 600; }
.section-row-right { display: flex; align-items: center; gap: 10px; }
.bar-track {
  flex: 1;
  height: 8px;
  background: #E5E7EB;
  border-radius: 9999px;
  overflow: hidden;
}
.bar-fill {
  height: 100%;
  border-radius: 9999px;
  transition: width 0.5s ease;
}
.bar-pct { font-size: 12px; font-weight: 700; min-width: 36px; text-align: right; }

/* Weak points */
.weak-list { display: flex; flex-direction: column; gap: 8px; }
.weak-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 14px;
  background: #FEF3C7;
  border-radius: 8px;
  border-left: 3px solid #F59E0B;
}
.weak-label { font-size: 13px; font-weight: 700; color: #92400E; flex: 1; }
.weak-score { font-size: 12px; color: #92400E; font-weight: 600; }
.weak-advice { font-size: 11px; color: #B45309; font-weight: 600; }

/* Wrong answers */
.wrong-list { display: flex; flex-direction: column; gap: 12px; }
.wrong-item {
  padding: 14px 16px;
  background: #FEF2F2;
  border-radius: 10px;
  border-left: 3px solid #EF4444;
}
.wrong-header { display: flex; gap: 8px; margin-bottom: 6px; }
.wrong-type {
  font-size: 11px;
  font-weight: 800;
  color: #EF4444;
  background: rgba(239,68,68,0.08);
  padding: 2px 8px;
  border-radius: 9999px;
  text-transform: uppercase;
}
.wrong-level {
  font-size: 11px;
  font-weight: 700;
  color: #6B7280;
  background: #F3F4F6;
  padding: 2px 8px;
  border-radius: 9999px;
}
.wrong-question {
  font-size: 13px;
  font-weight: 600;
  color: #374151;
  margin: 0 0 8px;
  line-height: 1.6;
  white-space: pre-line;
}
.wrong-answers { display: flex; flex-direction: column; gap: 3px; margin-bottom: 6px; }
.wa-user { font-size: 12px; color: #EF4444; font-weight: 600; }
.wa-correct { font-size: 12px; color: #10B981; font-weight: 600; }
.wrong-explanation {
  font-size: 12px;
  color: #6B7280;
  margin: 0;
  line-height: 1.5;
}

/* Actions */
.actions-row {
  display: flex;
  gap: 10px;
  justify-content: center;
  margin-top: 20px;
}
.action-btn {
  padding: 12px 32px;
  border: none;
  border-radius: 10px;
  font-size: 14px;
  font-weight: 700;
  cursor: pointer;
  transition: opacity 0.2s;
}
.action-btn.primary { background: #6D5CE7; color: white; }
.action-btn.secondary { background: #F3F4F6; color: #374151; }

.back-btn {
  padding: 10px 28px;
  background: #6D5CE7;
  color: white;
  border: none;
  border-radius: 8px;
  font-size: 14px;
  font-weight: 700;
  cursor: pointer;
}

@media (max-width: 768px) {
  .result-container { padding: 16px 12px 40px; }
  .score-number { font-size: 52px; }
  .actions-row { flex-direction: column; }
}
</style>
