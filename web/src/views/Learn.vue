<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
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
  { key: 'alphabet', icon: '📖', title: '字母入门', desc: '学习字母表、假名和音标发音', color: '#FF6B45', gradient: 'linear-gradient(135deg, #FF6B45, #FF8A65)', route: '/learn/alphabet' },
  { key: 'grammar', icon: '📝', title: '语法学习', desc: '掌握核心语法结构和句型', color: '#6D5CE7', gradient: 'linear-gradient(135deg, #6D5CE7, #A78BFA)', route: '/learn/grammar' },
  { key: 'flashcard', icon: '🃏', title: '单词卡复习', desc: '间隔重复记忆单词', color: '#10B981', gradient: 'linear-gradient(135deg, #10B981, #34D399)', route: '/learn/flashcards' },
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

<template>
  <div class="learn-page">
    <div class="learn-header">
      <h1 class="page-title">📚 入门学习</h1>
      <p class="page-desc">系统化学习语言基础，从字母到语法到词汇</p>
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
    <div v-if="dueCount > 0" class="due-banner" @click="go('/learn/flashcards')">
      <span class="due-icon">🃏</span>
      <span class="due-text">你有 <strong>{{ dueCount }}</strong> 张卡片待复习</span>
      <span class="due-arrow">→</span>
    </div>

    <!-- Module cards -->
    <div class="module-grid">
      <div
        v-for="mod in modules"
        :key="mod.key"
        class="module-card"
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
</template>

<style scoped>
.learn-page {
  max-width: 800px;
  margin: 0 auto;
  padding: 40px 20px;
  animation: fadeInUp 0.6s ease;
}

@keyframes fadeInUp {
  from { opacity: 0; transform: translateY(20px); }
  to { opacity: 1; transform: translateY(0); }
}

.learn-header {
  text-align: center;
  margin-bottom: 32px;
}

.page-title {
  font-size: 32px;
  font-weight: 800;
  color: var(--color-text);
  margin: 0 0 8px;
}

.page-desc {
  font-size: 16px;
  color: var(--color-text-secondary);
  margin: 0;
}

.lang-switcher {
  display: flex;
  gap: 12px;
  margin-bottom: 24px;
  justify-content: center;
}

.lang-btn {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 20px;
  border: 2px solid var(--color-border);
  border-radius: 12px;
  background: #fff;
  cursor: pointer;
  transition: all 0.2s;
  font-size: 14px;
}

.lang-btn:hover {
  border-color: var(--color-primary);
}

.lang-btn.active {
  border-color: var(--color-primary);
  background: rgba(16, 185, 129, 0.08);
  color: var(--color-primary);
  font-weight: 600;
}

.lang-flag {
  font-size: 20px;
}

.due-banner {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 16px 24px;
  background: linear-gradient(135deg, #FF6B45, #FF8A65);
  border-radius: 16px;
  color: #fff;
  cursor: pointer;
  margin-bottom: 28px;
  transition: transform 0.2s;
}

.due-banner:hover {
  transform: translateY(-2px);
}

.due-icon {
  font-size: 24px;
}

.due-text {
  flex: 1;
  font-size: 15px;
}

.due-arrow {
  font-size: 18px;
  font-weight: 700;
}

.module-grid {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.module-card {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 20px 24px;
  background: #fff;
  border-radius: 16px;
  border: 1px solid var(--color-border);
  cursor: pointer;
  transition: all 0.3s;
}

.module-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.1);
  border-color: transparent;
}

.mod-icon {
  width: 52px;
  height: 52px;
  border-radius: 14px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 26px;
  flex-shrink: 0;
}

.mod-info {
  flex: 1;
}

.mod-title {
  font-size: 17px;
  font-weight: 700;
  color: var(--color-text);
  margin: 0 0 4px;
}

.mod-desc {
  font-size: 13px;
  color: var(--color-text-secondary);
  margin: 0;
}

.mod-arrow {
  font-size: 18px;
  color: var(--color-text-secondary);
}

@media (max-width: 768px) {
  .learn-page {
    padding: 20px 16px;
  }

  .page-title {
    font-size: 24px;
  }

  .lang-switcher {
    flex-wrap: wrap;
  }

  .module-card {
    padding: 16px;
  }
}
</style>
