<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getGrammarPoint, generateExercises, submitGrammarReview } from '@/api/learn'
import type { GrammarPoint, Exercise } from '@/api/learn'
import { playAudio } from '@/utils/audio'

const route = useRoute()
const router = useRouter()
const lang = ref((route.query.lang as string) || 'vi')
const id = ref(route.params.id as string)
const point = ref<GrammarPoint | null>(null)
const loading = ref(true)

// Exercise state
const exercises = ref<Exercise[]>([])
const exerciseLoading = ref(false)
const showExercises = ref(false)
const currentIdx = ref(0)
const selectedOption = ref('')
const showAnswer = ref(false)
const score = ref(0)

// SRS review state
const inReview = ref(false)
const nextReviewDate = ref('')
const reviewLoading = ref(false)
const reviewMsg = ref('')

const topicLabels: Record<string, string> = {
  classifiers: '量词', tense: '时态', negation: '否定', 'question-words': '疑问词',
  'word-order': '语序', possession: '所属', plural: '复数', comparison: '比较',
  'modal-verbs': '情态动词', conjunctions: '连词', prepositions: '介词',
  particles: '助词', adjectives: '形容词', counters: '计数', conditionals: '条件句',
  articles: '冠词', pronouns: '代词',
}

function levelColor(level: string) {
  if (level === 'beginner') return '#10B981'
  if (level === 'intermediate') return '#F59E0B'
  return '#EF4444'
}

function jlptColor(jlpt: string) {
  const map: Record<string, string> = { N5: '#10B981', N4: '#3B82F6', N3: '#F59E0B', N2: '#EF4444', N1: '#7C3AED' }
  return map[jlpt] || '#9CA3AF'
}

function play(text: string) {
  playAudio(text, lang.value as 'vi' | 'ja' | 'en')
}

async function loadDetail() {
  loading.value = true
  try {
    point.value = await getGrammarPoint(lang.value, id.value)
  } catch { point.value = null }
  loading.value = false
}

async function startExercises() {
  if (!point.value) return
  exerciseLoading.value = true
  try {
    const res = await generateExercises(lang.value, point.value.id)
    exercises.value = res.exercises
    showExercises.value = true
    currentIdx.value = 0
    selectedOption.value = ''
    showAnswer.value = false
    score.value = 0
  } catch {
    alert('生成练习失败，请稍后重试')
  }
  exerciseLoading.value = false
}

function selectOption(opt: string) {
  if (showAnswer.value) return
  selectedOption.value = opt
}

function checkAnswer() {
  if (!selectedOption.value) return
  showAnswer.value = true
  if (selectedOption.value === exercises.value[currentIdx.value].answer) {
    score.value++
  }
}

function nextExercise() {
  if (currentIdx.value < exercises.value.length - 1) {
    currentIdx.value++
    selectedOption.value = ''
    showAnswer.value = false
  }
}

function closeExercises() {
  showExercises.value = false
}

// ─── SRS Review ──────────────────────────────────────────────────────────────

/**
 * Add this grammar point to the SRS review queue.
 * Submits an initial "perfect recall" (quality=5) review so the point
 * lands with interval=1 day, repetitions=1 — i.e. due tomorrow.
 */
async function addToReview() {
  if (!point.value || reviewLoading.value) return
  reviewLoading.value = true
  reviewMsg.value = ''
  try {
    await submitGrammarReview(lang.value, point.value.id, 5)
    inReview.value = true
    nextReviewDate.value = tomorrowStr()
    reviewMsg.value = '✅ 已加入复习，下次复习：明天'
  } catch {
    reviewMsg.value = '加入复习失败，请稍后重试'
  }
  reviewLoading.value = false
  setTimeout(() => { reviewMsg.value = '' }, 3000)
}

function tomorrowStr() {
  const d = new Date()
  d.setDate(d.getDate() + 1)
  return d.toISOString().slice(0, 10)
}

function goToGrammarReview() {
  router.push({ path: '/learn/grammar/review', query: { lang: lang.value } })
}

