<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { listDecks, listCards } from '@/api/learn'
import type { StudyCard } from '@/api/learn'
import { playAudio } from '@/utils/audio'
import { t } from '@/i18n/ui'

/**
 * Convert furigana notation like 漢{かん}字{じ} into HTML <ruby> tags.
 * Text immediately before {reading} becomes the <rb> base, {reading} becomes <rt>.
 * Plain text outside braces is emitted as-is.
 */
function furiganaHTML(text: string): string {
  if (!text) return ''
  const esc = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
  const parts: string[] = []
  let remaining = text
  // Match: optional plain text, then {reading}
  const re = /^([^{}]*?)\{([^}]+)\}/
  while (remaining) {
    const m = remaining.match(re)
    if (!m) {
      parts.push(esc(remaining))
      break
    }
    const [, base, reading] = m
    parts.push(`<ruby>${esc(base)}<rt>${esc(reading)}</rt></ruby>`)
    remaining = remaining.slice(m[0].length)
  }
  return parts.join('')
}

const route = useRoute()
const router = useRouter()
const deckId = Number(route.query.deck_id)
const deckTitle = ref((route.query.title as string) || '单词卡学习')
const lang = ref((route.query.lang as string) || 'ja')

const cards = ref<StudyCard[]>([])
const currentIdx = ref(0)
const isFlipped = ref(false)
const loading = ref(true)
const finished = ref(false)

const currentCard = computed(() => cards.value[currentIdx.value] || null)
const progress = computed(() =>
  cards.value.length ? `${currentIdx.value + 1} / ${cards.value.length}` : ''
)
const progressPercent = computed(() =>
  cards.value.length ? Math.round((currentIdx.value / cards.value.length) * 100) : 0
)
const showExampleTrans = ref(false)

function flipCard() {
  isFlipped.value = !isFlipped.value
}

function play() {
  if (currentCard.value) {
    playAudio(currentCard.value.front_text, lang.value as 'vi' | 'ja' | 'en')
  }
}

function playExample() {
  if (currentCard.value?.example_sentence) {
    playAudio(currentCard.value.example_sentence, lang.value as 'vi' | 'ja' | 'en')
  }
}

function playChinese() {
  if (currentCard.value?.back_text) {
    playAudio(currentCard.value.back_text, 'zh')
  }
}

function nextCard() {
  if (currentIdx.value < cards.value.length - 1) {
    currentIdx.value++
    isFlipped.value = false
    showExampleTrans.value = false
  } else {
    finished.value = true
  }
}

function prevCard() {
  if (currentIdx.value > 0) {
    currentIdx.value--
    isFlipped.value = false
    showExampleTrans.value = false
  }
}

function goBack() {
  router.push({ path: '/learn/flashcards', query: { lang: lang.value } })
}

function handleKey(e: KeyboardEvent) {
  if (e.key === 'ArrowRight' || e.key === ' ') {
    e.preventDefault()
    if (!finished.value && cards.value.length > 0) nextCard()
  } else if (e.key === 'ArrowLeft') {
    e.preventDefault()
    if (cards.value.length > 0) prevCard()
  } else if (e.key === 'ArrowUp' || e.key === 'ArrowDown') {
    e.preventDefault()
    flipCard()
  }
}

async function loadCards() {
  loading.value = true
  try {
    const decks = await listDecks(lang.value)
    const deck = decks.find(d => d.id === deckId)
    if (deck) deckTitle.value = deck.title
    cards.value = await listCards(deckId)
  } catch {
    cards.value = []
  }
  loading.value = false
}

onMounted(() => {
  loadCards()
  window.addEventListener('keydown', handleKey)
})
onUnmounted(() => window.removeEventListener('keydown', handleKey))
</script>

