<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getDueGrammarPoints, submitGrammarReview } from '@/api/learn'
import type { GrammarReviewInfo } from '@/api/learn'
import { playAudio } from '@/utils/audio'

const route = useRoute()
const router = useRouter()
const lang = ref((route.query.lang as string) || 'vi')

const points = ref<GrammarReviewInfo[]>([])
const currentIdx = ref(0)
const loading = ref(true)
const finished = ref(false)
const sessionReviewed = ref(0)
const showExplanation = ref(false)
const submitting = ref(false)

const currentPoint = computed(() => points.value[currentIdx.value] || null)
const progress = computed(() =>
  points.value.length ? `${currentIdx.value + 1} / ${points.value.length}` : ''
)

const qualityLabels: Record<number, string> = {
  0: '完全忘记',
  1: '几乎忘记',
  2: '困难回忆',
  3: '勉强想起',
  4: '基本正确',
  5: '完美回忆',
}
const qualityColors: Record<number, string> = {
  0: '#EF4444', 1: '#F97316', 2: '#F59E0B',
  3: '#3B82F6', 4: '#10B981', 5: '#059669',
}

async function loadDue() {
  loading.value = true
  try {
    points.value = await getDueGrammarPoints(lang.value, 50)
  } catch {
    points.value = []
  }
  loading.value = false
}

function play(text: string) {
  playAudio(text, lang.value as 'vi' | 'ja' | 'en' | 'zh')
}

async function rateQuality(q: number) {
  if (!currentPoint.value || submitting.value) return
  submitting.value = true
  sessionReviewed.value++
  try {
    await submitGrammarReview(lang.value, currentPoint.value.grammar_id, q)
  } catch {
    // Continue to next even on error — don't block the review flow.
  }
  submitting.value = false

  if (currentIdx.value < points.value.length - 1) {
    currentIdx.value++
    showExplanation.value = false
  } else {
    finished.value = true
  }
}

function restart() {
  currentIdx.value = 0
  finished.value = false
  sessionReviewed.value = 0
  showExplanation.value = false
  loadDue()
}

function goBack() {
  router.push({ path: '/learn', query: { lang: lang.value } })
}

onMounted(loadDue)
</script>