onMounted(loadDetail)
</script>

<template>
  <div class="detail-page">
    <div class="page-header">
      <button class="back-btn" @click="router.back()">← 返回</button>
      <h1 class="page-title">{{ point?.title || '语法详情' }}</h1>
    </div>

    <div v-if="loading" class="loading">加载中...</div>

    <template v-else-if="point">
      <!-- Meta tags -->
      <div class="meta-tags">
        <span
          class="level-tag"
          :style="{ background: levelColor(point.level) + '18', color: levelColor(point.level) }"
        >
          {{ point.level === 'beginner' ? '入门' : point.level === 'intermediate' ? '进阶' : '高级' }}
        </span>
        <span v-if="point.jlpt_level" class="jlpt-tag" :style="{ background: jlptColor(point.jlpt_level) + '18', color: jlptColor(point.jlpt_level) }">
          {{ point.jlpt_level }}
        </span>
        <span class="topic-tag">{{ topicLabels[point.topic] || point.topic }}</span>
      </div>

      <!-- Explanation -->
      <div class="section">
        <h2 class="section-title">解释</h2>
        <div class="explanation">{{ point.explanation }}</div>
      </div>

      <!-- Pattern -->
      <div class="section">
        <h2 class="section-title">结构</h2>
        <div class="pattern-box">
          <code class="pattern-text">{{ point.pattern }}</code>
        </div>
      </div>

      <!-- Examples -->
      <div class="section">
        <h2 class="section-title">例句</h2>
        <div v-for="(ex, i) in point.examples" :key="i" class="example-card" @click="play(ex.target)">
          <div class="ex-row">
            <span class="ex-target">{{ ex.target }}</span>
            <span class="ex-play">🔊</span>
          </div>
          <div v-if="ex.pinyin" class="ex-pinyin">{{ ex.pinyin }}</div>
          <div class="ex-chinese">{{ ex.chinese }}</div>
        </div>
      </div>

      <!-- Notes -->
      <div v-if="point.notes" class="section">
        <h2 class="section-title">注意</h2>
        <div class="notes">{{ point.notes }}</div>
      </div>

      <!-- Exercise button -->
      <div class="exercise-section">
        <button
          class="exercise-btn"
          :disabled="exerciseLoading"
          @click="startExercises"
        >
          {{ exerciseLoading ? '生成中...' : '开始练习' }}
        </button>
      </div>

      <!-- SRS Review section -->
      <div class="srs-section">
        <div v-if="!inReview" class="srs-row">
          <span class="srs-hint">学完后加入间隔重复，防止遗忘</span>
          <button
            class="srs-btn"
            :disabled="reviewLoading"
            @click="addToReview"
          >
            {{ reviewLoading ? '加入中...' : '加入复习' }}
          </button>
        </div>
        <div v-else class="srs-row srs-active">
          <span class="srs-hint">✅ 已在复习队列 · 下次 <strong>{{ nextReviewDate }}</strong></span>
          <button class="srs-btn srs-review-btn" @click="goToGrammarReview">
            立即复习 →
          </button>
        </div>
        <p v-if="reviewMsg" class="srs-msg">{{ reviewMsg }}</p>
      </div>
    </template>

    <!-- Exercise overlay -->
    <Teleport to="body">
      <div v-if="showExercises && exercises.length > 0" class="exercise-overlay" @click.self="closeExercises">
        <div class="exercise-panel">
          <div class="exercise-header">
            <span class="exercise-title">练习 {{ currentIdx + 1 }}/{{ exercises.length }}</span>
            <button class="exercise-close" @click="closeExercises">✕</button>
          </div>

          <div class="exercise-body">
            <span class="exercise-type">
              {{ exercises[currentIdx].type === 'fill_blank' ? '填空题' : exercises[currentIdx].type === 'sentence_build' ? '造句题' : '改错题' }}
            </span>

            <p class="exercise-question">{{ exercises[currentIdx].question }}</p>

            <!-- Options for fill_blank -->
            <div v-if="exercises[currentIdx].type === 'fill_blank'" class="options-grid">
              <button
                v-for="(opt, oi) in exercises[currentIdx].options"
                :key="oi"
                class="option-btn"
                :class="{
                  selected: selectedOption === opt,
                  correct: showAnswer && opt === exercises[currentIdx].answer,
                  wrong: showAnswer && selectedOption === opt && opt !== exercises[currentIdx].answer,
                }"
                @click="selectOption(opt)"
              >
                {{ opt }}
              </button>
            </div>

            <!-- Answer section -->
            <div v-if="showAnswer" class="answer-box">
              <div class="answer-label">✅ 答案</div>
              <div class="answer-text">{{ exercises[currentIdx].answer }}</div>
              <div class="answer-explanation">{{ exercises[currentIdx].explanation }}</div>
            </div>

            <!-- Actions -->
            <div class="exercise-actions">
              <button v-if="!showAnswer" class="action-btn check" @click="checkAnswer" :disabled="!selectedOption">
                检查
              </button>
              <button v-else-if="currentIdx < exercises.length - 1" class="action-btn next" @click="nextExercise">
                下一题
              </button>
              <button v-else class="action-btn done" @click="closeExercises">
                完成 ({{ score }}/{{ exercises.length }})
              </button>
            </div>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.detail-page {
  max-width: 700px;
  margin: 0 auto;
  padding: 32px 20px;
}