<template>
  <div class="study-page">
    <!-- Header -->
    <div class="study-header">
      <button class="back-btn" @click="goBack">← {{ t('alphabet.backDecks') }}</button>
      <h1 class="deck-name">{{ deckTitle }}</h1>
      <span class="progress-text">{{ progress }}</span>
    </div>

    <!-- Progress bar -->
    <div class="top-progress">
      <div class="top-progress-fill" :style="{ width: progressPercent + '%' }"></div>
    </div>

    <div v-if="loading" class="loading">{{ t('alphabet.loading') }}</div>

    <!-- Finished -->
    <div v-else-if="finished" class="finished">
      <div class="finished-icon">🎉</div>
      <h2 class="finished-title">{{ t('alphabet.finishedTitle') }}</h2>
      <p class="finished-stats">{{ t('alphabet.finishedStats', { count: cards.length }) }}</p>
      <div class="finished-actions">
        <button class="action-btn" @click="goBack">{{ t('alphabet.backDecks') }}</button>
        <button class="action-btn primary" @click="currentIdx = 0; finished = false; isFlipped = false">
          {{ t('alphabet.playAgain') }}
        </button>
      </div>
    </div>

    <!-- No cards -->
    <div v-else-if="cards.length === 0" class="empty">
      <div class="empty-icon">📭</div>
      <h2 class="empty-title">{{ t('alphabet.noCards') }}</h2>
      <p class="empty-desc">
        {{ t('alphabet.noCardsDesc') }}
      </p>
      <button class="action-btn" @click="goBack">{{ t('alphabet.backDecks') }}</button>
    </div>

    <!-- Study session -->
    <div v-else class="study-body">
        <transition name="card-slide" mode="out-in">
        <div :key="currentIdx" class="card-container" @click="flipCard">
          <div class="flashcard" :class="{ flipped: isFlipped }">
            <div class="card-front">
              <div class="card-text">{{ currentCard?.front_text }}</div>
              <!-- IPA phonetic notation (vi/en) -->
              <div v-if="currentCard?.ipa" class="card-ipa">
                <span class="ipa-label">IPA</span> {{ currentCard.ipa }}
              </div>
              <!-- Furigana reading (ja) -->
              <div v-if="currentCard?.furigana" class="card-furigana" v-html="furiganaHTML(currentCard.furigana)"></div>
              <div v-if="currentCard?.pronunciation" class="card-pronunciation">
                {{ currentCard.pronunciation }}
              </div>
              <button class="play-btn" @click.stop="play">🔊</button>
              <div class="flip-hint">{{ t('alphabet.cardFlip') }}</div>
            </div>
            <div class="card-back">
              <div class="back-label">{{ t('alphabet.backLabel') }}</div>
              <div class="back-text">{{ currentCard?.back_text }}</div>
              <!-- Pinyin for Chinese -->
              <div v-if="currentCard?.pinyin" class="card-pinyin">
                <span class="pinyin-label">拼音</span> {{ currentCard.pinyin }}
                <button class="pinyin-play" @click.stop="playChinese" title="播放中文发音">
                  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
                    <polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/>
                    <path d="M19.07 4.93a10 10 0 0 1 0 14.14M15.54 8.46a5 5 0 0 1 0 7.07"/>
                  </svg>
                </button>
              </div>
              <div v-if="currentCard?.example_sentence" class="back-example">
                <div class="example-row">
                  <span class="example-label">{{ t('alphabet.exampleLabel') }}</span>
                  <button class="example-play" @click.stop="playExample" :title="t('play.voice')">
                    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
                      <polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/>
                      <path d="M19.07 4.93a10 10 0 0 1 0 14.14M15.54 8.46a5 5 0 0 1 0 7.07"/>
                    </svg>
                  </button>
                </div>
                <div class="example-text">{{ currentCard.example_sentence }}</div>
                <button class="example-toggle" @click.stop="showExampleTrans = !showExampleTrans">
                  {{ showExampleTrans ? t('alphabet.hideTrans') : t('alphabet.showTrans') }}
                </button>
                <div v-if="showExampleTrans && currentCard.example_translation" class="example-trans">
                  {{ currentCard.example_translation }}
                </div>
              </div>
            </div>
          </div>
        </div>
        </transition>

        <!-- Navigation -->
        <div class="nav-section">
          <button
            class="nav-btn"
            :disabled="currentIdx === 0"
            @click="prevCard"
          >
            {{ t('alphabet.prev') }}
          </button>
          <span class="nav-progress">{{ currentIdx + 1 }} / {{ cards.length }}</span>
          <button
            class="nav-btn primary"
            @click="nextCard"
          >
            {{ currentIdx === cards.length - 1 ? t('alphabet.done') : t('alphabet.next') }}
          </button>
        </div>

        <!-- Quick info -->
        <div class="quick-info">
          <button class="info-btn" @click="play">
            {{ t('alphabet.listen') }}
          </button>
          <span class="info-hint">{{ t('alphabet.keyboardHint') }}</span>
        </div>
    </div>
  </div>
