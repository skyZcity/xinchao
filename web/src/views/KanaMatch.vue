<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()

// Kana pairs: hiragana <-> katakana
interface KanaPair {
  hira: { char: string; romanization: string }
  kata: { char: string; romanization: string }
  romaji: string
}

interface GameCard {
  pair: KanaPair
  side: 'hira' | 'kata'
  id: string
  flipped: boolean
  matched: boolean
}

const gamePairs = ref<KanaPair[]>([])
const cards = ref<GameCard[]>([])
const flippedCards = ref<GameCard[]>([])
const matchedCount = ref(0)
const moves = ref(0)
const timer = ref(0)
let timerInterval: number | null = null
const gameStarted = ref(false)
const gameFinished = ref(false)
const bestScore = ref<number | null>(null)

// Kana pair mapping (romaji -> {hira char, kata char})
const kanaPairsData: { romaji: string; hira: string; kata: string }[] = [
  // あ行
  { romaji: 'a', hira: 'あ', kata: 'ア' },
  { romaji: 'i', hira: 'い', kata: 'イ' },
  { romaji: 'u', hira: 'う', kata: 'ウ' },
  { romaji: 'e', hira: 'え', kata: 'エ' },
  { romaji: 'o', hira: 'お', kata: 'オ' },
  // か行
  { romaji: 'ka', hira: 'か', kata: 'カ' },
  { romaji: 'ki', hira: 'き', kata: 'キ' },
  { romaji: 'ku', hira: 'く', kata: 'ク' },
  { romaji: 'ke', hira: 'け', kata: 'ケ' },
  { romaji: 'ko', hira: 'こ', kata: 'コ' },
  // さ行
  { romaji: 'sa', hira: 'さ', kata: 'サ' },
  { romaji: 'shi', hira: 'し', kata: 'シ' },
  { romaji: 'su', hira: 'す', kata: 'ス' },
  { romaji: 'se', hira: 'せ', kata: 'セ' },
  { romaji: 'so', hira: 'そ', kata: 'ソ' },
  // た行
  { romaji: 'ta', hira: 'た', kata: 'タ' },
  { romaji: 'chi', hira: 'ち', kata: 'チ' },
  { romaji: 'tsu', hira: 'つ', kata: 'ツ' },
  { romaji: 'te', hira: 'て', kata: 'テ' },
  { romaji: 'to', hira: 'と', kata: 'ト' },
  // な行
  { romaji: 'na', hira: 'な', kata: 'ナ' },
  { romaji: 'ni', hira: 'に', kata: 'ニ' },
  { romaji: 'nu', hira: 'ぬ', kata: 'ヌ' },
  { romaji: 'ne', hira: 'ね', kata: 'ネ' },
  { romaji: 'no', hira: 'の', kata: 'ノ' },
  // は行
  { romaji: 'ha', hira: 'は', kata: 'ハ' },
  { romaji: 'hi', hira: 'ひ', kata: 'ヒ' },
  { romaji: 'fu', hira: 'ふ', kata: 'フ' },
  { romaji: 'he', hira: 'へ', kata: 'ヘ' },
  { romaji: 'ho', hira: 'ほ', kata: 'ホ' },
  // ま行
  { romaji: 'ma', hira: 'ま', kata: 'マ' },
  { romaji: 'mi', hira: 'み', kata: 'ミ' },
  { romaji: 'mu', hira: 'む', kata: 'ム' },
  { romaji: 'me', hira: 'め', kata: 'メ' },
  { romaji: 'mo', hira: 'も', kata: 'モ' },
  // や行
  { romaji: 'ya', hira: 'や', kata: 'ヤ' },
  { romaji: 'yu', hira: 'ゆ', kata: 'ユ' },
  { romaji: 'yo', hira: 'よ', kata: 'ヨ' },
  // ら行
  { romaji: 'ra', hira: 'ら', kata: 'ラ' },
  { romaji: 'ri', hira: 'り', kata: 'リ' },
  { romaji: 'ru', hira: 'る', kata: 'ル' },
  { romaji: 're', hira: 'れ', kata: 'レ' },
  { romaji: 'ro', hira: 'ろ', kata: 'ロ' },
  // わ行
  { romaji: 'wa', hira: 'わ', kata: 'ワ' },
  { romaji: 'wo', hira: 'を', kata: 'ヲ' },
  { romaji: 'n', hira: 'ん', kata: 'ン' },
]

