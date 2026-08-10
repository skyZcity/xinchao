<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getDueCards } from '@/api/learn'
import type { ReviewCard } from '@/api/learn'
import { playAudio } from '@/utils/audio'

function furiganaHTML(text: string): string {
  if (!text) return ''
  const esc = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
  const parts: string[] = []
  let remaining = text
  const re = /^([^{}]*?)\{([^}]+)\}/
  while (remaining) {
    const m = remaining.match(re)
    if (!m) { parts.push(esc(remaining)); break }
    const [, base, reading] = m
    parts.push(`<ruby>${esc(base)}<rt>${esc(reading)}</rt></ruby>`)
    remaining = remaining.slice(m[0].length)
  }
  return parts.join('')
}

const route = useRoute()
const router = useRouter()
const deckId = Number(route.query.deck_id)
const deckTitle = ref((route.query.title as string) || '词汇测验')
const lang = ref((route.query.lang as string) || 'ja')

// Quiz mode: 'meaning' = JP→CN, 'listening' = audio→JP
type QuizMode = 'meaning' | 'listening'
const quizMode = ref<QuizMode>('meaning')

const cards = ref<ReviewCard[]>([])
const currentIdx = ref(0)
const loading = ref(true)

// Question state
const question = ref<ReviewCard | null>(null)
const options = ref<ReviewCard[]>([])
const selected = ref<ReviewCard | null>(null)
const showAnswer = ref(false)
const score = ref(0)
const total = ref(0)
const streak = ref(0)
const bestStreak = ref(0)

// Session stats
const sessionCorrect = ref(0)
const sessionTotal = ref(0)
const showExampleTrans = ref(false)

const progress = computed(() =>
  cards.value.length ? `${currentIdx.value + 1} / ${cards.value.length}` : ''
)

function shuffle<T>(arr: T[]): T[] {
  const a = [...arr]
  for (let i = a.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1))
    ;[a[i], a[j]] = [a[j], a[i]]
  }
  return a
}

function generateOptions(correct: ReviewCard) {
  const others = cards.value.filter(c => c.id !== correct.id)
  const shuffled = shuffle(others)
  const opts = shuffle([correct, ...shuffled.slice(0, 3)])
  return opts
}

function nextQuestion() {
  if (currentIdx.value >= cards.value.length) return
  const card = cards.value[currentIdx.value]
  question.value = card
  options.value = generateOptions(card)
  selected.value = null
  showAnswer.value = false
  showExampleTrans.value = false
}

function selectOption(card: ReviewCard) {
  if (showAnswer.value || !question.value) return
  selected.value = card
  showAnswer.value = true
  total.value++
  sessionTotal.value++
  if (card.id === question.value.id) {
    score.value++
    sessionCorrect.value++
    streak.value++
    if (streak.value > bestStreak.value) bestStreak.value = streak.value
  } else {
    streak.value = 0
  }
  setTimeout(() => {
    if (currentIdx.value < cards.value.length - 1) {
      currentIdx.value++
      nextQuestion()
    }
  }, 900)
}

function play(text: string) {
  playAudio(text, lang.value as 'vi' | 'ja' | 'en' | 'zh').catch(() => {})
}

function playExample() {
  if (question.value?.example_sentence) {
    playAudio(question.value.example_sentence, lang.value as 'vi' | 'ja' | 'en').catch(() => {})
  }
}

function goBack() {
  router.push({ path: '/learn/flashcards', query: { lang: lang.value } })
}

async function loadData() {
  loading.value = true
  try {
    if (deckId) {
      cards.value = await getDueCards(deckId, 20)
    } else {
      cards.value = []
    }
    if (cards.value.length > 0) {
      nextQuestion()
    }
  } catch {
    cards.value = []
  }
  loading.value = false
}

onMounted(loadData)
</script>

