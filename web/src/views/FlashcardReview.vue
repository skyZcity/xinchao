<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getDueCards, submitReview, listCards, resetFlashcardProgress } from '@/api/learn'
import type { ReviewCard, StudyCard } from '@/api/learn'
import { playAudio } from '@/utils/audio'

/** Convert furigana notation 漢{かん} into <ruby>漢<rt>かん</rt></ruby>. */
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
const deckTitle = ref((route.query.title as string) || '单词卡')
const lang = ref((route.query.lang as string) || 'vi')

const cards = ref<ReviewCard[]>([])
const currentIdx = ref(0)
const isFlipped = ref(false)
const loading = ref(true)
const finished = ref(false)
const sessionReviewed = ref(0)
const sessionCorrect = ref(0)
const showExampleTrans = ref(false)

// Browse-all fallback: when no cards are due, fall back to browsing all cards in the deck.
const browseMode = ref(false)
const browseCards = ref<StudyCard[]>([])
const browseIdx = ref(0)
const browseFlipped = ref(false)
const resetting = ref(false)

const currentCard = computed(() => cards.value[currentIdx.value] || null)
const progress = computed(() => cards.value.length ? `${currentIdx.value + 1} / ${cards.value.length}` : '')
const browseCurrent = computed(() => browseCards.value[browseIdx.value] || null)
const browseProgress = computed(() =>
  browseCards.value.length ? `${browseIdx.value + 1} / ${browseCards.value.length}` : ''
)

function flipCard() {
  isFlipped.value = !isFlipped.value
}

function play() {
  if (currentCard.value) {
    playAudio(currentCard.value.front_text, lang.value as 'vi' | 'ja' | 'en' | 'zh')
  }
}

function playExample() {
  const card = currentCard.value
  if (card?.example_sentence) {
    playAudio(card.example_sentence, lang.value as 'vi' | 'ja' | 'en' | 'zh')
  }
}

function playChinese() {
  const card = currentCard.value
  if (card?.back_text) {
    playAudio(card.back_text, 'zh')
  }
}

async function rateQuality(q: number) {
  if (!currentCard.value) return
  sessionReviewed.value++
  if (q >= 3) sessionCorrect.value++

  try {
    await submitReview(currentCard.value.id, deckId, q)
  } catch { /* continue */ }

  if (currentIdx.value < cards.value.length - 1) {
    currentIdx.value++
    isFlipped.value = false
    showExampleTrans.value = false
  } else {
    finished.value = true
  }
}

function goBack() {
  router.push({ path: '/learn/flashcards', query: { lang: lang.value } })
}

function goQuiz() {
  router.push({ path: '/learn/flashcards/quiz', query: { deck_id: deckId, title: deckTitle.value, lang: lang.value } })
}

async function loadCards() {
  loading.value = true
  try {
    cards.value = await getDueCards(deckId, 20)
  } catch { cards.value = [] }
  loading.value = false
}

async function loadAllCards() {
  loading.value = true
  browseMode.value = true
  try {
    browseCards.value = await listCards(deckId)
    browseIdx.value = 0
    browseFlipped.value = false
  } catch { browseCards.value = [] }
  loading.value = false
}

async function resetProgress() {
  resetting.value = true
  try {
    await resetFlashcardProgress()
    // Reset local SRS state by reloading due cards (now all will be due again)
    cards.value = await getDueCards(deckId, 20)
    browseMode.value = false
    currentIdx.value = 0
    isFlipped.value = false
    finished.value = false
    sessionReviewed.value = 0
    sessionCorrect.value = 0
  } catch { /* ignore */ }
  resetting.value = false
}

function browseNext() {
  if (browseIdx.value < browseCards.value.length - 1) {
    browseIdx.value++
    browseFlipped.value = false
  } else {
    finished.value = true
  }
}

function browsePrev() {
  if (browseIdx.value > 0) {
    browseIdx.value--
    browseFlipped.value = false
  }
}

function exitBrowse() {
  browseMode.value = false
  browseCards.value = []
  loading.value = false
}

onMounted(loadCards)
</script>

