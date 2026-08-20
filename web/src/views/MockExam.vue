<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { startExam, getSection, submitExam } from '@/api/mockexam'
import type { Question } from '@/api/mockexam'
import AppHeader from '@/components/AppHeader.vue'
import { playAudio } from '@/utils/audio'

const route = useRoute()
const router = useRouter()

const examType = (route.query.type as string) || 'jlpt'
const level = (route.query.level as string) || 'N5'

// --- State ---
type SectionData = { name: string; label: string; questions: Question[] }

const loading = ref(true)
const startFailed = ref(false)
const sessionId = ref(0)
const durationMin = ref(45)
const sections = ref<SectionData[]>([])
const currentSectionIdx = ref(0)
const currentQuestionIdx = ref(0)   // index within current section
const answers = ref<Record<string, string>>({})
const flagged = ref<Set<string>>(new Set())
const submitConfirm = ref(false)
const submitting = ref(false)

// Timer
const elapsedSec = ref(0)
const timeLeft = ref(0)
let timerInterval: ReturnType<typeof setInterval> | null = null

// Flat list of all questions for the palette.
const allQuestions = computed(() =>
  sections.value.flatMap(s => s.questions)
)
const totalQuestions = computed(() => allQuestions.value.length)

// Current question
const currentSection = computed(() => sections.value[currentSectionIdx.value] || null)
const currentQ = computed(() => currentSection.value?.questions[currentQuestionIdx.value] || null)

// Global question index (for palette)
const globalIdx = computed(() => {
  let offset = 0
  for (let i = 0; i < currentSectionIdx.value; i++) {
    offset += sections.value[i].questions.length
  }
  return offset + currentQuestionIdx.value
})

// Progress per section
function sectionProgress(si: number) {
  const s = sections.value[si]
  if (!s) return { answered: 0, total: 0 }
  let answered = 0
  for (const q of s.questions) {
    if (answers.value[q.id]) answered++
  }
  return { answered, total: s.questions.length }
}

// --- Timer ---
function startTimer() {
  timeLeft.value = durationMin.value * 60
  elapsedSec.value = 0
  timerInterval = setInterval(() => {
    elapsedSec.value++
    timeLeft.value = Math.max(0, durationMin.value * 60 - elapsedSec.value)
    if (timeLeft.value <= 0) {
      autoSubmit()
    }
  }, 1000)
}

function stopTimer() {
  if (timerInterval) { clearInterval(timerInterval); timerInterval = null }
}