<template>
  <div class="quiz-page">
    <!-- Header -->
    <div class="quiz-header">
      <button class="back-btn" @click="goBack">← 返回</button>
      <h1 class="quiz-title">{{ deckTitle }}</h1>
      <span class="progress-text">{{ progress }}</span>
    </div>

    <!-- Mode toggle -->
    <div class="mode-toggle">
      <button
        class="mode-btn"
        :class="{ active: quizMode === 'meaning' }"
        @click="quizMode = 'meaning'; loadData()"
      >
        📖 看词选义
      </button>
      <button
        class="mode-btn"
        :class="{ active: quizMode === 'listening' }"
        @click="quizMode = 'listening'; loadData()"
      >
        🔊 听音选词
      </button>
    </div>

    <!-- Stats bar -->
    <div class="stats-bar">
      <span class="stat-item">✅ {{ score }}/{{ total }}</span>
      <span class="stat-item">🔥 连对 {{ streak }}</span>
      <span v-if="bestStreak > 1" class="stat-item">🏆 最佳 {{ bestStreak }}</span>
    </div>

    <div v-if="loading" class="loading">加载中...</div>

    <!-- No cards -->
    <div v-else-if="cards.length === 0" class="empty">
      <div class="empty-icon">📚</div>
      <h2 class="empty-title">没有可测验的词汇</h2>
      <p class="empty-desc">请先在单词卡中添加词汇</p>
      <button class="back-btn-primary" @click="goBack">返回卡组列表</button>
    </div>

    <!-- Quiz finished -->
    <div v-else-if="currentIdx >= cards.length && showAnswer" class="finished">
      <div class="finished-icon">🎉</div>
      <h2 class="finished-title">测验完成！</h2>
      <div class="finished-stats">
        <div class="fs-card">
          <span class="fs-num">{{ score }}</span>
          <span class="fs-label">正确</span>
        </div>
        <div class="fs-card">
          <span class="fs-num">{{ total }}</span>
          <span class="fs-label">总数</span>
        </div>
        <div class="fs-card">
          <span class="fs-num">{{ total ? Math.round(score / total * 100) : 0 }}%</span>
          <span class="fs-label">正确率</span>
        </div>
        <div class="fs-card">
          <span class="fs-num">{{ bestStreak }}</span>
          <span class="fs-label">最佳连对</span>
        </div>
      </div>
      <button class="back-btn-primary" @click="currentIdx = 0; score = 0; total = 0; streak = 0; bestStreak = 0; loadData()">
        再来一次
      </button>
    </div>

    <!-- Quiz body — slide in each new question -->
    <template v-else-if="question">
      <transition name="content-fade" mode="out-in">
      <div :key="currentIdx" class="quiz-body">
        <!-- Question card -->
        <div class="question-card">
          <div v-if="quizMode === 'meaning'" class="question-content">
            <div class="q-word">{{ question.front_text }}</div>
            <div v-if="question.ipa" class="q-ipa"><span class="ipa-label">IPA</span> {{ question.ipa }}</div>
            <div v-if="question.furigana" class="q-furigana" v-html="furiganaHTML(question.furigana)"></div>
            <div v-if="question.pronunciation" class="q-pronunciation">{{ question.pronunciation }}</div>
            <button class="play-btn" @click="play(question.front_text)">🔊</button>
          </div>
          <div v-else class="question-content listening">
            <div class="listen-icon" @click="play(question.front_text)">🔊</div>
            <div class="listen-hint">点击播放发音，选择对应的词语</div>
            <div class="q-word hidden">{{ question.front_text }}</div>
          </div>
        </div>

        <!-- Options -->
        <div class="options-grid">
          <button
            v-for="opt in options"
            :key="opt.id"
            class="option-card"
            :class="{
              selected: selected && selected.id === opt.id,
              correct: showAnswer && opt.id === question.id,
              wrong: showAnswer && selected && selected.id === opt.id && opt.id !== question.id,
            }"
            @click="selectOption(opt)"
          >
            <span class="opt-text">
              {{ quizMode === 'meaning' ? opt.back_text : opt.front_text }}
            </span>
            <span v-if="quizMode === 'meaning' && opt.pronunciation" class="opt-pronunciation">
              {{ opt.pronunciation }}
            </span>
          </button>
        </div>

        <!-- Example explanation (shown after answering) -->
        <div v-if="showAnswer && question?.example_sentence" class="explanation">
          <div class="explanation-header">
            <span class="explanation-label">
              {{ selected?.id === question.id ? '✅ 正确' : '❌ 正确答案' }}
            </span>
            <span class="explanation-word">{{ question.front_text }} → {{ question.back_text }}</span>
          </div>
          <div class="example-row">
            <span class="example-label">例句</span>
            <button class="example-play" @click.stop="playExample" title="播放例句发音">
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
                <polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/>
                <path d="M19.07 4.93a10 10 0 0 1 0 14.14M15.54 8.46a5 5 0 0 1 0 7.07"/>
              </svg>
            </button>
          </div>
          <div class="example-text">{{ question.example_sentence }}</div>
          <button v-if="question.example_translation" class="example-toggle" @click.stop="showExampleTrans = !showExampleTrans">
            {{ showExampleTrans ? '隐藏译文 ▲' : '显示译文 ▼' }}
          </button>
          <div v-if="showExampleTrans && question.example_translation" class="example-trans">
            {{ question.example_translation }}
          </div>
        </div>

        <!-- Next button -->
        <div class="next-row" v-if="showAnswer">
          <button class="next-btn" @click="currentIdx++; nextQuestion()">
            {{ currentIdx >= cards.length - 1 ? '查看结果' : '下一题 →' }}
          </button>
        </div>
      </div>
      </transition>
    </template>
  </div>
