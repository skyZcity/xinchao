<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { listDecks } from '@/api/learn'
import type { FlashcardDeck } from '@/api/learn'

const router = useRouter()
const decks = ref<FlashcardDeck[]>([])
const loading = ref(true)

const learningPath = [
  {
    stage: 1,
    title: '五十音入门',
    subtitle: '平假名・片假名・浊音・拗音',
    icon: 'あ',
    color: '#10B981',
    gradient: 'linear-gradient(135deg, #10B981, #34D399)',
    route: '/learn/alphabet?lang=ja',
    desc: '掌握日语书写系统的基础 — 平假名与片假名，含浊音和拗音',
    badge: '第一步',
  },
  {
    stage: 2,
    title: '核心语法',
    subtitle: '助词・动词变形・句型',
    icon: 'は',
    color: '#3B82F6',
    gradient: 'linear-gradient(135deg, #3B82F6, #60A5FA)',
    route: '/learn/grammar?lang=ja',
    desc: '系统学习日语语法 — 从基础助词到复杂句型，共50个语法点',
    badge: '50 个语法点',
  },
  {
    stage: 3,
    title: '词汇积累',
    subtitle: 'JLPT N5-N4 高频词',
    icon: '語',
    color: '#F59E0B',
    gradient: 'linear-gradient(135deg, #F59E0B, #FBBF24)',
    route: '/learn/flashcards?lang=ja',
    desc: '通过间隔重复记忆法高效积累词汇，涵盖 JLPT N5-N4 核心词汇',
    badge: '18 个词卡组',
  },
  {
    stage: 4,
    title: 'AI 对话实战',
    subtitle: '6大场景情景对话',
    icon: '話',
    color: '#8B5CF6',
    gradient: 'linear-gradient(135deg, #8B5CF6, #A78BFA)',
    route: '/scenes',
    desc: '与 AI 进行真实场景对话练习，即时纠错，提升口语表达能力',
    badge: 'AI 陪练',
  },
  {
    stage: 5,
    title: '假名配对游戏',
    subtitle: '平假名 ↔ 片假名 记忆配对',
    icon: '🎴',
    color: '#EC4899',
    gradient: 'linear-gradient(135deg, #EC4899, #F472B6)',
    route: '/learn/kana-match',
    desc: '趣味记忆配对游戏，翻转卡片将平假名与片假名配对，巩固假名记忆',
    badge: '小游戏',
  },
  {
    stage: 6,
    title: '动词变形速查',
    subtitle: '五段・一段・不规则动词全表',
    icon: '変',
    color: '#06B6D4',
    gradient: 'linear-gradient(135deg, #06B6D4, #22D3EE)',
    route: '/learn/verb-conjugation',
    desc: '完整的动词变形参考表 — ます形、て形、可能、被动、使役等一目了然',
    badge: '参考表',
  },
]

const jlptLevels = [
  { level: 'N5', label: '入门', desc: '基础词汇约800词，基础语法', color: '#10B981', icon: '🟢' },
  { level: 'N4', label: '基础', desc: '词汇约1500词，日常会话', color: '#3B82F6', icon: '🔵' },
  { level: 'N3', label: '中级', desc: '词汇约3750词，日常交流', color: '#F59E0B', icon: '🟡' },
  { level: 'N2', label: '中高级', desc: '词汇约6000词，商务交流', color: '#EF4444', icon: '🔴' },
  { level: 'N1', label: '高级', desc: '词汇约10000词，学术商务', color: '#7C3AED', icon: '🟣' },
]

function progressPercent(d: FlashcardDeck) {
  if (!d.total_cards) return 0
  return Math.round((d.learned_cards / d.total_cards) * 100)
}

function goReview(deck: FlashcardDeck) {
  router.push({
    path: '/learn/flashcards/review',
    query: { deck_id: String(deck.id), title: deck.title, lang: 'ja' },
  })
}

function go(path: string) {
  router.push(path)
}

async function loadData() {
  loading.value = true
  try {
    decks.value = await listDecks('ja')
  } catch { decks.value = [] }
  loading.value = false
}

onMounted(loadData)
</script>