function formatTime(sec: number) {
  const m = Math.floor(sec / 60)
  const s = sec % 60
  return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`
}

const timeUrgent = computed(() => timeLeft.value < 300) // < 5 min

// --- Actions ---
function selectOption(opt: string) {
  if (!currentQ.value) return
  answers.value[currentQ.value.id] = opt
}

function toggleFlag() {
  if (!currentQ.value) return
  if (flagged.value.has(currentQ.value.id)) {
    flagged.value.delete(currentQ.value.id)
  } else {
    flagged.value.add(currentQ.value.id)
  }
}

function playCurrentAudio() {
  if (!currentQ.value || currentQ.value.type !== 'listening') return
  // For listening questions, the "audio_text" isn't stored — use the source context.
  // Fall back to reading the question text via TTS.
  playAudio(currentQ.value.question.replace(/听录音，选择正确的意思.*?：\n?/g, '').replace(/[「」]/g, ''), 'ja')
}

function nextQuestion() {
  if (currentQuestionIdx.value < (currentSection.value?.questions.length || 1) - 1) {
    currentQuestionIdx.value++
  } else if (currentSectionIdx.value < sections.value.length - 1) {
    currentSectionIdx.value++
    currentQuestionIdx.value = 0
  }
}

function prevQuestion() {
  if (currentQuestionIdx.value > 0) {
    currentQuestionIdx.value--
  } else if (currentSectionIdx.value > 0) {
    currentSectionIdx.value--
    currentQuestionIdx.value = sections.value[currentSectionIdx.value].questions.length - 1
  }
}

function jumpTo(globalIndex: number) {
  let offset = 0
  for (let si = 0; si < sections.value.length; si++) {
    const count = sections.value[si].questions.length
    if (offset + count > globalIndex) {
      currentSectionIdx.value = si
      currentQuestionIdx.value = globalIndex - offset
      return
    }
    offset += count
  }
}

async function submitAll() {
  if (submitting.value) return
  submitting.value = true
  try {
    const result = await submitExam(sessionId.value, answers.value)
    stopTimer()
    router.push({ path: '/learn/mock-exam/result', query: { id: result.session_id } })
  } catch {
    // Submission failed — let user retry.
  }
  submitting.value = false
}

function autoSubmit() {
  stopTimer()
  submitAll()
}

// Palette status for a global question index
function qStatus(gi: number): 'answered' | 'flagged' | 'current' | 'unanswered' {
  const q = allQuestions.value[gi]
  if (!q) return 'unanswered'
  if (gi === globalIdx.value) return 'current'
  if (answers.value[q.id]) return 'answered'
  if (flagged.value.has(q.id)) return 'flagged'
  return 'unanswered'
}

onMounted(async () => {
  try {
    const started = await startExam(examType, level)
    sessionId.value = started.session_id
    durationMin.value = started.duration_min
    const secs = started.sections
    for (const sm of secs) {
      const res = await getSection(started.session_id, sm.name)
      sections.value.push({ name: res.section, label: res.label, questions: res.questions })
    }
    startTimer()
  } catch {
    startFailed.value = true
  }
  loading.value = false
})

onUnmounted(() => stopTimer())
</script>

<template>
  <div class="exam-page">
    <AppHeader />

    <div v-if="loading" class="centered">加载中…</div>
    <div v-else-if="startFailed" class="centered">
      <p>启动考试失败，请返回重试。</p>
      <button class="back-btn" @click="router.push('/learn/mock-exam')">返回</button>
    </div>

    <template v-else-if="sections.length > 0">
      <!-- Top bar -->
      <div class="topbar">
        <div class="topbar-left">
          <span class="exam-title">{{ examType.toUpperCase() }} {{ level }} 模考</span>
          <span class="question-counter">第 {{ globalIdx + 1 }} / {{ totalQuestions }} 题</span>
        </div>
        <div class="topbar-center">
          <div class="timer" :class="{ urgent: timeUrgent }">⏱ {{ formatTime(timeLeft) }}</div>
        </div>
        <div class="topbar-right">
          <button class="flag-btn" :class="{ active: currentQ && flagged.has(currentQ.id) }" @click="toggleFlag">
            {{ currentQ && flagged.has(currentQ.id) ? '🏳️ 已标记' : '🏳️ 标记' }}
          </button>
          <button class="submit-top-btn" @click="submitConfirm = true">交卷</button>
        </div>
      </div>

      <!-- Section tabs -->
      <div class="section-tabs">
        <button
          v-for="(s, i) in sections"
          :key="s.name"
          class="tab-btn"
          :class="{ active: currentSectionIdx === i }"
          @click="currentSectionIdx = i; currentQuestionIdx = 0"
        >
          {{ s.label }}
          <span class="tab-count">{{ sectionProgress(i).answered }}/{{ sectionProgress(i).total }}</span>
        </button>
      </div>

      <!-- Question area -->
      <div v-if="currentQ" class="question-area">
        <div class="question-type-badge">{{ currentQ.type }}</div>

        <!-- Listening: play button -->
        <div v-if="currentQ.type === 'listening'" class="listening-bar" @click="playCurrentAudio">
          <button class="play-circle">🔊</button>
          <span>点击播放录音</span>
        </div>

        <p class="question-text">{{ currentQ.question }}</p>

        <div class="options-list">
          <button
            v-for="(opt, idx) in currentQ.options"
            :key="idx"
            class="option-btn"
            :class="{ selected: answers[currentQ.id] === opt }"
            @click="selectOption(opt)"
          >
            <span class="opt-letter">{{ String.fromCharCode(65 + idx) }}</span>
            <span class="opt-text">{{ opt }}</span>
          </button>
        </div>
      </div>

      <!-- Bottom nav + palette -->
      <div class="bottom-bar">
        <div class="nav-btns">
          <button class="nav-btn" :disabled="globalIdx === 0" @click="prevQuestion">← 上一题</button>
          <button
            v-if="globalIdx < totalQuestions - 1"
            class="nav-btn next"
            @click="nextQuestion"
          >下一题 →</button>
          <button v-else class="nav-btn submit" @click="submitConfirm = true">交卷 →</button>
        </div>

        <!-- Question palette -->
        <div class="palette">
          <div class="palette-label">答题卡</div>
          <div class="palette-grid">
            <button
              v-for="(q, i) in allQuestions"
              :key="q.id"
              class="palette-cell"
              :class="qStatus(i)"
              :title="`Q${i + 1}: ${q.type}`"
              @click="jumpTo(i)"
            >{{ i + 1 }}</button>
          </div>
          <div class="palette-legend">
            <span class="legend-item"><span class="dot answered"></span>已答</span>
            <span class="legend-item"><span class="dot current"></span>当前</span>
            <span class="legend-item"><span class="dot flagged"></span>标记</span>
            <span class="legend-item"><span class="dot unanswered"></span>未答</span>
          </div>
        </div>
      </div>

      <!-- Submit confirmation overlay -->
      <div v-if="submitConfirm" class="overlay" @click.self="submitConfirm = false">
        <div class="overlay-card">
          <h3>确认交卷？</h3>
          <p>已答 {{ Object.keys(answers).length }} / {{ totalQuestions }} 题</p>
          <p class="overlay-hint">未答题目将计为错误。</p>
          <div class="overlay-actions">
            <button class="overlay-btn cancel" @click="submitConfirm = false">继续答题</button>
            <button class="overlay-btn confirm" :disabled="submitting" @click="submitAll">
              {{ submitting ? '提交中…' : '确认交卷' }}
            </button>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<style scoped>
.exam-page {
  min-height: 100vh;
  background: #F9FAFB;
  display: flex;
  flex-direction: column;
}
.centered {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 60vh;
  color: var(--color-text-secondary);
  gap: 12px;
}

/* ── Top bar ──────────────────────────────────────────── */
.topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 20px;
  background: white;
  border-bottom: 1px solid #E5E7EB;
  position: sticky;
  top: 0;
  z-index: 10;
  flex-shrink: 0;
}
.topbar-left { display: flex; align-items: center; gap: 12px; }
.exam-title { font-size: 15px; font-weight: 800; color: #0F172A; }
.question-counter { font-size: 12px; color: #9CA3AF; font-weight: 600; }
.topbar-center { }
.timer {
  font-size: 18px;
  font-weight: 800;
  color: #374151;
  font-variant-numeric: tabular-nums;
}
.timer.urgent { color: #EF4444; animation: tick 1s infinite; }
@keyframes tick {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.5; }
}
.topbar-right { display: flex; gap: 8px; align-items: center; }
.flag-btn {
  padding: 6px 12px;
  border: 1px solid #D1D5DB;
  border-radius: 6px;
  background: white;
  font-size: 13px;
  cursor: pointer;
  transition: all 0.15s;
}
.flag-btn.active { background: #FEF3C7; border-color: #F59E0B; }
.submit-top-btn {
  padding: 6px 14px;
  background: #FF6B45;
  color: white;
  border: none;
  border-radius: 6px;
  font-size: 13px;
  font-weight: 700;
  cursor: pointer;
  transition: opacity 0.2s;
}
.submit-top-btn:hover { opacity: 0.88; }

/* ── Section tabs ─────────────────────────────────────── */
.section-tabs {
  display: flex;
  gap: 0;
  background: white;
  border-bottom: 1px solid #E5E7EB;
  overflow-x: auto;
  flex-shrink: 0;
}
.tab-btn {
  flex: 1;
  min-width: 0;
  padding: 10px 8px;
  border: none;
  border-bottom: 2px solid transparent;
  background: transparent;
  font-size: 13px;
  font-weight: 600;
  color: #9CA3AF;
  cursor: pointer;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 2px;
  transition: all 0.15s;
  white-space: nowrap;
}
.tab-btn.active { color: #6D5CE7; border-bottom-color: #6D5CE7; }
.tab-count { font-size: 11px; color: #CBD5E1; font-weight: 600; }
.tab-btn.active .tab-count { color: #6D5CE7; }

/* ── Question area ────────────────────────────────────── */
.question-area {
  flex: 1;
  max-width: 720px;
  width: 100%;
  margin: 24px auto;
  padding: 0 16px;
}
.question-type-badge {
  display: inline-block;
  font-size: 11px;
  font-weight: 800;
  color: #6D5CE7;
  background: rgba(109,92,231,0.08);
  padding: 3px 10px;
  border-radius: 9999px;
  margin-bottom: 16px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}
.listening-bar {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 16px;
  cursor: pointer;
  padding: 12px 16px;
  background: #F3F4F6;
  border-radius: 10px;
}
.play-circle {
  width: 44px;
  height: 44px;
  border-radius: 50%;
  background: linear-gradient(135deg, #6D5CE7, #8B5CF6);
  border: none;
  font-size: 20px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  flex-shrink: 0;
}
.listening-bar span { font-size: 13px; color: #6B7280; font-weight: 600; }
.question-text {
  font-size: 16px;
  font-weight: 600;
  color: #0F172A;
  line-height: 1.7;
  margin-bottom: 20px;
  white-space: pre-line;
}
.options-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.option-btn {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 14px 16px;
  border: 2px solid #E5E7EB;
  border-radius: 10px;
  background: white;
  cursor: pointer;
  transition: all 0.2s;
  text-align: left;
  width: 100%;
}
.option-btn:hover { border-color: #CBD5E1; }
.option-btn.selected {
  border-color: #6D5CE7;
  background: rgba(109,92,231,0.06);
}
.opt-letter {
  width: 26px;
  height: 26px;
  border-radius: 50%;
  background: #F3F4F6;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 13px;
  font-weight: 800;
  color: #6B7280;
  flex-shrink: 0;
}
.option-btn.selected .opt-letter {
  background: #6D5CE7;
  color: white;
}
.opt-text {
  font-size: 14px;
  color: #374151;
  line-height: 1.5;
  flex: 1;
}

/* ── Bottom bar ───────────────────────────────────────── */
.bottom-bar {
  background: white;
  border-top: 1px solid #E5E7EB;
  padding: 12px 16px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-shrink: 0;
}
.nav-btns { display: flex; gap: 8px; }
.nav-btn {
  padding: 8px 18px;
  border: 1px solid #D1D5DB;
  border-radius: 7px;
  background: white;
  font-size: 13px;
  font-weight: 600;
  color: #374151;
  cursor: pointer;
  transition: all 0.15s;
}
.nav-btn:disabled { opacity: 0.4; cursor: not-allowed; }
.nav-btn.next { background: #6D5CE7; color: white; border-color: #6D5CE7; }
.nav-btn.submit { background: #FF6B45; color: white; border-color: #FF6B45; }

/* Palette */
.palette { display: flex; align-items: center; gap: 12px; }
.palette-label { font-size: 12px; font-weight: 700; color: #6B7280; }
.palette-grid {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  max-width: 320px;
}
.palette-cell {
  width: 30px;
  height: 30px;
  border: 1px solid #E5E7EB;
  border-radius: 5px;
  background: white;
  font-size: 11px;
  font-weight: 700;
  color: #9CA3AF;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.15s;
}
.palette-cell.answered { background: #10B981; color: white; border-color: #10B981; }
.palette-cell.current { background: #6D5CE7; color: white; border-color: #6D5CE7; box-shadow: 0 0 0 2px rgba(109,92,231,0.2); }
.palette-cell.flagged { background: #FEF3C7; color: #92400E; border-color: #F59E0B; }
.palette-cell.unanswered { background: white; }
.palette-legend { display: flex; gap: 8px; }
.legend-item { display: flex; align-items: center; gap: 3px; font-size: 10px; color: #9CA3AF; font-weight: 600; }
.dot { width: 10px; height: 10px; border-radius: 3px; display: inline-block; }
.dot.answered { background: #10B981; }
.dot.current { background: #6D5CE7; }
.dot.flagged { background: #FEF3C7; border: 1px solid #F59E0B; }
.dot.unanswered { background: white; border: 1px solid #D1D5DB; }

/* ── Overlay ──────────────────────────────────────────── */
.overlay {
  position: fixed;
  inset: 0;
  background: rgba(0,0,0,0.4);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 100;
}
.overlay-card {
  background: white;
  border-radius: 14px;
  padding: 28px 24px;
  max-width: 360px;
  width: 90%;
  text-align: center;
}
.overlay-card h3 { font-size: 18px; font-weight: 800; color: #0F172A; margin: 0 0 8px; }
.overlay-card p { font-size: 14px; color: #6B7280; margin: 4px 0; }
.overlay-hint { font-size: 12px; color: #EF4444; font-weight: 600; }
.overlay-actions { display: flex; gap: 8px; margin-top: 20px; }
.overlay-btn {
  flex: 1;
  padding: 10px;
  border-radius: 8px;
  font-size: 14px;
  font-weight: 700;
  cursor: pointer;
  border: none;
  transition: opacity 0.2s;
}
.overlay-btn.cancel { background: #F3F4F6; color: #374151; }
.overlay-btn.confirm { background: #FF6B45; color: white; }
.overlay-btn:disabled { opacity: 0.5; }

.back-btn {
  padding: 8px 24px;
  background: #6D5CE7;
  color: white;
  border: none;
  border-radius: 8px;
  font-size: 14px;
  font-weight: 700;
  cursor: pointer;
}

@media (max-width: 768px) {
  .topbar { padding: 8px 12px; }
  .exam-title { font-size: 13px; }
  .question-area { margin: 16px auto; padding: 0 12px; }
  .bottom-bar { flex-direction: column; align-items: stretch; gap: 10px; padding: 10px 12px; }
  .palette { justify-content: center; }
  .palette-grid { max-width: 280px; justify-content: center; }
  .nav-btns { justify-content: center; }
}
</style>