.page-header {
  margin-bottom: 20px;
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
  margin: 0;
}

.meta-tags {
  display: flex;
  gap: 8px;
  margin-bottom: 20px;
}

.level-tag {
  font-size: 12px;
  font-weight: 600;
  padding: 4px 12px;
  border-radius: 6px;
}

.topic-tag {
  font-size: 12px;
  color: var(--color-text-secondary);
  padding: 4px 12px;
  border-radius: 6px;
  background: #F3F4F6;
}

.jlpt-tag {
  font-size: 12px;
  font-weight: 700;
  padding: 4px 10px;
  border-radius: 6px;
}

.section {
  margin-bottom: 24px;
}

.section-title {
  font-size: 16px;
  font-weight: 700;
  color: var(--color-text);
  margin: 0 0 10px;
}

.explanation {
  font-size: 15px;
  color: #374151;
  line-height: 1.8;
  white-space: pre-wrap;
}

.pattern-box {
  padding: 16px 20px;
  background: rgba(109, 92, 231, 0.06);
  border-radius: 8px;
  border-left: 4px solid #6D5CE7;
}

.pattern-text {
  font-size: 15px;
  color: #6D5CE7;
  font-family: monospace;
  background: none;
  padding: 0;
}

.example-card {
  padding: 14px 16px;
  background: #fff;
  border-radius: 8px;
  border: 1px solid var(--color-border);
  margin-bottom: 8px;
  cursor: pointer;
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}

.example-card:hover {
  border-color: var(--color-primary);
  box-shadow: var(--shadow-sm);
}

.ex-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.ex-target {
  font-size: 17px;
  font-weight: 700;
  color: #FF6B45;
}

.ex-play {
  font-size: 18px;
  opacity: 0.5;
}

.example-card:hover .ex-play {
  opacity: 1;
}

.ex-pinyin {
  font-size: 13px;
  color: var(--color-text-secondary);
  margin-top: 4px;
}

.ex-chinese {
  font-size: 14px;
  color: var(--color-text);
  margin-top: 4px;
}

.notes {
  font-size: 14px;
  color: #6B7280;
  line-height: 1.8;
  padding: 16px;
  background: #FFFbeb;
  border-radius: 12px;
  border-left: 4px solid #F59E0B;
}

.exercise-section {
  text-align: center;
  margin-top: 32px;
}

/* SRS Review section */
.srs-section {
  margin-top: 16px;
  padding: 16px 20px;
  background: rgba(16, 185, 129, 0.04);
  border-radius: 12px;
  border: 1px solid rgba(16, 185, 129, 0.15);
}

.srs-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.srs-row.srs-active {
  background: rgba(16, 185, 129, 0.06);
  padding: 8px 12px;
  border-radius: 8px;
}