<template>
  <div class="jp-page">
    <button class="back-btn" @click="router.push({ path: '/learn', query: { lang: 'ja' } })">← 返回学习中心</button>

    <!-- Hero -->
    <div class="hero">
      <div class="hero-bg">
        <div class="hero-circle c1"></div>
        <div class="hero-circle c2"></div>
        <div class="hero-circle c3"></div>
      </div>
      <div class="hero-content">
        <div class="hero-badge">🇯🇵 日语学习中心</div>
        <h1 class="hero-title">日本語を学ぼう</h1>
        <p class="hero-desc">系统化日语学习路径 — 从五十音到 JLPT 能力考，AI 全程陪练</p>
        <div class="hero-stats">
          <div class="stat">
            <span class="stat-num">50</span>
            <span class="stat-label">语法点</span>
          </div>
          <div class="stat">
            <span class="stat-num">420</span>
            <span class="stat-label">词汇卡</span>
          </div>
          <div class="stat">
            <span class="stat-num">N5-N2</span>
            <span class="stat-label">覆盖级别</span>
          </div>
        </div>
      </div>
    </div>

    <div class="content">
      <!-- Learning Path -->
      <div class="section">
        <h2 class="section-title">📍 学习路径</h2>
        <div class="path-grid">
          <div
            v-for="step in learningPath"
            :key="step.stage"
            class="path-card"
            :style="{ '--path-color': step.color }"
            @click="go(step.route)"
          >
            <div class="path-stage">
              <span class="stage-num">{{ step.stage }}</span>
              <span class="stage-badge">{{ step.badge }}</span>
            </div>
            <div class="path-icon" :style="{ background: step.gradient }">{{ step.icon }}</div>
            <div class="path-info">
              <h3 class="path-title">{{ step.title }}</h3>
              <p class="path-subtitle">{{ step.subtitle }}</p>
              <p class="path-desc">{{ step.desc }}</p>
            </div>
            <span class="path-arrow">→</span>
          </div>
        </div>
      </div>

      <!-- JLPT Levels -->
      <div class="section">
        <h2 class="section-title">📊 JLPT 能力考级别</h2>
        <div class="jlpt-grid">
          <div
            v-for="jlpt in jlptLevels"
            :key="jlpt.level"
            class="jlpt-card"
            :style="{ borderLeftColor: jlpt.color }"
          >
            <span class="jlpt-icon">{{ jlpt.icon }}</span>
            <div class="jlpt-info">
              <span class="jlpt-level" :style="{ color: jlpt.color }">{{ jlpt.level }}</span>
              <span class="jlpt-label">{{ jlpt.label }}</span>
            </div>
            <span class="jlpt-desc">{{ jlpt.desc }}</span>
          </div>
        </div>
      </div>

      <!-- Vocabulary Decks -->
      <div class="section">
        <div class="section-header">
          <h2 class="section-title">🃏 词汇卡组</h2>
          <span class="section-count">{{ decks.length }} 个卡组</span>
        </div>
        <div v-if="loading" class="loading">加载中...</div>
        <div v-else class="deck-grid">
          <div
            v-for="deck in decks"
            :key="deck.id"
            class="deck-card"
            @click="goReview(deck)"
          >
            <div class="deck-header">
              <span class="deck-jlpt" v-if="deck.description.includes('N5')">N5</span>
              <span class="deck-jlpt n4" v-else-if="deck.description.includes('N4')">N4</span>
              <span class="deck-jlpt other" v-else>基础</span>
              <span class="deck-due" v-if="deck.due_cards > 0">{{ deck.due_cards }} 待复习</span>
            </div>
            <h3 class="deck-title">{{ deck.title }}</h3>
            <p class="deck-desc">{{ deck.description }}</p>
            <div class="deck-footer">
              <span class="deck-count">{{ deck.total_cards }} 词</span>
              <div class="progress-bar">
                <div class="progress-fill" :style="{ width: progressPercent(deck) + '%' }"></div>
              </div>
              <span class="progress-text">{{ progressPercent(deck) }}%</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.jp-page {
  min-height: 100vh;
  background: linear-gradient(180deg, #FFF5F5 0%, #FAF8F5 40%, #F0F9FF 100%);
}

.back-btn {
  background: none;
  border: none;
  color: var(--color-primary);
  font-size: 14px;
  cursor: pointer;
  font-weight: 600;
  padding: 0;
  margin: 0 0 16px 24px;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  transition: opacity 0.2s;
}
.back-btn:hover {
  opacity: 0.75;
}

/* Staggered card entrance animation */
@keyframes cardEntrance {
  from { opacity: 0; transform: translateY(12px); }
  to   { opacity: 1; transform: translateY(0); }
}

/* Hero */
.hero {
  position: relative;
  padding: 64px 24px 80px;
  text-align: center;
  overflow: hidden;
}

.hero-bg {
  position: absolute;
  inset: 0;
  overflow: hidden;
}

.hero-circle {
  position: absolute;
  border-radius: 50%;
  opacity: 0.15;
}
.c1 { width: 400px; height: 400px; background: #FF6B45; top: -100px; left: 50%; transform: translateX(-50%); }
.c2 { width: 250px; height: 250px; background: #3B82F6; top: 50px; left: 15%; }
.c3 { width: 200px; height: 200px; background: #F59E0B; top: 80px; right: 15%; }

.hero-content {
  position: relative;
  z-index: 1;
}

.hero-badge {
  display: inline-block;
  font-size: 13px;
  font-weight: 700;
  color: #FF6B45;
  background: rgba(255, 107, 69, 0.1);
  padding: 6px 16px;
  border-radius: 9999px;
  margin-bottom: 16px;
  letter-spacing: 1px;
}

.hero-title {
  font-size: 48px;
  font-weight: 900;
  color: #1E1915;
  margin: 0 0 12px;
  letter-spacing: -1px;
}

.hero-desc {
  font-size: 16px;
  color: #574F4A;
  margin: 0 0 32px;
  line-height: 1.6;
}

.hero-stats {
  display: flex;
  gap: 40px;
  justify-content: center;
}

.stat {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
}

.stat-num {
  font-size: 28px;
  font-weight: 900;
  color: #FF6B45;
}

.stat-label {
  font-size: 13px;
  color: #574F4A;
}

/* Content */
.content {
  max-width: 960px;
  margin: 0 auto;
  padding: 0 24px 80px;
}

.section {
  margin-bottom: 56px;
}

.section-title {
  font-size: 24px;
  font-weight: 800;
  color: #1E1915;
  margin: 0 0 24px;
}

.section-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 24px;
}

.section-count {
  font-size: 13px;
  color: #9E948D;
  background: #F3F4F6;
  padding: 4px 12px;
  border-radius: 9999px;
}

/* Learning Path */
.path-grid {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.path-card {
  display: flex;
  align-items: center;
  gap: 20px;
  padding: 20px 24px;
  background: #fff;
  border-radius: 20px;
  border: 1px solid #EFE7E1;
  cursor: pointer;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  position: relative;
  overflow: hidden;
  animation: cardEntrance 0.4s ease both;
}
.path-card:nth-child(1) { animation-delay: 0ms; }
.path-card:nth-child(2) { animation-delay: 80ms; }
.path-card:nth-child(3) { animation-delay: 160ms; }
.path-card:nth-child(4) { animation-delay: 240ms; }
.path-card:nth-child(5) { animation-delay: 320ms; }

.path-card::before {
  content: '';
  position: absolute;
  left: 0;
  top: 0;
  bottom: 0;
  width: 4px;
  background: var(--path-color);
  opacity: 0;
  transition: opacity 0.3s;
}

.path-card:hover {
  transform: translateX(4px);
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.08);
  border-color: transparent;
}

.path-card:hover::before {
  opacity: 1;
}

.path-stage {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
}

.stage-num {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  background: var(--path-color);
  color: #fff;
  font-size: 14px;
  font-weight: 800;
  display: flex;
  align-items: center;
  justify-content: center;
}

.stage-badge {
  font-size: 10px;
  color: var(--path-color);
  font-weight: 600;
  white-space: nowrap;
}

.path-icon {
  width: 52px;
  height: 52px;
  border-radius: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 22px;
  font-weight: 900;
  color: #fff;
  flex-shrink: 0;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.path-info {
  flex: 1;
  min-width: 0;
}

.path-title {
  font-size: 17px;
  font-weight: 800;
  color: #1E1915;
  margin: 0 0 2px;
}

.path-subtitle {
  font-size: 13px;
  color: #9E948D;
  margin: 0 0 4px;
}

.path-desc {
  font-size: 13px;
  color: #574F4A;
  margin: 0;
  line-height: 1.5;
}

.path-arrow {
  font-size: 20px;
  color: #9E948D;
  font-weight: 700;
  transition: transform 0.3s;
  flex-shrink: 0;
}

.path-card:hover .path-arrow {
  transform: translateX(6px);
  color: var(--path-color);
}

/* JLPT Levels */
.jlpt-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(160px, 1fr));
  gap: 12px;
}

.jlpt-card {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 16px;
  background: #fff;
  border-radius: 14px;
  border: 1px solid #EFE7E1;
  border-left: 4px solid;
  transition: all 0.2s;
  animation: cardEntrance 0.4s ease both;
}
.jlpt-card:nth-child(1) { animation-delay: 0ms; }
.jlpt-card:nth-child(2) { animation-delay: 60ms; }
.jlpt-card:nth-child(3) { animation-delay: 120ms; }
.jlpt-card:nth-child(4) { animation-delay: 180ms; }
.jlpt-card:nth-child(5) { animation-delay: 240ms; }

.jlpt-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.06);
}

