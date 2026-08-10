<template>
  <div class="learn-page">
    <AppHeader />
    <div class="learn-container">
      <div class="learn-header">
        <span class="section-tag">COURSES</span>
        <h1 class="page-title">基础知识与语法</h1>
        <p class="page-desc">系统掌握字母表、音标发音与核心句型语法</p>
      </div>

      <!-- Language switcher -->
      <div class="lang-switcher">
        <button
          v-for="lang in languages"
          :key="lang.code"
          class="lang-btn"
          :class="{ active: language === lang.code }"
          @click="switchLang(lang.code)"
        >
          <span class="lang-code-tag">{{ lang.label }}</span>
          <span class="lang-name">{{ lang.name }}</span>
        </button>
      </div>

      <!-- Due count banner -->
      <div v-if="dueCount > 0" class="due-banner hover-card" @click="go('/learn/flashcards')">
        <div class="due-info">
          <span class="due-title">待复习词汇卡片</span>
          <span class="due-count">你有 <strong>{{ dueCount }}</strong> 张卡片等待复习</span>
        </div>
        <span class="due-action">立即复习 →</span>
      </div>

      <!-- Module cards -->
      <div class="module-grid">
        <div
          v-for="mod in modules"
          :key="mod.key"
          class="module-card hover-card"
          @click="go(mod.route)"
        >
          <div class="mod-main">
            <h3 class="mod-title">{{ mod.title }}</h3>
            <p class="mod-desc">{{ mod.desc }}</p>
          </div>
          <span class="mod-arrow">→</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import AppHeader from '@/components/AppHeader.vue'
import { listDecks } from '@/api/learn'

const router = useRouter()
const language = ref('vi')
const dueCount = ref(0)
const loading = ref(false)

const languages = [
  { code: 'vi', name: '越南语', label: 'VI' },
  { code: 'ja', name: '日语', label: 'JA' },
  { code: 'en', name: '英语', label: 'EN' },
]

const modules = [
  { key: 'alphabet', title: '字母与发音入门', desc: '掌握字母表、元音辅音与声调发音细节', route: '/learn/alphabet' },
  { key: 'grammar', title: '核心语法导引', desc: '梳理高频使用句型、时态与常用结构', route: '/learn/grammar' },
  { key: 'flashcard', title: '智能卡片复习', desc: '依托记忆曲线高效识记生词', route: '/learn/flashcards' },
  {
    key: 'japanese',
    title: '🇯🇵 日语学习中心',
    desc: '五十音・JLPT・动词变形・假名配对游戏 — 完整日语学习路径',
    route: '/learn/japanese',
  },
]

async function loadDueCount() {
  loading.value = true
  try {
    const decks = await listDecks(language.value)
    dueCount.value = decks.reduce((sum, d) => sum + (d.due_cards || 0), 0)
  } catch { /* ignore */ }
  loading.value = false
}

function switchLang(lang: string) {
  language.value = lang
  loadDueCount()
}

function go(route: string) {
  router.push({ path: route, query: { lang: language.value } })
}

onMounted(loadDueCount)
</script>

<style scoped>
.learn-page {
  min-height: 100vh;
  background: var(--color-bg);
}
.learn-container {
  max-width: 820px;
  margin: 0 auto;
  padding: 50px 24px 80px;
}
.learn-header {
  text-align: center;
  margin-bottom: 32px;
}
.section-tag {
  display: inline-block;
  font-size: 11px;
  font-weight: 800;
  letter-spacing: 1.5px;
  color: #EA580C;
  margin-bottom: 8px;
}
.page-title {
  font-size: 32px;
  font-weight: 800;
  color: #0F172A;
  margin: 0 0 8px;
  letter-spacing: -0.5px;
}
.page-desc {
  font-size: 15px;
  color: #64748B;
}

.lang-switcher {
  display: flex;
  gap: 10px;
  margin-bottom: 32px;
  justify-content: center;
}
.lang-btn {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 20px;
  border: 1px solid var(--color-border);
  border-radius: 8px;
  background: #FFFFFF;
  cursor: pointer;
  transition: all 0.15s ease;
  font-size: 14px;
  font-weight: 500;
  color: #475569;
}
.lang-btn:hover {
  border-color: #CBD5E1;
  color: #0F172A;
}
.lang-btn.active {
  border-color: #FFEDD5;
  background: #FFF7ED;
  color: #EA580C;
  font-weight: 600;
}
.lang-code-tag {
  font-size: 11px;
  font-weight: 800;
  padding: 1px 5px;
  border-radius: 4px;
  background: #F1F5F9;
  color: #475569;
  letter-spacing: 0.5px;
}

.due-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 20px 24px;
  background: #FFF7ED;
  border: 1px solid #FFEDD5;
  border-radius: 14px;
  cursor: pointer;
  margin-bottom: 28px;
}
.due-info {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.due-title {
  font-size: 15px;
  font-weight: 700;
  color: #C2410C;
}
.due-count {
  font-size: 13px;
  color: #9A3412;
}
.due-action {
  font-size: 13px;
  font-weight: 700;
  color: #EA580C;
}

.module-grid {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.module-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 24px 28px;
  background: #FFFFFF;
  border-radius: 14px;
  border: 1px solid var(--color-border);
  cursor: pointer;
  animation: cardEntrance 0.4s ease both;
}
.module-card:nth-child(1) { animation-delay: 0ms; }
.module-card:nth-child(2) { animation-delay: 80ms; }
.module-card:nth-child(3) { animation-delay: 160ms; }
.module-card:nth-child(4) { animation-delay: 240ms; }

@keyframes cardEntrance {
  from { opacity: 0; transform: translateX(-12px); }
  to   { opacity: 1; transform: translateX(0); }
}
.mod-main {
  flex: 1;
}
.mod-title {
  font-size: 18px;
  font-weight: 700;
  color: #0F172A;
  margin: 0 0 4px;
}
.mod-desc {
  font-size: 14px;
  color: #64748B;
  margin: 0;
}
.mod-arrow {
  font-size: 18px;
  color: #94A3B8;
  font-weight: 700;
  transition: transform 0.15s ease;
}
.module-card:hover .mod-arrow {
  transform: translateX(4px);
  color: #F97316;
}

@media (max-width: 768px) {
  .learn-container {
    padding: 24px 16px;
  }
  .page-title {
    font-size: 24px;
  }
  .module-card {
    padding: 18px;
  }
}
</style>