function shuffle<T>(arr: T[]): T[] {
  const a = [...arr]
  for (let i = a.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1))
    ;[a[i], a[j]] = [a[j], a[i]]
  }
  return a
}

function initGame(pairCount: number) {
  const selected = shuffle(kanaPairsData).slice(0, pairCount)
  gamePairs.value = selected.map(s => ({
    hira: { char: s.hira, romanization: s.romaji },
    kata: { char: s.kata, romanization: s.romaji },
    romaji: s.romaji,
  }))

  const gameCards: GameCard[] = []
  for (const pair of gamePairs.value) {
    gameCards.push({ pair, side: 'hira', id: pair.romaji + '-h', flipped: false, matched: false })
    gameCards.push({ pair, side: 'kata', id: pair.romaji + '-k', flipped: false, matched: false })
  }
  cards.value = shuffle(gameCards)
  matchedCount.value = 0
  moves.value = 0
  timer.value = 0
  flippedCards.value = []
  gameFinished.value = false
  gameStarted.value = true
  startTimer()
}

function startTimer() {
  stopTimer()
  timerInterval = window.setInterval(() => { timer.value++ }, 1000)
}

function stopTimer() {
  if (timerInterval !== null) {
    clearInterval(timerInterval)
    timerInterval = null
  }
}

function formatTime(s: number): string {
  const m = Math.floor(s / 60)
  const sec = s % 60
  return `${m.toString().padStart(2, '0')}:${sec.toString().padStart(2, '0')}`
}

function flipCard(card: GameCard) {
  if (!gameStarted.value || gameFinished.value) return
  if (card.flipped || card.matched) return
  if (flippedCards.value.length >= 2) return
  if (flippedCards.value.some(c => c.id === card.id)) return

  card.flipped = true
  flippedCards.value.push(card)

  if (flippedCards.value.length === 2) {
    moves.value++
    const [a, b] = flippedCards.value
    if (a.pair.romaji === b.pair.romaji && a.side !== b.side) {
      // Match!
      a.matched = true
      b.matched = true
      matchedCount.value++
      flippedCards.value = []
      if (matchedCount.value === gamePairs.value.length) {
        gameFinished.value = true
        stopTimer()
        const saved = localStorage.getItem('kana-match-best')
        const best = saved ? parseInt(saved, 10) : Infinity
        if (moves.value < best) {
          bestScore.value = moves.value
          localStorage.setItem('kana-match-best', String(moves.value))
        }
      }
    } else {
      // No match - flip back after delay
      setTimeout(() => {
        a.flipped = false
        b.flipped = false
        flippedCards.value = []
      }, 800)
    }
  }
}

function goBack() {
  router.push({ path: '/learn/alphabet', query: { lang: 'ja' } })
}

onMounted(() => {
  const saved = localStorage.getItem('kana-match-best')
  if (saved) bestScore.value = parseInt(saved, 10)
})
</script>