.jlpt-icon {
  font-size: 22px;
}

.jlpt-info {
  display: flex;
  flex-direction: column;
}

.jlpt-level {
  font-size: 18px;
  font-weight: 900;
}

.jlpt-label {
  font-size: 12px;
  color: #9E948D;
}

.jlpt-desc {
  font-size: 11px;
  color: #9E948D;
  margin-left: auto;
  text-align: right;
  white-space: nowrap;
}

/* Decks */
.deck-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 14px;
}

.deck-card {
  padding: 18px;
  background: #fff;
  border-radius: 16px;
  border: 1px solid #EFE7E1;
  cursor: pointer;
  transition: all 0.3s;
  animation: cardEntrance 0.4s ease both;
}
.deck-card:nth-child(1) { animation-delay: 0ms; }
.deck-card:nth-child(2) { animation-delay: 70ms; }
.deck-card:nth-child(3) { animation-delay: 140ms; }
.deck-card:nth-child(4) { animation-delay: 210ms; }
.deck-card:nth-child(5) { animation-delay: 280ms; }
.deck-card:nth-child(6) { animation-delay: 350ms; }

.deck-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.08);
  border-color: transparent;
}

.deck-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}

.deck-jlpt {
  font-size: 11px;
  font-weight: 800;
  padding: 3px 10px;
  border-radius: 6px;
  background: rgba(16, 185, 129, 0.1);
  color: #10B981;
}

