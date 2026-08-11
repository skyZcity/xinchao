<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getAlphabet, getTones, getKana } from '@/api/learn'
import type { Category, Letter, Tone } from '@/api/learn'
import { playAudio } from '@/utils/audio'
import { t } from '@/i18n/ui'

const route = useRoute()
const router = useRouter()
const lang = ref((route.query.lang as string) || 'vi')
const categories = ref<Category[]>([])
const loading = ref(true)
const activeTab = ref('')
const kanaScript = ref<'hiragana' | 'katakana'>('hiragana')

// Quiz mode
const quizMode = ref(false)
const quizQuestion = ref<Letter | null>(null)
const quizOptions = ref<Letter[]>([])
const quizScore = ref(0)
const quizTotal = ref(0)
const quizLastCorrect = ref<boolean | null>(null)
const quizShowAnswer = ref(false)

const tabs = computed(() => {
  if (lang.value === 'ja') {
    return [
      { key: 'hiragana', label: '平假名' },
      { key: 'katakana', label: '片假名' },
    ]
  }
  return categories.value.map(c => ({ key: c.key, label: c.name }))
})

const currentItems = computed(() => {
  if (lang.value === 'ja') {
    const cat = categories.value.find(c => c.key === kanaScript.value)
    return (cat?.items || []) as Letter[]
  }
  const cat = categories.value.find(c => c.key === activeTab.value)
  return (cat?.items || []) as Letter[]
})

const allKanaItems = computed(() => {
  if (lang.value === 'ja') {
    return categories.value.flatMap(c => c.items as Letter[])
  }
  return currentItems.value
})

function isLetter(item: any): item is Letter {
  return 'char' in item && 'romanization' in item
}

function play(item: Letter | Tone) {
  const text = isLetter(item) ? item.char : item.example_word
  playAudio(text, lang.value as 'vi' | 'ja' | 'en')
}

function toggleQuiz() {
  quizMode.value = !quizMode.value
  if (quizMode.value) {
    generateQuestion()
  }
}

function shuffle<T>(arr: T[]): T[] {
  const a = [...arr]
  for (let i = a.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1))
    ;[a[i], a[j]] = [a[j], a[i]]
  }
  return a
}

function generateQuestion() {
  const items = lang.value === 'ja' ? allKanaItems.value : currentItems.value
  if (items.length < 4) return
  const shuffled = shuffle(items)
  quizQuestion.value = shuffled[0]
  quizOptions.value = shuffle(shuffled.slice(0, 4))
  quizShowAnswer.value = false
  quizLastCorrect.value = null
}

function selectAnswer(item: Letter) {
  if (quizShowAnswer.value || !quizQuestion.value) return
  quizShowAnswer.value = true
  quizTotal.value++
  if (item.char === quizQuestion.value.char) {
    quizScore.value++
    quizLastCorrect.value = true
  } else {
    quizLastCorrect.value = false
  }
  setTimeout(() => generateQuestion(), 800)
}

async function loadData() {
  loading.value = true
  categories.value = []
  try {
    if (lang.value === 'ja') {
      const [h, k] = await Promise.all([
        getKana('ja', 'hiragana'),
        getKana('ja', 'katakana'),
      ])
      categories.value = [h, k]
      activeTab.value = 'hiragana'
    } else {
      const alpha = await getAlphabet(lang.value)
      categories.value = [alpha]
      activeTab.value = alpha.key
      if (lang.value === 'vi') {
        try {
          const tones = await getTones('vi')
          categories.value.push(tones)
        } catch { /* no tones */ }
      }
    }
  } catch { /* ignore */ }
  loading.value = false
}

function switchTab(key: string) {
  activeTab.value = key
  if (key === 'hiragana' || key === 'katakana') {
    kanaScript.value = key
  }
}

onMounted(loadData)
</script>