<template>
  <div class="review-page">
    <!-- Header -->
    <div class="review-header">
      <button class="back-btn" @click="goBack">← 返回</button>
      <h1 class="deck-name">{{ deckTitle }}</h1>
      <div class="header-actions">
        <button class="quiz-btn" @click="goQuiz" title="测验模式">📝</button>
        <span class="progress-text">{{ progress }}</span>
      </div>
    </div>

    <div v-if="loading" class="loading">加载卡片中...</div>

    <!-- Finished -->
    <div v-else-if="finished" class="finished">
      <div class="finished-icon">🎉</div>
      <h2 class="finished-title">复习完成！</h2>
      <p class="finished-stats">已复习 {{ sessionReviewed }} 张卡片，正确 {{ sessionCorrect }} 张</p>
      <button class="back-btn-primary" @click="goBack">返回卡组列表</button>
    </div>

    <!-- No cards -->
    <div v-else-if="cards.length === 0 && !browseMode" class="empty">
      <div class="empty-icon">✅</div>
      <h2 class="empty-title">没有待复习的卡片</h2>
      <p class="empty-desc">所有卡片的复习都已完成！你可以浏览全部卡片，或重置进度重新开始。</p>
      <div class="empty-actions">
        <button class="action-btn primary" @click="loadAllCards">📖 浏览全部卡片</button>
        <button class="action-btn" @click="resetProgress" :disabled="resetting">
          {{ resetting ? '重置中…' : '🔄 重置进度' }}
        </button>
      </div>
      <button class="back-btn" @click="goBack" style="margin-top:8px">返回卡组列表</button>
    </div>

    <!-- Browse all cards mode -->
    <div v-else-if="browseMode && browseCards.length > 0" class="review-body">
      <div class="browse-bar">
        <span class="browse-label">浏览模式 · {{ browseProgress }}</span>
        <button class="back-btn" @click="exitBrowse">✕ 退出</button>
      </div>
      <div class="card-container" @click="browseFlipped = !browseFlipped">
        <div class="flashcard" :class="{ flipped: browseFlipped }">
          <div class="card-front">
            <div class="card-text">{{ browseCurrent?.front_text }}</div>
            <div v-if="browseCurrent?.ipa" class="card-ipa"><span class="ipa-label">IPA</span> {{ browseCurrent.ipa }}</div>
            <div v-if="browseCurrent?.furigana" class="card-furigana" v-html="furiganaHTML(browseCurrent.furigana)"></div>
            <div v-if="browseCurrent?.pronunciation" class="card-pronunciation">{{ browseCurrent.pronunciation }}</div>
            <button class="play-btn" @click.stop="play">🔊</button>
            <div class="flip-hint">👆 点击翻转</div>
          </div>
          <div class="card-back">
            <div class="back-label">释义</div>
            <div class="back-text">{{ browseCurrent?.back_text }}</div>
            <div v-if="browseCurrent?.pinyin" class="card-pinyin">
              <span class="pinyin-label">拼音</span> {{ browseCurrent.pinyin }}
              <button class="pinyin-play" @click.stop="playChinese" title="播放中文发音">
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
                  <polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/>
                  <path d="M19.07 4.93a10 10 0 0 1 0 14.14M15.54 8.46a5 5 0 0 1 0 7.07"/>
                </svg>
              </button>
            </div>
            <div v-if="browseCurrent?.example_sentence" class="back-example">
              <div class="example-row">
                <span class="example-label">例句</span>
                <button class="example-play" @click.stop="playExample" title="播放例句发音">
                  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
                    <polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/>
                    <path d="M19.07 4.93a10 10 0 0 1 0 14.14M15.54 8.46a5 5 0 0 1 0 7.07"/>
                  </svg>
                </button>
              </div>
              <div class="example-text">{{ browseCurrent.example_sentence }}</div>
            </div>
          </div>
        </div>
      </div>
      <div class="nav-section">
        <button class="nav-btn" :disabled="browseIdx === 0" @click="browsePrev">← 上一张</button>
        <span class="nav-progress">{{ browseIdx + 1 }} / {{ browseCards.length }}</span>
        <button class="nav-btn primary" @click="browseNext">
          {{ browseIdx === browseCards.length - 1 ? '完成 ✓' : '下一张 →' }}
        </button>
      </div>
    </div>

    <!-- Review session -->
    <div v-else class="review-body">
      <div class="card-container" @click="flipCard">
        <div class="flashcard" :class="{ flipped: isFlipped }">
          <div class="card-front">
            <div class="card-text">{{ currentCard?.front_text }}</div>
            <div v-if="currentCard?.ipa" class="card-ipa"><span class="ipa-label">IPA</span> {{ currentCard.ipa }}</div>
            <div v-if="currentCard?.furigana" class="card-furigana" v-html="furiganaHTML(currentCard.furigana)"></div>
            <div v-if="currentCard?.pronunciation" class="card-pronunciation">{{ currentCard.pronunciation }}</div>
            <button class="play-btn" @click.stop="play">🔊</button>
            <div class="flip-hint">👆 点击翻转</div>
          </div>
          <div class="card-back">
            <div class="back-label">答案</div>
            <div class="back-text">{{ currentCard?.back_text }}</div>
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
                <span class="example-label">例句</span>
                <button class="example-play" @click.stop="playExample" title="播放例句发音">
                  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
                    <polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/>
                    <path d="M19.07 4.93a10 10 0 0 1 0 14.14M15.54 8.46a5 5 0 0 1 0 7.07"/>
                  </svg>
                </button>
              </div>
              <div class="example-text">{{ currentCard.example_sentence }}</div>
              <button class="example-toggle" @click.stop="showExampleTrans = !showExampleTrans">
                {{ showExampleTrans ? '隐藏译文 ▲' : '显示译文 ▼' }}
              </button>
              <div v-if="showExampleTrans && currentCard.example_translation" class="example-trans">
                {{ currentCard.example_translation }}
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Quality buttons -->
      <div v-if="isFlipped" class="quality-section">
        <p class="quality-label">你记得如何？</p>
        <div class="quality-buttons">
          <button class="q-btn q-1" @click="rateQuality(1)">全忘了</button>
          <button class="q-btn q-2" @click="rateQuality(2)">很困难</button>
          <button class="q-btn q-3" @click="rateQuality(3)">一般</button>
          <button class="q-btn q-4" @click="rateQuality(4)">较熟练</button>
          <button class="q-btn q-5" @click="rateQuality(5)">完美</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.review-page {
  max-width: 600px;
  margin: 0 auto;
  padding: 40px 20px;
  animation: fadeInUp 0.6s ease;
}