<template>
  <div class="match-page">
    <div class="top-bar">
      <button class="back-btn" @click="goBack">← 返回</button>
      <h1 class="page-title">🎴 假名配对游戏</h1>
      <div class="top-stats">
        <span>👆 {{ moves }} 步</span>
        <span>⏱ {{ formatTime(timer) }}</span>
      </div>
    </div>

    <!-- Start screen -->
    <div v-if="!gameStarted" class="start-screen">
      <div class="start-icon">🧠</div>
      <h2 class="start-title">假名配对记忆游戏</h2>
      <p class="start-desc">翻转卡片，将平假名与对应的片假名配对！锻炼你的假名记忆能力。</p>
      <div class="start-buttons">
        <button class="start-btn" @click="initGame(6)">
          <span class="btn-label">入门</span>
          <span class="btn-sub">6 对 · 12 张</span>
        </button>
        <button class="start-btn" @click="initGame(10)">
          <span class="btn-label">标准</span>
          <span class="btn-sub">10 对 · 20 张</span>
        </button>
        <button class="start-btn" @click="initGame(15)">
          <span class="btn-label">挑战</span>
          <span class="btn-sub">15 对 · 30 张</span>
        </button>
      </div>
      <div v-if="bestScore !== null" class="best-score">🏆 最佳记录：{{ bestScore }} 步</div>
    </div>

    <!-- Game board -->
    <template v-else>
      <div class="progress-bar">
        <div class="progress-fill" :style="{ width: (matchedCount / gamePairs.length * 100) + '%' }"></div>
      </div>
      <div class="match-count">{{ matchedCount }} / {{ gamePairs.length }} 已配对</div>

      <div class="card-grid">
        <div
          v-for="card in cards"
          :key="card.id"
          class="match-card"
          :class="{
            flipped: card.flipped || card.matched,
            matched: card.matched,
          }"
          @click="flipCard(card)"
        >
          <div class="match-card-inner">
            <div class="match-card-front">
              <span class="card-logo">?</span>
            </div>
            <div class="match-card-back">
              <span class="card-kana">{{ card.pair[card.side === 'hira' ? 'hira' : 'kata'].char }}</span>
              <span class="card-side-label">{{ card.side === 'hira' ? '平假名' : '片假名' }}</span>
            </div>
          </div>
        </div>
      </div>
    </template>

    <!-- Finished overlay -->
    <Teleport to="body">
      <div v-if="gameFinished" class="finish-overlay">
        <div class="finish-panel">
          <div class="finish-icon">🎉</div>
          <h2 class="finish-title">恭喜完成！</h2>
          <div class="finish-stats">
            <div class="f-stat">
              <span class="f-num">{{ moves }}</span>
              <span class="f-label">步数</span>
            </div>
            <div class="f-stat">
              <span class="f-num">{{ formatTime(timer) }}</span>
              <span class="f-label">用时</span>
            </div>
            <div class="f-stat">
              <span class="f-num">{{ gamePairs.length }}</span>
              <span class="f-label">配对</span>
            </div>
          </div>
          <div v-if="bestScore === moves" class="best-badge">🏆 新纪录！</div>
          <div class="finish-buttons">
            <button class="f-btn" @click="initGame(gamePairs.length)">再来一局</button>
            <button class="f-btn secondary" @click="goBack">返回</button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<style scoped>
.match-page {
  max-width: 720px;
  margin: 0 auto;
  padding: 24px 16px 60px;
  min-height: 100vh;
}

.top-bar {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 20px;
}

.back-btn {
  background: none;
  border: none;
  color: var(--color-primary);
  font-size: 14px;
  cursor: pointer;
  font-weight: 600;
}

.page-title {
  flex: 1;
  font-size: 20px;
  font-weight: 800;
  color: var(--color-text);
  margin: 0;
  text-align: center;
}

.top-stats {
  display: flex;
  gap: 12px;
  font-size: 13px;
  color: var(--color-text-secondary);
  font-weight: 600;
}

/* Start screen */
.start-screen {
  text-align: center;
  padding: 60px 20px;
}

.start-icon {
  font-size: 72px;
  margin-bottom: 16px;
}

.start-title {
  font-size: 26px;
  font-weight: 900;
  color: var(--color-text);
  margin: 0 0 12px;
}

.start-desc {
  font-size: 15px;
  color: var(--color-text-secondary);
  margin: 0 0 36px;
  line-height: 1.6;
}

.start-buttons {
  display: flex;
  flex-direction: column;
  gap: 12px;
  max-width: 320px;
  margin: 0 auto;
}

.start-btn {
  padding: 16px 24px;
  border: 2px solid var(--color-border);
  border-radius: 16px;
  background: #fff;
  cursor: pointer;
  transition: all 0.2s;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
}

.start-btn:hover {
  border-color: var(--color-primary);
  transform: translateY(-2px);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.08);
}

.btn-label {
  font-size: 18px;
  font-weight: 800;
  color: var(--color-text);
}

.btn-sub {
  font-size: 13px;
  color: var(--color-text-secondary);
}

.best-score {
  margin-top: 24px;
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text-secondary);
}

/* Progress */
.progress-bar {
  height: 6px;
  background: #E5E7EB;
  border-radius: 3px;
  overflow: hidden;
  margin-bottom: 8px;
}

.progress-fill {
  height: 100%;
  background: linear-gradient(90deg, #10B981, #34D399);
  border-radius: 3px;
  transition: width 0.4s ease;
}

.match-count {
  font-size: 13px;
  color: var(--color-text-secondary);
  text-align: center;
  margin-bottom: 16px;
  font-weight: 600;
}

/* Card grid */
.card-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(100px, 1fr));
  gap: 10px;
}

