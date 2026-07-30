<template>
  <div class="learn-page">
    <AppHeader />
    <div class="learn-container">
      <div class="learn-header">
        <span class="header-badge">FOUNDATION COURSES</span>
        <h1 class="page-title">入门基础学习</h1>
        <p class="page-desc">系统化掌握三语基础，从发音字母到核心语法</p>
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
          <span class="lang-flag">{{ lang.flag }}</span>
          <span class="lang-name">{{ lang.name }}</span>
        </button>
      </div>

      <!-- Due count banner -->
      <div v-if="dueCount > 0" class="due-banner hover-lift" @click="go('/learn/flashcards')">
        <span class="due-icon">🃏</span>
        <span class="due-text">你有 <strong>{{ dueCount }}</strong> 张词汇卡片等待复习</span>
        <span class="due-arrow">→</span>
      </div>

      <!-- Module cards -->
      <div class="module-grid">
        <div
          v-for="mod in modules"
          :key="mod.key"
          class="module-card hover-lift"
          @click="go(mod.route)"
        >
          <div class="mod-icon" :style="{ background: mod.gradient }">{{ mod.icon }}</div>
          <div class="mod-info">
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
  { code: 'vi', name: '越南语', flag: '🇻🇳' },
  { code: 'ja', name: '日语', flag: '🇯🇵' },
  { code: 'en', name: '英语', flag: '🇬🇧' },
]

const modules = [
  { key: 'alphabet', icon: '📖', title: '字母与发音入门', desc: '掌握字母表、元音辅音与声调发音细节', color: '#FF6B45', gradient: 'linear-gradient(135deg, #FF6B45, #FF8A65)', route: '/learn/alphabet' },
  { key: 'grammar', icon: '📝', title: '核心语法导引', desc: '梳理高频使用句型、时态与常用结构', color: '#6366F1', gradient: 'linear-gradient(135deg, #6366F1, #818CF8)', route: '/learn/grammar' },
  { key: 'flashcard', icon: '🃏', title: '智能卡片复习', desc: '依托艾宾浩斯记忆曲线高效识记生词', color: '#10B981', gradient: 'linear-gradient(135deg, #10B981, #34D399)', route: '/learn/flashcards' },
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
  background: radial-gradient(circle at 50% 0%, #ECFDF5 0%, #F8FAFC 60%);
}
.learn-container {
  max-width: 860px;
  margin: 0 auto;
  padding: 50px 24px 80px;
  animation: fadeInUp 0.6s ease;
}

@keyframes fadeInUp {
  from { opacity: 0; transform: translateY(20px); }
  to { opacity: 1; transform: translateY(0); }
}

.learn-header {
  text-align: center;
  margin-bottom: 36px;
}
.header-badge {
  display: inline-block;
  font-size: 12px;
  font-weight: 800;
  letter-spacing: 1.5px;
  color: #10B981;
  margin-bottom: 8px;
}

.page-title {
  font-size: 36px;
  font-weight: 900;
  color: #0F172A;
  margin: 0 0 10px;
  letter-spacing: -0.5px;
}

.page-desc {
  font-size: 16px;
  color: #64748B;
  margin: 0;
}

.lang-switcher {
  display: flex;
  gap: 12px;
  margin-bottom: 32px;
  justify-content: center;
}

.lang-btn {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 24px;
  border: 1px solid #E2E8F0;
  border-radius: 9999px;
  background: #FFFFFF;
  cursor: pointer;
  transition: all 0.25s ease;
  font-size: 14px;
  font-weight: 600;
  color: #475569;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.03);
}

.lang-btn:hover {
  border-color: #10B981;
  color: #10B981;
}

.lang-btn.active {
  border-color: #10B981;
  background: rgba(16, 185, 129, 0.1);
  color: #059669;
  font-weight: 700;
}

.lang-flag {
  font-size: 20px;
}

.due-banner {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 18px 28px;
  background: linear-gradient(135deg, #FF6B45, #FF8A65);
  border-radius: 20px;
  color: #fff;
  cursor: pointer;
  margin-bottom: 32px;
  box-shadow: 0 6px 20px rgba(255, 107, 69, 0.3);
}

.due-icon {
  font-size: 28px;
}

.due-text {
  flex: 1;
  font-size: 16px;
  font-weight: 500;
}

.due-arrow {
  font-size: 20px;
  font-weight: 800;
}

.module-grid {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.module-card {
  display: flex;
  align-items: center;
  gap: 20px;
  padding: 24px 28px;
  background: #FFFFFF;
  border-radius: 22px;
  border: 1px solid #E2E8F0;
  cursor: pointer;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.04);
}

.module-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 16px 36px rgba(0, 0, 0, 0.08);
  border-color: rgba(16, 185, 129, 0.3);
}

.mod-icon {
  width: 58px;
  height: 58px;
  border-radius: 18px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 28px;
  flex-shrink: 0;
  color: white;
  box-shadow: 0 4px 12px rgba(0,0,0,0.1);
}

.mod-info {
  flex: 1;
}

.mod-title {
  font-size: 19px;
  font-weight: 800;
  color: #0F172A;
  margin: 0 0 6px;
  letter-spacing: -0.3px;
}

.mod-desc {
  font-size: 14px;
  color: #64748B;
  margin: 0;
  line-height: 1.5;
}

.mod-arrow {
  font-size: 20px;
  color: #94A3B8;
  font-weight: 700;
  transition: transform 0.3s ease;
}

.module-card:hover .mod-arrow {
  transform: translateX(4px);
  color: #10B981;
}

@media (max-width: 768px) {
  .learn-container {
    padding: 30px 16px 60px;
  }

  .page-title {
    font-size: 26px;
  }

  .lang-switcher {
    flex-wrap: wrap;
  }

  .module-card {
    padding: 18px;
  }
}
</style>