@keyframes fadeInUp {
  from { opacity: 0; transform: translateY(20px); }
  to { opacity: 1; transform: translateY(0); }
}

.review-header {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 32px;
}

.back-btn {
  background: none;
  border: none;
  color: var(--color-primary);
  font-size: 14px;
  cursor: pointer;
}

.deck-name {
  flex: 1;
  font-size: 20px;
  font-weight: 700;
  color: var(--color-text);
  margin: 0;
  text-align: center;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.quiz-btn {
  background: none;
  border: none;
  font-size: 20px;
  cursor: pointer;
  transition: transform 0.2s;
}

.quiz-btn:hover {
  transform: scale(1.2);
}

.progress-text {
  font-size: 14px;
  color: var(--color-text-secondary);
}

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
  font-weight: 700;
  color: var(--color-text);
  margin: 0 0 8px;
}

.empty-desc, .finished-stats {
  font-size: 14px;
  color: var(--color-text-secondary);
  margin: 0 0 24px;
}

.empty-actions {
  display: flex;
  gap: 12px;
  justify-content: center;
  flex-wrap: wrap;
  margin-bottom: 8px;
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

.action-btn:hover:not(:disabled) {
  border-color: var(--color-primary);
  transform: translateY(-2px);
}

.action-btn.primary {
  background: var(--color-primary);
  color: #fff;
  border-color: var(--color-primary);
}

.action-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
  transform: none;
}

/* Browse bar */
.browse-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
  padding: 8px 16px;
  background: #F9FAFB;
  border-radius: 10px;
  border: 1px solid var(--color-border);
}

.browse-label {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-primary);
}

/* Nav section */
.nav-section {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 16px;
  margin-top: 16px;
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

.nav-btn:disabled { opacity: 0.4; cursor: not-allowed; }
.nav-btn.primary { background: var(--color-primary); color: #fff; border-color: var(--color-primary); }
.nav-btn.primary:hover:not(:disabled) { opacity: 0.9; }

.nav-progress {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-secondary);
  min-width: 60px;
  text-align: center;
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
}

/* Flashcard */
.card-container {
  perspective: 1000px;
  cursor: pointer;
  margin-bottom: 24px;
}

.flashcard {
  position: relative;
  width: 100%;
  min-height: 280px;
  transition: transform 0.6s;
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
  padding: 32px;
  text-align: center;
}

.card-front {
  background: linear-gradient(135deg, #FF6B45, #FF8A65);
  color: #fff;
  box-shadow: 0 8px 32px rgba(255, 107, 69, 0.3);
}

.card-back {
  background: #fff;
  border: 2px solid var(--color-border);
  transform: rotateY(180deg);
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
}

.card-text {
  font-size: 28px;
  font-weight: 800;
  margin-bottom: 8px;
}

.card-pronunciation {
  font-size: 16px;
  opacity: 0.8;
  margin-bottom: 12px;
}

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

.card-furigana {
  font-size: 22px;
  font-weight: 700;
  margin-bottom: 6px;
  line-height: 2;
}
ruby { ruby-position: over; }
rt { font-size: 0.45em; color: rgba(255,255,255,0.8); }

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
  margin-bottom: 12px;
}

.flip-hint {
  font-size: 13px;
  opacity: 0.7;
}

.back-label {
  font-size: 12px;
  color: var(--color-text-secondary);
  margin-bottom: 8px;
  text-transform: uppercase;
  letter-spacing: 2px;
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

/* Quality buttons */
.quality-section {
  text-align: center;
}

.quality-label {
  font-size: 14px;
  color: var(--color-text-secondary);
  margin-bottom: 12px;
}

.quality-buttons {
  display: flex;
  gap: 8px;
  justify-content: center;
  flex-wrap: wrap;
}

.q-btn {
  padding: 10px 16px;
  border: none;
  border-radius: 10px;
  color: #fff;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s;
  flex: 1;
  min-width: 60px;
}

.q-btn:hover {
  transform: translateY(-2px);
}

.q-1 { background: #DC2626; }
.q-2 { background: #F59E0B; }
.q-3 { background: #6D5CE7; }
.q-4 { background: #10B981; }
.q-5 { background: #22C55E; }

@media (max-width: 768px) {
  .review-page {
    padding: 20px 16px;
  }

  .card-text {
    font-size: 22px;
  }

  .q-btn {
    padding: 8px 10px;
    font-size: 12px;
  }
}
</style>