</template>

<style scoped>
.quiz-page {
  max-width: 640px;
  margin: 0 auto;
  padding: 40px 20px;
  min-height: 100vh;
  animation: fadeInUp 0.6s ease;
}

@keyframes fadeInUp {
  from { opacity: 0; transform: translateY(20px); }
  to { opacity: 1; transform: translateY(0); }
}

/* Header */
.quiz-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 24px;
}

.back-btn {
  background: none;
  border: none;
  color: var(--color-primary);
  font-size: 14px;
  cursor: pointer;
  font-weight: 600;
}

.quiz-title {
  flex: 1;
  font-size: 18px;
  font-weight: 800;
  color: var(--color-text);
  margin: 0;
  text-align: center;
}

.progress-text {
  font-size: 13px;
  color: var(--color-text-secondary);
  font-weight: 500;
}

/* Mode toggle */
.mode-toggle {
  display: flex;
  gap: 8px;
  justify-content: center;
  margin-bottom: 20px;
}

.mode-btn {
  padding: 8px 20px;
  border: 2px solid var(--color-border);
  border-radius: 9999px;
  background: #fff;
  cursor: pointer;
  font-size: 14px;
  font-weight: 600;
  color: #475569;
  transition: all 0.2s;
}

.mode-btn.active {
  border-color: var(--color-primary);
  background: rgba(16, 185, 129, 0.08);
  color: var(--color-primary);
}

/* Stats bar */
.stats-bar {
  display: flex;
  gap: 16px;
  justify-content: center;
  margin-bottom: 24px;
  flex-wrap: wrap;
}

.stat-item {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text);
  background: #F3F4F6;
  padding: 6px 14px;
  border-radius: 9999px;
}

/* Question card */
.quiz-body {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.question-card {
  background: linear-gradient(135deg, #FF6B45, #FF8A65);
  border-radius: 24px;
  padding: 40px 24px;
  text-align: center;
  box-shadow: 0 8px 32px rgba(255, 107, 69, 0.3);
  min-height: 160px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}

.question-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
}

.question-content.listening {
  gap: 12px;
}

.q-word {
  font-size: 36px;
  font-weight: 900;
  color: #fff;
  letter-spacing: 1px;
}

.q-word.hidden {
  opacity: 0;
}

.q-pronunciation {
  font-size: 16px;
  color: rgba(255, 255, 255, 0.8);
}

.q-ipa {
  font-size: 14px;
  color: rgba(255, 255, 255, 0.7);
  font-family: 'Lucida Sans Unicode', 'Arial Unicode MS', sans-serif;
  margin-bottom: 2px;
}

.q-furigana {
  font-size: 22px;
  font-weight: 700;
  margin-bottom: 6px;
  line-height: 2;
  color: #fff;
}
ruby { ruby-position: over; }
.q-furigana rt { font-size: 0.45em; color: rgba(255,255,255,0.7); }

.play-btn {
  background: rgba(255, 255, 255, 0.2);
  border: none;
  border-radius: 50%;
  width: 44px;
  height: 44px;
  font-size: 20px;
  cursor: pointer;
  margin-top: 4px;
  transition: all 0.2s;
}

.play-btn:hover {
  background: rgba(255, 255, 255, 0.35);
  transform: scale(1.1);
}

.listen-icon {
  font-size: 48px;
  cursor: pointer;
  transition: transform 0.2s;
  user-select: none;
}

.listen-icon:active {
  transform: scale(0.9);
}

.listen-hint {
  font-size: 14px;
  color: rgba(255, 255, 255, 0.7);
}

/* Options */
.options-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

.option-card {
  padding: 18px 16px;
  border: 2px solid var(--color-border);
  border-radius: 16px;
  background: #fff;
  cursor: pointer;
  transition: all 0.2s;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  text-align: center;
}

.option-card:hover {
  border-color: var(--color-primary);
  transform: translateY(-2px);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.06);
}