<template>
  <div class="alphabet-page">
    <div class="page-header">
      <button class="back-btn" @click="router.push({ path: '/learn', query: { lang: lang } })">← 返回学习中心</button>
      <h1 class="page-title">
        {{ lang === 'vi' ? t('alphabet.viTitle') : lang === 'ja' ? t('alphabet.jaTitle') : t('alphabet.enTitle') }}
      </h1>
      <p class="page-desc">{{ t('alphabet.desc') }}</p>
    </div>

    <!-- Language switcher -->
    <div class="lang-tabs">
      <button
        v-for="l in [{code:'vi',label:t('alphabet.vi')},{code:'ja',label:t('alphabet.ja')},{code:'en',label:t('alphabet.en')}]"
        :key="l.code"
        class="lang-tab"
        :class="{ active: lang === l.code }"
        @click="lang = l.code; loadData()"
      >
        {{ l.label }}
      </button>
    </div>

    <!-- Category tabs -->
    <div v-if="tabs.length > 1" class="category-tabs">
      <button
        v-for="tab in tabs"
        :key="tab.key"
        class="cat-tab"
        :class="{ active: activeTab === tab.key }"
        @click="switchTab(tab.key)"
      >
        {{ tab.label }}
      </button>
    </div>

    <!-- Quiz toggle (Japanese only) -->
    <div v-if="lang === 'ja'" class="quiz-toggle-row">
      <button class="quiz-toggle-btn" :class="{ active: quizMode }" @click="toggleQuiz">
        <span class="quiz-toggle-icon">{{ quizMode ? '📝' : '🎯' }}</span>
        <span>{{ quizMode ? t('alphabet.quizExit') : t('alphabet.quiz') }}</span>
        <span v-if="quizMode" class="quiz-score">{{ quizScore }}/{{ quizTotal }}</span>
      </button>
      <button class="quiz-toggle-btn game-btn" @click="$router.push('/learn/kana-match')">
        <span class="quiz-toggle-icon">🎴</span>
        <span>{{ t('alphabet.game') }}</span>
      </button>
    </div>

    <div v-if="loading" class="loading">{{ t('alphabet.loading') }}</div>

    <template v-else>
      <!-- Quiz mode overlay -->
      <div v-if="quizMode && quizQuestion" class="quiz-panel">
        <div class="quiz-question">
          <span class="quiz-question-label">{{ t('alphabet.quizLabel') }}</span>
          <div class="quiz-romaji">{{ quizQuestion.romanization }}</div>
        </div>
        <div class="quiz-options">
          <button
            v-for="opt in quizOptions"
            :key="opt.char"
            class="quiz-option"
            :class="{
              correct: quizShowAnswer && opt.char === quizQuestion.char,
              wrong: quizShowAnswer && opt.char !== quizQuestion.char && quizLastCorrect === false,
            }"
            @click="selectAnswer(opt)"
          >
            {{ opt.char }}
          </button>
        </div>
        <div v-if="quizShowAnswer" class="quiz-feedback" :class="{ correct: quizLastCorrect, wrong: !quizLastCorrect }">
          {{ quizLastCorrect ? t('alphabet.quizCorrect') : t('alphabet.quizWrong', { char: quizQuestion.char }) }}
        </div>
      </div>

      <!-- Letter grid — cross-fades when category tab changes -->
      <transition name="content-fade" mode="out-in">
      <div :key="lang === 'ja' ? kanaScript : activeTab" class="letter-grid">
        <div
          v-for="item in currentItems"
          :key="item.char"
          class="letter-card"
          @click="play(item)"
        >
          <div class="letter-char">{{ isLetter(item) ? item.char : '' }}</div>
          <div class="letter-roman">{{ isLetter(item) ? item.romanization : '' }}</div>
          <div class="letter-ipa">{{ isLetter(item) ? item.ipa : '' }}</div>
          <div class="letter-play">🔊</div>
        </div>
      </div>
      </transition>

      <!-- Tone section (Vietnamese) -->
      <div v-if="lang === 'vi' && categories.length > 1" class="tones-section">
        <h2 class="section-title">{{ t('alphabet.tonesTitle') }}</h2>
        <div class="tone-grid">
          <div
            v-for="tone in (categories[1]?.items || [])"
            :key="(tone as Tone).number"
            class="tone-card"
            @click="play(tone)"
          >
            <div class="tone-num">{{ t('alphabet.toneNum', { num: (tone as Tone).number }) }}</div>
            <div class="tone-name">{{ (tone as Tone).name }}</div>
            <div class="tone-diacritic">{{ (tone as Tone).diacritic }}</div>
            <div class="tone-desc">{{ (tone as Tone).description }}</div>
            <div class="tone-example">
              <span class="tone-word">{{ (tone as Tone).example_word }}</span>
              <span class="tone-ipa">{{ (tone as Tone).example_ipa }}</span>
            </div>
            <div class="tone-play">🔊</div>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<style scoped>
