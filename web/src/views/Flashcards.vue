<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { listDecks } from '@/api/learn'
import type { FlashcardDeck } from '@/api/learn'

const route = useRoute()
const router = useRouter()
const lang = ref((route.query.lang as string) || 'vi')
const decks = ref<FlashcardDeck[]>([])
const loading = ref(true)

function progressPercent(d: FlashcardDeck) {
  if (!d.total_cards) return 0
  return Math.round((d.learned_cards / d.total_cards) * 100)
}

function goReview(deck: FlashcardDeck) {
  router.push({
    path: '/learn/flashcards/review',
    query: { deck_id: String(deck.id), title: deck.title, lang: lang.value },
  })
}

async function loadData() {
  loading.value = true
  try {
    decks.value = await listDecks(lang.value)
  } catch { decks.value = [] }
  loading.value = false
}

onMounted(loadData)
</script>

<template>
  <div class="flashcards-page">
    <div class="page-header">
      <h1 class="page-title">🃏 单词卡</h1>
      <p class="page-desc">间隔重复记忆，高效掌握词汇</p>
    </div>

    <!-- Language switcher -->
    <div class="lang-tabs">
      <button
        v-for="l in [{code:'vi',label:'越南语'},{code:'ja',label:'日语'},{code:'en',label:'英语'}]"
        :key="l.code"
        class="lang-tab"
        :class="{ active: lang === l.code }"
        @click="lang = l.code; loadData()"
      >
        {{ l.label }}
      </button>
    </div>

    <div v-if="loading" class="loading">加载中...</div>

    <div v-else class="deck-grid">
      <div
        v-for="deck in decks"
        :key="deck.id"
        class="deck-card"
        @click="goReview(deck)"
      >
        <div class="deck-icon">📘</div>
        <div class="deck-info">
          <h3 class="deck-title">{{ deck.title }}</h3>
          <p class="deck-desc">{{ deck.description }}</p>
          <div class="deck-stats">
            <span>{{ deck.total_cards }} 词</span>
            <span v-if="deck.due_cards > 0" class="due-badge">{{ deck.due_cards }} 待复习</span>
            <span v-else class="done-badge">✅ 已完成</span>
          </div>
          <div class="progress-bar">
            <div class="progress-fill" :style="{ width: progressPercent(deck) + '%' }"></div>
          </div>
          <div class="progress-text">{{ progressPercent(deck) }}%</div>
        </div>
      </div>

      <div v-if="decks.length === 0" class="empty">
        <span class="empty-icon">🃏</span>
        <p>暂无单词卡组</p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.flashcards-page {
  max-width: 800px;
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

.lang-tabs {
  display: flex;
  gap: 8px;
  justify-content: center;
  margin-bottom: 28px;
}

.lang-tab {
  padding: 8px 20px;
  border: 2px solid var(--color-border);
  border-radius: 10px;
  background: #fff;
  cursor: pointer;
  font-size: 14px;
  transition: all 0.2s;
}

.lang-tab.active {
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

.deck-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 16px;
}

.deck-card {
  display: flex;
  gap: 16px;
  padding: 20px;
  background: #fff;
  border-radius: 16px;
  border: 1px solid var(--color-border);
  cursor: pointer;
  transition: all 0.3s;
}

.deck-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.1);
  border-color: transparent;
}

.deck-icon {
  font-size: 36px;
  flex-shrink: 0;
}

.deck-info {
  flex: 1;
  min-width: 0;
}

.deck-title {
  font-size: 16px;
  font-weight: 700;
  color: var(--color-text);
  margin: 0 0 4px;
}

.deck-desc {
  font-size: 13px;
  color: var(--color-text-secondary);
  margin: 0 0 8px;
}

.deck-stats {
  display: flex;
  align-items: center;
  gap: 12px;
  font-size: 12px;
  color: var(--color-text-secondary);
  margin-bottom: 8px;
}

.due-badge {
  color: #FF6B45;
  font-weight: 600;
}

.done-badge {
  color: #10B981;
  font-weight: 600;
}

.progress-bar {
  height: 6px;
  background: #E5E7EB;
  border-radius: 3px;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background: linear-gradient(90deg, #10B981, #34D399);
  border-radius: 3px;
  transition: width 0.3s;
}

.progress-text {
  font-size: 11px;
  color: var(--color-text-secondary);
  margin-top: 4px;
}

.empty {
  text-align: center;
  padding: 60px 20px;
  color: var(--color-text-secondary);
}

.empty-icon {
  font-size: 48px;
  display: block;
  margin-bottom: 12px;
}

@media (max-width: 768px) {
  .deck-grid {
    grid-template-columns: 1fr;
  }
}
</style>