.option-card.selected {
  border-color: #6D5CE7;
  background: rgba(109, 92, 231, 0.06);
}

.option-card.correct {
  border-color: #10B981;
  background: rgba(16, 185, 129, 0.08);
}

.option-card.wrong {
  border-color: #EF4444;
  background: rgba(239, 68, 68, 0.06);
  opacity: 0.6;
}

.opt-text {
  font-size: 16px;
  font-weight: 700;
  color: var(--color-text);
}

.opt-pronunciation {
  font-size: 12px;
  color: var(--color-text-secondary);
}

/* Loading / Empty / Finished */
.loading, .empty, .finished {
  text-align: center;
  padding: 60px 20px;
}

.empty-icon, .finished-icon {
  font-size: 64px;
  display: block;
  margin-bottom: 16px;
}

.empty-title, .finished-title {
  font-size: 22px;
  font-weight: 800;
  color: var(--color-text);
  margin: 0 0 8px;
}

.empty-desc {
  font-size: 14px;
  color: var(--color-text-secondary);
  margin: 0 0 24px;
}

.finished-stats {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 12px;
  margin-bottom: 32px;
}

.fs-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  padding: 16px 8px;
  background: #F3F4F6;
  border-radius: 14px;
}

.fs-num {
  font-size: 24px;
  font-weight: 900;
  color: var(--color-primary);
}

.fs-label {
  font-size: 12px;
  color: var(--color-text-secondary);
}

.back-btn-primary {
  padding: 12px 32px;
  background: var(--color-primary);
  color: #fff;
  border: none;
  border-radius: 12px;
  font-size: 15px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s;
}

.back-btn-primary:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.1);
}

/* Explanation after answering */
.explanation {
  margin-top: 20px;
  padding: 18px 20px;
  background: #F9FAFB;
  border-radius: 14px;
  border: 1px solid #E5E7EB;
  animation: fadeInUp 0.3s ease;
}

.explanation-header {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 10px;
  flex-wrap: wrap;
}

.explanation-label {
  font-size: 14px;
  font-weight: 700;
}

.explanation-word {
  font-size: 15px;
  font-weight: 700;
  color: var(--color-text);
}

.example-row {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 4px;
}

.example-label {
  font-weight: 600;
  color: var(--color-text);
  font-size: 12px;
}

.example-play {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border: none;
  background: rgba(59, 130, 246, 0.1);
  color: #3B82F6;
  border-radius: 50%;
  cursor: pointer;
  padding: 0;
  transition: all 0.15s ease;
}

.example-play:hover {
  background: rgba(59, 130, 246, 0.2);
  transform: scale(1.1);
}

.example-text {
  font-size: 14px;
  color: #374151;
  line-height: 1.6;
  margin-bottom: 4px;
}

.example-toggle {
  display: inline-block;
  font-size: 12px;
  color: #9CA3AF;
  background: none;
  border: none;
  cursor: pointer;
  padding: 2px 0;
  transition: color 0.15s ease;
}

.example-toggle:hover {
  color: #3B82F6;
}

.example-trans {
  font-size: 13px;
  color: #6B7280;
  margin-top: 4px;
  padding-top: 4px;
  border-top: 1px dashed #E5E7EB;
  line-height: 1.5;
}

/* Next button */
.next-row {
  text-align: center;
  margin-top: 20px;
}

.next-btn {
  height: 44px;
  padding: 0 32px;
  font-size: 15px;
  font-weight: 700;
  color: #fff;
  background: var(--color-primary);
  border: none;
  border-radius: 10px;
  cursor: pointer;
  transition: all 0.15s ease;
}

.next-btn:hover {
  opacity: 0.9;
  transform: translateY(-1px);
}

@media (max-width: 768px) {
  .quiz-page {
    padding: 20px 16px;
  }
  .q-word {
    font-size: 28px;
  }
  .options-grid {
    grid-template-columns: 1fr;
  }
  .finished-stats {
    grid-template-columns: repeat(2, 1fr);
  }
}
</style>
