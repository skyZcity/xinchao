<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getDueCards, submitReview } from '@/api/learn'
import type { ReviewCard } from '@/api/learn'
import { playAudio } from '@/utils/audio'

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

const currentCard = computed(() => cards.value[currentIdx.value] || null)
const progress = computed(() => cards.value.length ? `${currentIdx.value + 1} / ${cards.value.length}` : '')

function flipCard() {
  isFlipped.value = !isFlipped.value
}

function play() {
  if (currentCard.value) {
    playAudio(currentCard.value.front_text, lang.value)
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
  } else {
    finished.value = true
  }
}

function goBack() {
  router.push({ path: '/learn/flashcards', query: { lang: lang.value } })
}

async function loadCards() {
  loading.value = true
  try {
    cards.value = await getDueCards(deckId, 20)
  } catch { cards.value = [] }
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
      <span class="progress-text">{{ progress }}</span>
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
    <div v-else-if="cards.length === 0" class="empty">
      <div class="empty-icon">✅</div>
      <h2 class="empty-title">没有待复习的卡片</h2>
      <p class="empty-desc">所有卡片的复习都已完成，明天再来吧！</p>
      <button class="back-btn-primary" @click="goBack">返回卡组列表</button>
    </div>

    <!-- Review session -->
    <div v-else class="review-body">
      <div class="card-container" @click="flipCard">
        <div class="flashcard" :class="{ flipped: isFlipped }">
          <div class="card-front">
            <div class="card-text">{{ currentCard?.front_text }}</div>
            <div v-if="currentCard?.pronunciation" class="card-pronunciation">{{ currentCard.pronunciation }}</div>
            <button class="play-btn" @click.stop="play">🔊</button>
            <div class="flip-hint">👆 点击翻转</div>
          </div>
          <div class="card-back">
            <div class="back-label">答案</div>
            <div class="back-text">{{ currentCard?.back_text }}</div>
            <div v-if="currentCard?.example_sentence" class="back-example">
              例句：{{ currentCard.example_sentence }}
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