.deck-jlpt.n4 {
  background: rgba(59, 130, 246, 0.1);
  color: #3B82F6;
}

.deck-jlpt.other {
  background: rgba(245, 158, 11, 0.1);
  color: #F59E0B;
}

.deck-due {
  font-size: 11px;
  font-weight: 700;
  color: #FF6B45;
}

.deck-title {
  font-size: 15px;
  font-weight: 700;
  color: #1E1915;
  margin: 0 0 4px;
}

.deck-desc {
  font-size: 12px;
  color: #9E948D;
  margin: 0 0 12px;
}

.deck-footer {
  display: flex;
  align-items: center;
  gap: 8px;
}

.deck-count {
  font-size: 11px;
  color: #9E948D;
  white-space: nowrap;
}

.progress-bar {
  flex: 1;
  height: 4px;
  background: #E5E7EB;
  border-radius: 2px;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background: linear-gradient(90deg, #10B981, #34D399);
  border-radius: 2px;
  transition: width 0.3s;
}

.progress-text {
  font-size: 11px;
  color: #9E948D;
  white-space: nowrap;
}

.loading {
  text-align: center;
  padding: 40px;
  color: #9E948D;
}

@media (max-width: 768px) {
  .hero {
    padding: 48px 16px 60px;
  }
  .hero-title {
    font-size: 32px;
  }
  .hero-stats {
    gap: 24px;
  }
  .content {
    padding: 0 16px 60px;
  }
  .path-card {
    padding: 16px;
    gap: 12px;
  }
  .jlpt-grid {
    grid-template-columns: repeat(auto-fill, minmax(130px, 1fr));
  }
  .deck-grid {
    grid-template-columns: 1fr;
  }
}
</style>