<template>
  <div class="review-page">
    <!-- Header -->
    <div class="review-header">
      <button class="back-btn" @click="goBack">← 返回学习中心</button>
      <h1 class="page-title">语法复习</h1>
      <p class="page-subtitle">自测对语法点的掌握程度，AI 帮你安排下次复习时间</p>
    </div>

    <!-- Loading -->
    <div v-if="loading" class="loading">加载中...</div>

    <!-- No due points -->
    <div v-else-if="!loading && points.length === 0" class="empty-state">
      <div class="empty-icon">🎉</div>
      <h2>没有待复习的语法点</h2>
      <p>你已经完成了所有语法点的复习，或者还没有加入任何语法点到复习队列。</p>
      <button class="action-btn" @click="goBack">去学习新语法 →</button>
    </div>

    <!-- Review flow -->
    <template v-else-if="!finished && currentPoint">
      <div class="progress-bar">
        <div class="progress-fill" :style="{ width: `${((currentIdx + 1) / points.length) * 100}%` }" />
        <span class="progress-text">{{ progress }}</span>
      </div>

      <div class="point-card">
        <!-- Meta -->
        <div class="point-meta">
          <span class="level-badge" :style="{ background: '#6D5CE718', color: '#6D5CE7' }">
            {{ currentPoint.level === 'beginner' ? '入门' : currentPoint.level === 'intermediate' ? '进阶' : '高级' }}
          </span>
          <span v-if="currentPoint.jlpt_level" class="jlpt-badge">{{ currentPoint.jlpt_level }}</span>
          <span class="topic-badge">{{ currentPoint.topic }}</span>
        </div>

        <!-- Title -->
        <h2 class="point-title">{{ currentPoint.title }}</h2>

        <!-- Pattern -->
        <div class="pattern-box">
          <code class="pattern-text">{{ currentPoint.pattern || '—' }}</code>
        </div>

        <!-- Toggle explanation -->
        <button class="toggle-btn" @click="showExplanation = !showExplanation">
          {{ showExplanation ? '隐藏解释 ▲' : '显示解释 ▼' }}
        </button>

        <!-- Explanation -->
        <div v-if="showExplanation" class="explanation-box">
          <p class="explanation-text">{{ currentPoint.explanation }}</p>
        </div>

        <!-- Examples -->
        <div v-if="currentPoint.topic" class="examples-section">
          <p class="examples-label">📝 例句</p>
          <div class="example-item" @click="play('例句音频')">
            <span class="example-hint">在语法详情页查看完整例句</span>
          </div>
        </div>

        <!-- SRS info -->
        <div v-if="currentPoint.repetitions > 0" class="srs-info">
          <span>已复习 {{ currentPoint.repetitions }} 次</span>
          <span>间隔 {{ currentPoint.interval }} 天</span>
          <span>EF {{ currentPoint.ease_factor.toFixed(2) }}</span>
        </div>
      </div>

      <!-- Quality buttons -->
      <div class="quality-section">
        <p class="quality-label">你回忆得怎么样？</p>
        <div class="quality-grid">
          <button
            v-for="q in [0, 1, 2, 3, 4, 5]"
            :key="q"
            class="quality-btn"
            :style="{ '--q-color': qualityColors[q] }"
            :disabled="submitting"
            @click="rateQuality(q)"
          >
            <span class="q-num">{{ q }}</span>
            <span class="q-label">{{ qualityLabels[q] }}</span>
          </button>
        </div>
        <p v-if="submitting" class="submitting-hint">提交中...</p>
      </div>
    </template>

    <!-- Finished -->
    <div v-else-if="finished" class="finished-state">
      <div class="finished-icon">🎊</div>
      <h2>复习完成！</h2>
      <p>本次复习了 <strong>{{ sessionReviewed }}</strong> 个语法点</p>
      <div class="finished-actions">
        <button class="action-btn primary" @click="restart">再来一轮</button>
        <button class="action-btn" @click="goBack">返回学习中心</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.review-page {
  max-width: 640px;
  margin: 0 auto;
  padding: 32px 20px 60px;
}

.review-header {
  margin-bottom: 28px;
}

.back-btn {
  background: none;
  border: none;
  color: var(--color-primary);
  font-size: 14px;
  cursor: pointer;
  padding: 0;
  margin-bottom: 8px;
}

.page-title {
  font-size: 24px;
  font-weight: 800;
  color: var(--color-text);
  margin: 4px 0 6px;
}

.page-subtitle {
  font-size: 14px;
  color: var(--color-text-secondary);
  margin: 0;
}

/* Progress bar */
.progress-bar {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 20px;
}

.progress-fill {
  flex: 1;
  height: 6px;
  background: #6D5CE7;
  border-radius: 3px;
  transition: width 0.3s ease;
}

.progress-text {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-secondary);
  min-width: 50px;
  text-align: right;
}

/* Point card */
.point-card {
  background: #fff;
  border-radius: 16px;
  border: 1px solid var(--color-border);
  padding: 24px;
  margin-bottom: 24px;
  box-shadow: var(--shadow-sm);
}

.point-meta {
  display: flex;
  gap: 8px;
  margin-bottom: 12px;
  flex-wrap: wrap;
}

.level-badge, .jlpt-badge, .topic-badge {
  font-size: 12px;
  font-weight: 600;
  padding: 3px 10px;
  border-radius: 6px;
}

.jlpt-badge {
  background: #F3F4F6;
  color: #374151;
}

.topic-badge {
  background: #F3F4F6;
  color: var(--color-text-secondary);
}

.point-title {
  font-size: 20px;
  font-weight: 700;
  color: var(--color-text);
  margin: 0 0 16px;
  line-height: 1.4;
}

.pattern-box {
  padding: 14px 18px;
  background: rgba(109, 92, 231, 0.06);
  border-radius: 8px;
  border-left: 4px solid #6D5CE7;
  margin-bottom: 16px;
}

