<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { getListeningExercises } from '@/api/learn'
import type { ListeningExercise } from '@/api/learn'
import { playAudio } from '@/utils/audio'
import AppHeader from '@/components/AppHeader.vue'

const router = useRouter()
const lang = ref('vi')
const exerciseType = ref<'multiple_choice' | 'dictation'>('multiple_choice')

const exercises = ref<ListeningExercise[]>([])
const currentIdx = ref(0)
const loading = ref(false)
const started = ref(false)
const finished = ref(false)
const score = ref(0)
const answered = ref(false)   // user has submitted an answer for current card
const selectedOption = ref('')
const dictationInput = ref('')
const playing = ref(false)

const current = computed(() => exercises.value[currentIdx.value] || null)
const isCorrect = computed(() => {
  if (!current.value || !answered.value) return false
  if (current.value.type === 'multiple_choice') {
    return selectedOption.value === current.value.answer
  }
  const normalized = (s: string) => s.trim().toLowerCase().replace(/\s+/g, ' ')
  return normalized(dictationInput.value) === normalized(current.value.answer)
})
const progress = computed(() =>
  exercises.value.length ? `${currentIdx.value + 1} / ${exercises.value.length}` : ''
)
const progressPct = computed(() =>
  exercises.value.length ? (currentIdx.value / exercises.value.length) * 100 : 0
)

async function start() {
  loading.value = true
  try {
    const res = await getListeningExercises(lang.value, exerciseType.value, 8)
    exercises.value = res.exercises
    started.value = true
    currentIdx.value = 0
    score.value = 0
    resetCard()
  } catch {
    // If generation fails, leave exercises empty — UI shows "no material" message.
  }
  loading.value = false
}

function resetCard() {
  selectedOption.value = ''
  dictationInput.value = ''
  answered.value = false
  playing.value = false
}

function playAudioCurrent() {
  if (!current.value) return
  playing.value = true
  playAudio(current.value.audio_text, lang.value as 'vi' | 'ja' | 'en').finally(() => {
    playing.value = false
  })
}

function submitChoice() {
  if (!current.value || selectedOption.value === '' || answered.value) return
  answered.value = true
  if (selectedOption.value === current.value.answer) {
    score.value++
  }
}

function submitDictation() {
  if (!current.value || dictationInput.value.trim() === '' || answered.value) return
  answered.value = true
  const normalized = (s: string) => s.trim().toLowerCase().replace(/\s+/g, ' ')
  if (normalized(dictationInput.value) === normalized(current.value.answer)) {
    score.value++
  }
}

function nextCard() {
  if (currentIdx.value < exercises.value.length - 1) {
    currentIdx.value++
    resetCard()
  } else {
    finished.value = true
  }
}

function restart() {
  started.value = false
  finished.value = false
  exercises.value = []
  currentIdx.value = 0
  score.value = 0
  resetCard()
}

function goBack() {
  router.push({ path: '/learn', query: { lang: lang.value } })
}

onMounted(() => {})
</script>