</template>

<style scoped>
/* Card slide transition — smooth horizontal slide when advancing cards */
.card-slide-enter-active {
  animation: slideInRight 0.35s ease;
}
.card-slide-leave-active {
  animation: slideOutLeft 0.25s ease;
}
@keyframes slideInRight {
  from { opacity: 0; transform: translateX(30px); }
  to   { opacity: 1; transform: translateX(0); }
}
@keyframes slideOutLeft {
  from { opacity: 1; transform: translateX(0); }
  to   { opacity: 0; transform: translateX(-30px); }
}

.study-page {
  max-width: 640px;
  margin: 0 auto;
  padding: 40px 20px 80px;
  min-height: 100vh;
  animation: fadeInUp 0.6s ease;
}

@keyframes fadeInUp {
  from { opacity: 0; transform: translateY(20px); }
  to { opacity: 1; transform: translateY(0); }
}

/* Header */
.study-header {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 16px;
}

.back-btn {
  background: none;
  border: none;
  color: var(--color-primary);
  font-size: 14px;
  cursor: pointer;
  font-weight: 600;
}

.deck-name {
  flex: 1;
  font-size: 18px;
  font-weight: 800;
  color: var(--color-text);
  margin: 0;
  text-align: center;
}

.progress-text {
  font-size: 14px;
  color: var(--color-text-secondary);
  font-weight: 600;
}

/* Top progress bar */
.top-progress {
  height: 4px;
  background: #E5E7EB;
  border-radius: 2px;
  margin-bottom: 32px;
  overflow: hidden;
}