.alphabet-page {
  max-width: 900px;
  margin: 0 auto;
  padding: 40px 20px;
  animation: fadeInUp 0.6s ease;
}

@keyframes fadeInUp {
  from { opacity: 0; transform: translateY(20px); }
  to { opacity: 1; transform: translateY(0); }
}

.page-header {
  text-align: center;
  margin-bottom: 24px;
}
.back-btn {
  background: none;
  border: none;
  color: var(--color-primary);
  font-size: 14px;
  cursor: pointer;
  font-weight: 600;
  padding: 0;
  margin-bottom: 12px;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  transition: opacity 0.2s;
}
.back-btn:hover {
  opacity: 0.75;
}

.page-title {
  font-size: 28px;
  font-weight: 800;
  color: var(--color-text);
  margin: 0 0 8px;
}

.page-desc {
  font-size: 14px;
  color: var(--color-text-secondary);
  margin: 0;
}

.lang-tabs, .category-tabs {
  display: flex;
  gap: 8px;
  justify-content: center;
  margin-bottom: 24px;
  flex-wrap: wrap;
}

.lang-tab, .cat-tab {
  padding: 8px 20px;
  border: 2px solid var(--color-border);
  border-radius: 10px;
  background: #fff;
  cursor: pointer;
  font-size: 14px;
  transition: all 0.2s;
}

.lang-tab.active, .cat-tab.active {
  border-color: var(--color-primary);
  background: rgba(16, 185, 129, 0.08);
  color: var(--color-primary);
  font-weight: 600;
}

.loading {
  text-align: center;
  padding: 40px;
  color: var(--color-text-secondary);
}

/* Quiz toggle */
.quiz-toggle-row {
  display: flex;
  justify-content: center;
  margin-bottom: 20px;
}

.quiz-toggle-btn {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 24px;
  border: 2px solid var(--color-border);
  border-radius: 9999px;
  background: #fff;
  cursor: pointer;
  font-size: 14px;
  font-weight: 600;
  color: #475569;
  transition: all 0.2s;
}

.quiz-toggle-btn:hover {
  border-color: var(--color-primary);
  color: var(--color-primary);
}

.quiz-toggle-btn.active {
  border-color: #F59E0B;
  background: rgba(245, 158, 11, 0.08);
  color: #F59E0B;
}

.quiz-toggle-btn.game-btn {
  border-color: #EC4899;
  color: #EC4899;
}

.quiz-toggle-btn.game-btn:hover {
  background: rgba(236, 72, 153, 0.08);
}

.quiz-toggle-icon {
  font-size: 18px;
}

.quiz-score {
  font-size: 12px;
  opacity: 0.7;
}

/* Quiz panel */
.quiz-panel {
  padding: 24px;
  background: linear-gradient(135deg, #FFF7ED, #FEF3C7);
  border-radius: 20px;
  border: 2px solid #FCD34D;
  margin-bottom: 32px;
  text-align: center;
  animation: fadeInUp 0.4s ease;
}

.quiz-question-label {
  font-size: 14px;
  color: #92400E;
  display: block;
  margin-bottom: 12px;
}

.quiz-romaji {
  font-size: 42px;
  font-weight: 900;
  color: #EA580C;
  letter-spacing: 2px;
  display: block;
  margin-bottom: 20px;
}

.quiz-options {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 12px;
  max-width: 400px;
  margin: 0 auto 16px;
}

.quiz-option {
  padding: 16px 8px;
  border: 2px solid var(--color-border);
  border-radius: 14px;
  background: #fff;
  cursor: pointer;
  font-size: 28px;
  font-weight: 800;
  color: #1E1915;
  transition: all 0.2s;
}

.quiz-option:hover {
  border-color: var(--color-primary);
  transform: translateY(-2px);
}

.quiz-option.correct {
  border-color: #10B981;
  background: rgba(16, 185, 129, 0.1);
  color: #10B981;
}

.quiz-option.wrong {
  border-color: #EF4444;
  background: rgba(239, 68, 68, 0.06);
  color: #EF4444;
  opacity: 0.6;
}

.quiz-feedback {
  font-size: 16px;
  font-weight: 700;
  padding: 8px 16px;
  border-radius: 10px;
  display: inline-block;
}

.quiz-feedback.correct {
  color: #10B981;
  background: rgba(16, 185, 129, 0.1);
}

.quiz-feedback.wrong {
  color: #EF4444;
  background: rgba(239, 68, 68, 0.06);
}

.letter-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(90px, 1fr));
  gap: 12px;
  margin-bottom: 40px;
}