<template>
  <div class="listening-page">
    <AppHeader />

    <div class="listening-container">
      <!-- Setup screen -->
      <div v-if="!started" class="setup-card">
        <div class="setup-icon">🎧</div>
        <h1 class="setup-title">听力练习</h1>
        <p class="setup-subtitle">听录音，训练耳朵 — 从词汇到句子的渐进式听力理解</p>

        <div class="setup-options">
          <div class="setup-group">
            <label class="setup-label">语言</label>
            <div class="lang-btns">
              <button
                v-for="l in [{code:'vi',name:'越南语'},{code:'ja',name:'日语'},{code:'en',name:'英语'}]"
                :key="l.code"
                class="lang-btn"
                :class="{ active: lang === l.code }"
                @click="lang = l.code"
              >{{ l.name }}</button>
            </div>
          </div>

          <div class="setup-group">
            <label class="setup-label">题型</label>
            <div class="type-btns">
              <button
                class="type-btn"
                :class="{ active: exerciseType === 'multiple_choice' }"
                @click="exerciseType = 'multiple_choice'"
              >
                <span class="type-icon">🔊</span>
                <span>听音选义</span>
                <span class="type-desc">听录音，从4个选项中选择正确意思</span>
              </button>
              <button
                class="type-btn"
                :class="{ active: exerciseType === 'dictation' }"
                @click="exerciseType = 'dictation'"
              >
                <span class="type-icon">✍️</span>
                <span>听写</span>
                <span class="type-desc">听录音，输入你听到的内容</span>
              </button>
            </div>
          </div>
        </div>

        <button class="start-btn" :disabled="loading" @click="start">
          {{ loading ? '生成中…' : '开始练习' }}
        </button>
      </div>

      <!-- Loading -->
      <div v-else-if="loading" class="loading">加载中…</div>

      <!-- No material -->
      <div v-else-if="!started && exercises.length === 0" class="empty">
        <p>该语言暂无足够的听力练习素材。</p>
        <button class="back-btn" @click="goBack">返回学习中心</button>
      </div>

      <!-- Exercise flow -->
      <template v-else-if="!finished && current">
        <!-- Progress bar -->
        <div class="progress-bar">
          <div class="progress-fill" :style="{ width: progressPct + '%' }"></div>
        </div>
        <div class="progress-text">{{ progress }}</div>

        <div class="exercise-card">
          <!-- Audio playback -->
          <div class="audio-section" @click="playAudioCurrent">
            <button class="play-btn" :class="{ playing }">
              <span class="play-icon">{{ playing ? '🔊' : '🔉' }}</span>
            </button>
            <p class="play-hint">点击播放录音（可重复播放）</p>
          </div>

          <p class="question-text">{{ current.question }}</p>

          <!-- Multiple choice -->
          <div v-if="current.type === 'multiple_choice'" class="options-grid">
            <button
              v-for="(opt, i) in current.options"
              :key="i"
              class="option-btn"
              :class="{
                selected: selectedOption === opt && !answered,
                correct: answered && opt === current.answer,
                wrong: answered && selectedOption === opt && opt !== current.answer,
                disabled: answered,
              }"
              :disabled="answered"
              @click="selectedOption = opt"
            >{{ opt }}</button>
          </div>

          <!-- Dictation input -->
          <div v-if="current.type === 'dictation'" class="dictation-section">
            <input
              v-model="dictationInput"
              class="dictation-input"
              type="text"
              :disabled="answered"
              :placeholder="lang === 'ja' ? '输入你听到的日语…' : lang === 'vi' ? '输入你听到的越南语…' : '输入你听到的英语…'"
              @keyup.enter="submitDictation"
            />
          </div>

          <!-- Answer / explanation -->
          <div v-if="answered" class="answer-section">
            <div class="answer-result" :class="isCorrect ? 'correct' : 'wrong'">
              {{ isCorrect ? '✅ 正确！' : '❌ 不正确' }}
            </div>
            <div v-if="!isCorrect" class="correct-answer">
              正确答案：<strong>{{ current.answer }}</strong>
            </div>
            <div class="explanation">{{ current.explanation }}</div>
          </div>

          <!-- Actions -->
          <div class="actions">
            <button
              v-if="current.type === 'multiple_choice' && !answered"
              class="action-btn check-btn"
              :disabled="selectedOption === ''"
              @click="submitChoice"
            >检查</button>
            <button
              v-if="current.type === 'dictation' && !answered"
              class="action-btn check-btn"
              :disabled="dictationInput.trim() === ''"
              @click="submitDictation"
            >检查</button>
            <button v-if="answered" class="action-btn next-btn" @click="nextCard">
              {{ currentIdx < exercises.length - 1 ? '下一题 →' : '查看结果' }}
            </button>
          </div>
        </div>
      </template>

      <!-- Results -->
      <div v-if="finished" class="results-card">
        <div class="results-icon">🎉</div>
        <h2 class="results-title">练习完成！</h2>
        <div class="results-score">
          <span class="score-big">{{ score }}</span>
          <span class="score-total">/ {{ exercises.length }}</span>
        </div>
        <p class="results-pct">正确率 {{ Math.round(score / exercises.length * 100) }}%</p>
        <div class="results-actions">
          <button class="action-btn restart-btn" @click="restart">再来一轮</button>
          <button class="action-btn back-btn2" @click="goBack">返回学习中心</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.listening-page {
  min-height: 100vh;
  background: var(--color-bg);
}
.listening-container {
  max-width: 600px;
  margin: 0 auto;
  padding: 24px 20px 56px;
}