.match-card {
  aspect-ratio: 1;
  perspective: 800px;
  cursor: pointer;
  animation: cardEntrance 0.4s ease both;
}
.match-card:nth-child(1)  { animation-delay: 0ms; }
.match-card:nth-child(2)  { animation-delay: 60ms; }
.match-card:nth-child(3)  { animation-delay: 120ms; }
.match-card:nth-child(4)  { animation-delay: 180ms; }
.match-card:nth-child(5)  { animation-delay: 240ms; }
.match-card:nth-child(6)  { animation-delay: 300ms; }
.match-card:nth-child(7)  { animation-delay: 360ms; }
.match-card:nth-child(8)  { animation-delay: 420ms; }
.match-card:nth-child(9)  { animation-delay: 480ms; }
.match-card:nth-child(10) { animation-delay: 540ms; }
.match-card:nth-child(11) { animation-delay: 600ms; }
.match-card:nth-child(12) { animation-delay: 660ms; }

@keyframes cardEntrance {
  from { opacity: 0; transform: scale(0.85) rotateY(60deg); }
  to   { opacity: 1; transform: scale(1) rotateY(0); }
}

.match-card-inner {
  position: relative;
  width: 100%;
  height: 100%;
  transition: transform 0.5s;
  transform-style: preserve-3d;
  border-radius: 14px;
}

.match-card.flipped .match-card-inner {
  transform: rotateY(180deg);
}

.match-card.matched .match-card-inner {
  transform: rotateY(180deg);
}

.match-card-front, .match-card-back {
  position: absolute;
  inset: 0;
  backface-visibility: hidden;
  border-radius: 14px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  border: 2px solid var(--color-border);
}

.match-card-front {
  background: linear-gradient(135deg, #FF6B45, #FF8A65);
}

.match-card-back {
  background: #fff;
  transform: rotateY(180deg);
}

.match-card.matched .match-card-back {
  border-color: #10B981;
  background: rgba(16, 185, 129, 0.06);
}

.card-logo {
  font-size: 28px;
  opacity: 0.6;
  color: #fff;
}

.card-kana {
  font-size: 32px;
  font-weight: 900;
  color: var(--color-text);
  line-height: 1;
}

.card-side-label {
  font-size: 10px;
  color: var(--color-text-secondary);
  margin-top: 4px;
  font-weight: 600;
}

/* Finish overlay */
.finish-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 9999;
  padding: 20px;
  animation: fadeIn 0.3s ease;
}

@keyframes fadeIn {
  from { opacity: 0; }
  to { opacity: 1; }
}

.finish-panel {
  background: #fff;
  border-radius: 24px;
  padding: 40px 32px;
  max-width: 380px;
  width: 100%;
  text-align: center;
  animation: slideUp 0.4s ease;
}

@keyframes slideUp {
  from { opacity: 0; transform: translateY(30px); }
  to { opacity: 1; transform: translateY(0); }
}

.finish-icon {
  font-size: 64px;
  margin-bottom: 12px;
}

.finish-title {
  font-size: 24px;
  font-weight: 900;
  color: var(--color-text);
  margin: 0 0 24px;
}

.finish-stats {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 12px;
  margin-bottom: 16px;
}

.f-stat {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  padding: 14px 8px;
  background: #F3F4F6;
  border-radius: 12px;
}

.f-num {
  font-size: 22px;
  font-weight: 900;
  color: var(--color-primary);
}

.f-label {
  font-size: 11px;
  color: var(--color-text-secondary);
}

.best-badge {
  font-size: 16px;
  font-weight: 800;
  color: #F59E0B;
  margin-bottom: 20px;
}

.finish-buttons {
  display: flex;
  gap: 12px;
  justify-content: center;
}

.f-btn {
  padding: 12px 28px;
  border: none;
  border-radius: 12px;
  font-size: 15px;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.2s;
}

.f-btn {
  background: var(--color-primary);
  color: #fff;
}

.f-btn.secondary {
  background: #F3F4F6;
  color: var(--color-text);
}

.f-btn:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.1);
}

@media (max-width: 768px) {
  .card-grid {
    grid-template-columns: repeat(auto-fill, minmax(80px, 1fr));
    gap: 8px;
  }
  .card-kana {
    font-size: 24px;
  }
}
</style>