.letter-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 16px 8px;
  background: #fff;
  border-radius: 14px;
  border: 1px solid var(--color-border);
  cursor: pointer;
  transition: all 0.2s;
  position: relative;
  animation: cardEntrance 0.3s ease both;
}
.letter-card:nth-child(1)  { animation-delay: 0ms; }
.letter-card:nth-child(2)  { animation-delay: 40ms; }
.letter-card:nth-child(3)  { animation-delay: 80ms; }
.letter-card:nth-child(4)  { animation-delay: 120ms; }
.letter-card:nth-child(5)  { animation-delay: 160ms; }
.letter-card:nth-child(6)  { animation-delay: 200ms; }
.letter-card:nth-child(7)  { animation-delay: 240ms; }
.letter-card:nth-child(8)  { animation-delay: 280ms; }
.letter-card:nth-child(9)  { animation-delay: 320ms; }
.letter-card:nth-child(10) { animation-delay: 360ms; }
.letter-card:nth-child(11) { animation-delay: 400ms; }
.letter-card:nth-child(12) { animation-delay: 440ms; }

@keyframes cardEntrance {
  from { opacity: 0; transform: scale(0.94); }
  to   { opacity: 1; transform: scale(1); }
}

.letter-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.1);
  border-color: var(--color-primary);
}

.letter-char {
  font-size: 28px;
  font-weight: 800;
  color: #FF6B45;
  line-height: 1.2;
}

.letter-roman {
  font-size: 12px;
  color: var(--color-text-secondary);
  margin-top: 4px;
}

.letter-ipa {
  font-size: 11px;
  color: #9CA3AF;
  font-family: monospace;
}

.letter-play {
  font-size: 14px;
  margin-top: 6px;
  opacity: 0.4;
}

.letter-card:hover .letter-play {
  opacity: 1;
}

.tones-section {
  margin-top: 20px;
}

.section-title {
  font-size: 20px;
  font-weight: 700;
  color: var(--color-text);
  text-align: center;
  margin-bottom: 20px;
}

.tone-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(160px, 1fr));
  gap: 14px;
}

.tone-card {
  padding: 16px;
  background: #fff;
  border-radius: 14px;
  border: 1px solid var(--color-border);
  cursor: pointer;
  transition: all 0.2s;
  text-align: center;
  position: relative;
}

.tone-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.1);
}

.tone-num {
  font-size: 12px;
  color: var(--color-primary);
  font-weight: 600;
}

.tone-name {
  font-size: 14px;
  font-weight: 700;
  color: var(--color-text);
  margin: 4px 0;
}

.tone-diacritic {
  font-size: 24px;
  margin: 4px 0;
}

.tone-desc {
  font-size: 12px;
  color: var(--color-text-secondary);
}

.tone-example {
  margin-top: 8px;
}

.tone-word {
  font-size: 18px;
  font-weight: 700;
  color: #FF6B45;
  margin-right: 6px;
}

.tone-ipa {
  font-size: 12px;
  color: #9CA3AF;
  font-family: monospace;
}

.tone-play {
  font-size: 14px;
  margin-top: 6px;
  opacity: 0.4;
}

.tone-card:hover .tone-play {
  opacity: 1;
}

@media (max-width: 768px) {
  .letter-grid {
    grid-template-columns: repeat(auto-fill, minmax(70px, 1fr));
    gap: 8px;
  }

  .letter-char {
    font-size: 22px;
  }

  .tone-grid {
    grid-template-columns: repeat(auto-fill, minmax(130px, 1fr));
  }
}
</style>