/* ── Setup ─────────────────────────────────────────── */
.setup-card {
  background: white;
  border-radius: 16px;
  padding: 36px 28px;
  text-align: center;
  box-shadow: 0 2px 12px rgba(0,0,0,0.06);
}
.setup-icon { font-size: 48px; margin-bottom: 8px; }
.setup-title {
  font-size: 24px;
  font-weight: 800;
  color: #0F172A;
  margin: 0 0 6px;
}
.setup-subtitle {
  font-size: 14px;
  color: #6B7280;
  margin: 0 0 28px;
}
.setup-options {
  text-align: left;
  margin-bottom: 28px;
}
.setup-group { margin-bottom: 20px; }
.setup-label {
  display: block;
  font-size: 13px;
  font-weight: 700;
  color: #374151;
  margin-bottom: 8px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}
.lang-btns {
  display: flex;
  gap: 8px;
}
.lang-btn {
  flex: 1;
  padding: 10px;
  border: 2px solid #E5E7EB;
  border-radius: 8px;
  background: white;
  font-size: 14px;
  font-weight: 600;
  color: #475569;
  cursor: pointer;
  transition: all 0.15s;
}
.lang-btn:hover { border-color: #CBD5E1; }
.lang-btn.active {
  border-color: #6D5CE7;
  background: rgba(109,92,231,0.06);
  color: #6D5CE7;
}
.type-btns {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.type-btn {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 14px 16px;
  border: 2px solid #E5E7EB;
  border-radius: 10px;
  background: white;
  cursor: pointer;
  transition: all 0.15s;
  text-align: left;
}
.type-btn:hover { border-color: #CBD5E1; }
.type-btn.active {
  border-color: #6D5CE7;
  background: rgba(109,92,231,0.06);
}
.type-icon { font-size: 22px; }
.type-desc {
  font-size: 12px;
  color: #9CA3AF;
  margin-left: auto;
  white-space: nowrap;
}

.start-btn {
  width: 100%;
  padding: 14px;
  background: #6D5CE7;
  color: white;
  border: none;
  border-radius: 10px;
  font-size: 16px;
  font-weight: 700;
  cursor: pointer;
  transition: opacity 0.2s;
}
.start-btn:hover { opacity: 0.9; }
.start-btn:disabled { opacity: 0.5; cursor: not-allowed; }

/* ── Exercise card ──────────────────────────────────── */
.progress-bar {
  height: 4px;
  background: #E5E7EB;
  border-radius: 9999px;
  overflow: hidden;
  margin-bottom: 6px;
}
.progress-fill {
  height: 100%;
  background: #6D5CE7;
  transition: width 0.3s ease;
}
.progress-text {
  font-size: 12px;
  color: #9CA3AF;
  text-align: right;
  margin-bottom: 16px;
  font-weight: 600;
}
.exercise-card {
  background: white;
  border-radius: 16px;
  padding: 28px 24px;
  box-shadow: 0 2px 12px rgba(0,0,0,0.06);
}

/* Audio section */
.audio-section {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  margin-bottom: 20px;
  cursor: pointer;
}
.play-btn {
  width: 72px;
  height: 72px;
  border-radius: 50%;
  background: linear-gradient(135deg, #6D5CE7, #8B5CF6);
  border: none;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: transform 0.2s, box-shadow 0.2s;
  box-shadow: 0 4px 16px rgba(109,92,231,0.3);
}
.play-btn:hover { transform: scale(1.05); }
.play-btn.playing { animation: pulse 1s infinite; }
.play-icon { font-size: 28px; }
@keyframes pulse {
  0%, 100% { box-shadow: 0 4px 16px rgba(109,92,231,0.3); }
  50% { box-shadow: 0 4px 28px rgba(109,92,231,0.5); }
}
.play-hint {
  font-size: 12px;
  color: #9CA3AF;
}

.question-text {
  font-size: 15px;
  font-weight: 600;
  color: #374151;
  text-align: center;
  margin-bottom: 20px;
}

/* Options */
.options-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
  margin-bottom: 20px;
}
.option-btn {
  padding: 14px 12px;
  border: 2px solid #E5E7EB;
  border-radius: 10px;
  background: white;
  font-size: 14px;
  font-weight: 500;
  color: #374151;
  cursor: pointer;
  transition: all 0.2s;
  text-align: center;
  line-height: 1.4;
}
.option-btn:hover:not(.disabled) { border-color: #6D5CE7; }
.option-btn.selected {
  border-color: #6D5CE7;
  background: rgba(109,92,231,0.08);
  color: #6D5CE7;
}
.option-btn.correct {
  border-color: #10B981;
  background: rgba(16,185,129,0.08);
  color: #10B981;
}
.option-btn.wrong {
  border-color: #EF4444;
  background: rgba(239,68,68,0.08);
  color: #EF4444;
}
.option-btn.disabled { cursor: default; }

/* Dictation */
.dictation-section { margin-bottom: 20px; }
.dictation-input {
  width: 100%;
  padding: 14px 16px;
  border: 2px solid #E5E7EB;
  border-radius: 10px;
  font-size: 16px;
  color: #0F172A;
  outline: none;
  transition: border-color 0.2s;
}
.dictation-input:focus { border-color: #6D5CE7; }
.dictation-input:disabled { background: #F9FAFB; }

/* Answer section */
.answer-section {
  padding: 16px;
  background: #F9FAFB;
  border-radius: 12px;
  margin-bottom: 20px;
}
.answer-result {
  font-size: 16px;
  font-weight: 800;
  margin-bottom: 6px;
}
.answer-result.correct { color: #10B981; }
.answer-result.wrong { color: #EF4444; }
.correct-answer {
  font-size: 14px;
  color: #374151;
  margin-bottom: 6px;
}
.explanation {
  font-size: 13px;
  color: #6B7280;
  line-height: 1.6;
}

/* Actions */
.actions { text-align: center; }
.action-btn {
  padding: 12px 48px;
  border: none;
  border-radius: 10px;
  font-size: 15px;
  font-weight: 700;
  color: white;
  cursor: pointer;
  transition: opacity 0.2s;
}
.action-btn:disabled { opacity: 0.4; cursor: not-allowed; }
.check-btn { background: #6D5CE7; }
.next-btn { background: #FF6B45; }
.restart-btn { background: #6D5CE7; }
.back-btn2 { background: #6B7280; margin-left: 8px; }

/* ── Results ────────────────────────────────────────── */
.results-card {
  background: white;
  border-radius: 16px;
  padding: 40px 28px;
  text-align: center;
  box-shadow: 0 2px 12px rgba(0,0,0,0.06);
}
.results-icon { font-size: 56px; margin-bottom: 8px; }
.results-title {
  font-size: 22px;
  font-weight: 800;
  color: #0F172A;
  margin: 0 0 20px;
}
.results-score { margin-bottom: 4px; }
.score-big {
  font-size: 56px;
  font-weight: 900;
  color: #6D5CE7;
}
.score-total {
  font-size: 24px;
  font-weight: 600;
  color: #9CA3AF;
}
.results-pct {
  font-size: 16px;
  font-weight: 700;
  color: #374151;
  margin-bottom: 28px;
}
.results-actions {
  display: flex;
  gap: 10px;
  justify-content: center;
  flex-wrap: wrap;
}

/* ── Loading / empty ────────────────────────────────── */
.loading, .empty {
  text-align: center;
  padding: 48px 24px;
  color: var(--color-text-secondary);
}
.empty p { margin-bottom: 16px; }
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
  .listening-container { padding: 16px 12px 40px; }
  .options-grid { grid-template-columns: 1fr; }
  .exercise-card { padding: 20px 16px; }
  .setup-card { padding: 24px 16px; }
}
</style>