.top-progress-fill {
  height: 100%;
  background: linear-gradient(90deg, #3B82F6, #60A5FA);
  border-radius: 2px;
  transition: width 0.4s ease;
}

/* Card */
.card-container {
  perspective: 1000px;
  cursor: pointer;
  margin-bottom: 24px;
  user-select: none;
}

.flashcard {
  position: relative;
  width: 100%;
  min-height: 300px;
  transition: transform 0.5s;
  transform-style: preserve-3d;
}

.flashcard.flipped {
  transform: rotateY(180deg);
}

.card-front, .card-back {
  position: absolute;
  inset: 0;
  backface-visibility: hidden;
  border-radius: 20px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 32px 24px;
  text-align: center;
}

.card-front {
  background: linear-gradient(135deg, #3B82F6, #60A5FA);
  color: #fff;
  box-shadow: 0 8px 32px rgba(59, 130, 246, 0.3);
}

.card-back {
  background: #fff;
  border: 2px solid var(--color-border);
  transform: rotateY(180deg);
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.08);
}

.card-text {
  font-size: 30px;
  font-weight: 900;
  margin-bottom: 8px;
}

.card-pronunciation {
  font-size: 15px;
  opacity: 0.8;
  margin-bottom: 4px;
  font-family: monospace;
}

/* IPA phonetic notation */
.card-ipa {
  font-size: 14px;
  color: rgba(255,255,255,0.75);
  font-family: 'Lucida Sans Unicode', 'Arial Unicode MS', sans-serif;
  margin-bottom: 2px;
}
.ipa-label {
  display: inline-block;
  font-size: 10px;
  font-weight: 700;
  background: rgba(255,255,255,0.15);
  padding: 1px 6px;
  border-radius: 4px;
  margin-right: 4px;
  letter-spacing: 0.5px;
}

/* Furigana / ruby */
.card-furigana {
  font-size: 22px;
  font-weight: 700;
  margin-bottom: 6px;
  line-height: 2;
}
ruby {
  ruby-position: over;
}
rt {
  font-size: 0.45em;
  color: rgba(255,255,255,0.8);
}

/* Pinyin for Chinese back text */
.card-pinyin {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 6px;
  font-size: 14px;
  color: #6B7280;
}
.pinyin-label {
  display: inline-block;
  font-size: 10px;
  font-weight: 700;
  background: #F3F4F6;
  color: #6B7280;
  padding: 1px 6px;
  border-radius: 4px;
  letter-spacing: 0.5px;
  flex-shrink: 0;
}
.pinyin-play {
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
  flex-shrink: 0;
}
.pinyin-play:hover {
  background: rgba(59, 130, 246, 0.2);
  transform: scale(1.1);
}

.play-btn {
  background: rgba(255, 255, 255, 0.2);
  border: none;
  border-radius: 50%;
  width: 48px;
  height: 48px;
  font-size: 22px;
  cursor: pointer;
  margin-bottom: 16px;
  transition: all 0.2s;
}

.play-btn:hover {
  background: rgba(255, 255, 255, 0.35);
  transform: scale(1.1);
}

.flip-hint {
  font-size: 13px;
  opacity: 0.6;
}

.back-label {
  font-size: 12px;
  color: var(--color-text-secondary);
  margin-bottom: 8px;
  text-transform: uppercase;
  letter-spacing: 2px;
  font-weight: 600;
}

.back-text {
  font-size: 26px;
  font-weight: 800;
  color: var(--color-text);
  margin-bottom: 12px;
}

.back-example {
  font-size: 14px;
  color: var(--color-text-secondary);
  padding: 10px 16px;
  background: #F9FAFB;
  border-radius: 10px;
  margin-top: 4px;
  line-height: 1.6;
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

/* Nav section */
.nav-section {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 16px;
  margin-bottom: 16px;
}

.nav-btn {
  padding: 10px 24px;
  border: 2px solid var(--color-border);
  border-radius: 12px;
  background: #fff;
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text);
  cursor: pointer;
  transition: all 0.2s;
}

.nav-btn:hover:not(:disabled) {
  border-color: var(--color-primary);
  color: var(--color-primary);
}

.nav-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.nav-btn.primary {
  background: var(--color-primary);
  color: #fff;
  border-color: var(--color-primary);
}

.nav-btn.primary:hover:not(:disabled) {
  opacity: 0.9;
  color: #fff;
}

.nav-progress {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-secondary);
  min-width: 60px;
  text-align: center;
}

/* Quick info */
.quick-info {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 16px;
  flex-wrap: wrap;
}

.info-btn {
  padding: 8px 16px;
  border: 1px solid var(--color-border);
  border-radius: 8px;
  background: #fff;
  font-size: 13px;
  cursor: pointer;
  transition: all 0.2s;
  color: var(--color-text);
}

.info-btn:hover {
  border-color: var(--color-primary);
}

.info-hint {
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

.empty-desc, .finished-stats {
  font-size: 14px;
  color: var(--color-text-secondary);
  margin: 0 0 24px;
  line-height: 1.6;
}

.finished-actions {
  display: flex;
  gap: 12px;
  justify-content: center;
  flex-wrap: wrap;
}

.action-btn {
  padding: 12px 28px;
  border: 2px solid var(--color-border);
  border-radius: 12px;
  background: #fff;
  font-size: 15px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s;
  color: var(--color-text);
}

.action-btn:hover {
  border-color: var(--color-primary);
  transform: translateY(-2px);
}

.action-btn.primary {
  background: var(--color-primary);
  color: #fff;
  border-color: var(--color-primary);
}

.action-btn.primary:hover {
  opacity: 0.9;
  color: #fff;
}

@media (max-width: 768px) {
  .study-page {
    padding: 20px 16px;
  }
  .card-text {
    font-size: 24px;
  }
  .back-text {
    font-size: 20px;
  }
  .nav-section {
    gap: 8px;
  }
  .nav-btn {
    padding: 8px 16px;
    font-size: 13px;
  }
}
</style>