.pattern-text {
  font-size: 15px;
  color: #6D5CE7;
  font-family: monospace;
}

.toggle-btn {
  background: none;
  border: 1px solid var(--color-border);
  border-radius: 8px;
  padding: 8px 16px;
  font-size: 13px;
  color: var(--color-text-secondary);
  cursor: pointer;
  transition: all 0.15s;
  margin-bottom: 12px;
}
.toggle-btn:hover {
  border-color: var(--color-primary);
  color: var(--color-primary);
}

.explanation-box {
  padding: 16px;
  background: #F9FAFB;
  border-radius: 10px;
  margin-bottom: 16px;
  animation: fadeIn 0.2s ease;
}

.explanation-text {
  font-size: 14px;
  color: #374151;
  line-height: 1.8;
  margin: 0;
  white-space: pre-wrap;
}

.examples-section {
  margin-bottom: 16px;
}

.examples-label {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-secondary);
  margin-bottom: 8px;
}

.example-item {
  padding: 10px 14px;
  background: #F3F4F6;
  border-radius: 8px;
  font-size: 13px;
  color: var(--color-text-secondary);
  cursor: pointer;
}

.srs-info {
  display: flex;
  gap: 16px;
  padding-top: 12px;
  border-top: 1px solid var(--color-border);
  font-size: 12px;
  color: var(--color-text-secondary);
}

/* Quality buttons */
.quality-section {
  text-align: center;
}

.quality-label {
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text);
  margin-bottom: 16px;
}

.quality-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 10px;
  margin-bottom: 12px;
}

.quality-btn {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  padding: 14px 8px;
  border: 2px solid var(--q-color);
  border-radius: 12px;
  background: #fff;
  cursor: pointer;
  transition: all 0.15s;
}
.quality-btn:hover {
  background: var(--q-color);
  color: #fff;
}
.quality-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.q-num {
  font-size: 20px;
  font-weight: 800;
  color: var(--q-color);
}
.quality-btn:hover .q-num { color: #fff; }
.quality-btn:disabled .q-num { color: var(--q-color); }

.q-label {
  font-size: 11px;
  font-weight: 600;
  color: var(--q-color);
  text-align: center;
  line-height: 1.3;
}
.quality-btn:hover .q-label { color: #fff; }
.quality-btn:disabled .q-label { color: var(--q-color); }

.submitting-hint {
  font-size: 13px;
  color: var(--color-text-secondary);
}

/* Empty / Finished states */
.empty-state, .finished-state {
  text-align: center;
  padding: 60px 20px;
}

.empty-icon, .finished-icon {
  font-size: 48px;
  margin-bottom: 16px;
}

.empty-state h2, .finished-state h2 {
  font-size: 20px;
  font-weight: 700;
  color: var(--color-text);
  margin: 0 0 8px;
}

.empty-state p, .finished-state p {
  font-size: 14px;
  color: var(--color-text-secondary);
  margin: 0 0 24px;
}

.finished-state strong {
  color: #6D5CE7;
}

.finished-actions {
  display: flex;
  gap: 12px;
  justify-content: center;
  flex-wrap: wrap;
}

.action-btn {
  padding: 12px 28px;
  border: none;
  border-radius: 10px;
  font-size: 15px;
  font-weight: 700;
  cursor: pointer;
  transition: opacity 0.2s;
  background: #6D5CE7;
  color: #fff;
}
.action-btn.primary { background: #10B981; }
.action-btn:hover { opacity: 0.85; }

.loading {
  text-align: center;
  padding: 60px;
  color: var(--color-text-secondary);
}

@keyframes fadeIn {
  from { opacity: 0; transform: translateY(4px); }
  to { opacity: 1; transform: translateY(0); }
}

@media (max-width: 480px) {
  .review-page { padding: 20px 16px 48px; }
  .quality-grid { grid-template-columns: repeat(2, 1fr); }
  .point-card { padding: 18px; }
}
</style>