.srs-hint {
  font-size: 13px;
  color: var(--color-text-secondary);
  flex: 1;
  min-width: 0;
}

.srs-btn {
  padding: 8px 20px;
  background: #10B981;
  color: #fff;
  border: none;
  border-radius: 8px;
  font-size: 13px;
  font-weight: 700;
  cursor: pointer;
  transition: opacity 0.2s;
  white-space: nowrap;
}

.srs-btn:hover { opacity: 0.85; }
.srs-btn:disabled { opacity: 0.5; cursor: not-allowed; }

.srs-review-btn {
  background: #6D5CE7;
}

.srs-msg {
  margin: 8px 0 0;
  font-size: 13px;
  color: #10B981;
  text-align: center;
  font-weight: 600;
}

.exercise-btn {
  padding: 12px 32px;
  background: #6D5CE7;
  color: #fff;
  border: none;
  border-radius: 8px;
  font-size: 15px;
  font-weight: 700;
  cursor: pointer;
  transition: opacity 0.2s;
}

.exercise-btn:hover {
  opacity: 0.85;
}

.exercise-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

/* Exercise overlay */
.exercise-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 9999;
  padding: 20px;
}

.exercise-panel {
  background: #fff;
  border-radius: 20px;
  width: 100%;
  max-width: 480px;
  max-height: 80vh;
  overflow-y: auto;
}

.exercise-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 20px;
  border-bottom: 1px solid var(--color-border);
}

.exercise-title {
  font-size: 16px;
  font-weight: 700;
  color: var(--color-text);
}

.exercise-close {
  background: none;
  border: none;
  font-size: 20px;
  color: var(--color-text-secondary);
  cursor: pointer;
}

.exercise-body {
  padding: 20px;
}

.exercise-type {
  font-size: 12px;
  color: #6D5CE7;
  background: rgba(109, 92, 231, 0.08);
  padding: 4px 12px;
  border-radius: 6px;
}

.exercise-question {
  font-size: 16px;
  color: var(--color-text);
  line-height: 1.6;
  margin: 16px 0;
}

.options-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
  margin-bottom: 16px;
}

.option-btn {
  padding: 12px;
  border: 2px solid var(--color-border);
  border-radius: 12px;
  background: #fff;
  cursor: pointer;
  font-size: 14px;
  transition: all 0.2s;
}

.option-btn.selected {
  border-color: #6D5CE7;
  background: rgba(109, 92, 231, 0.08);
}

.option-btn.correct {
  border-color: #10B981;
  background: rgba(16, 185, 129, 0.08);
  color: #10B981;
}

.option-btn.wrong {
  border-color: #EF4444;
  background: rgba(239, 68, 68, 0.08);
  color: #EF4444;
}

.answer-box {
  padding: 16px;
  background: #F9FAFB;
  border-radius: 12px;
  margin-bottom: 16px;
}

.answer-label {
  font-size: 12px;
  color: var(--color-text-secondary);
  margin-bottom: 6px;
}

.answer-text {
  font-size: 16px;
  font-weight: 700;
  color: #10B981;
}

.answer-explanation {
  font-size: 13px;
  color: #374151;
  line-height: 1.6;
  margin-top: 8px;
}

.exercise-actions {
  text-align: center;
}

.action-btn {
  padding: 12px 48px;
  border: none;
  border-radius: 12px;
  font-size: 15px;
  font-weight: 700;
  color: #fff;
  cursor: pointer;
  transition: all 0.2s;
}

.action-btn.check { background: #6D5CE7; }
.action-btn.next { background: #FF6B45; }
.action-btn.done { background: #10B981; }
.action-btn:disabled { opacity: 0.4; cursor: not-allowed; }

.loading {
  text-align: center;
  padding: 40px;
  color: var(--color-text-secondary);
}

@media (max-width: 768px) {
  .detail-page {
    padding: 20px 16px;
  }
  .options-grid {
    grid-template-columns: 1fr;
  }
}
</style>
