<template>
  <div class="home-page">
    <AppHeader />

    <!-- Hero Section -->
    <section class="hero">
      <div class="hero__container">
        <h1 class="hero__title" v-html="t('home.title')"></h1>

        <p class="hero__subtitle">
          {{ t('home.subtitle') }}
        </p>

        <div class="hero__actions">
          <el-button type="primary" size="large" class="hero-primary-btn" @click="startLearning">
            {{ t('home.start') }}
          </el-button>
          <button class="hero-secondary-btn" @click="$router.push('/scenes')">
            {{ t('home.browse') }}
          </button>
        </div>
      </div>
    </section>

    <!-- Learning Hub Section -->
    <section class="learning">
      <div class="learning__container">
        <h2 class="section-title">{{ t('home.learning.title') }}</h2>
        <p class="section-subtitle">{{ t('home.learning.subtitle') }}</p>

        <!-- Due banner (logged-in users) -->
        <div v-if="userStore.isLoggedIn && dueCount > 0" class="due-banner" @click="$router.push('/learn/flashcards')">
          <span>有 <strong>{{ dueCount }}</strong> 张单词卡待复习</span>
          <span class="due-arrow">复习 →</span>
        </div>

        <div class="learning__grid">
          <div
            v-for="card in learningCards"
            :key="card.route"
            class="learn-card hover-card"
            @click="$router.push(card.route)"
          >
            <h3>{{ t(card.titleKey) }}</h3>
            <p>{{ t(card.descKey) }}</p>
          </div>
        </div>
      </div>
    </section>

    <!-- Scenes Section -->
    <section class="scenes">
      <div class="scenes__container">
        <h2 class="section-title">精选高频实战场景</h2>
        <p class="section-subtitle">选择角色情境，沉浸式实战演练</p>

        <div class="scenes__grid">
          <div
            v-for="s in scenes"
            :key="s.name"
            class="scene-card hover-card"
            @click="goScene(s.key)"
          >
            <span class="scene-card__icon">{{ s.icon }}</span>
            <h3>{{ s.name }}</h3>
            <p>{{ s.desc }}</p>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useUserStore } from '@/stores/user'
import AppHeader from '@/components/AppHeader.vue'
import { listDecks } from '@/api/learn'
import { useUI } from '@/i18n/ui'

const { t } = useUI()

const router = useRouter()
const userStore = useUserStore()
const dueCount = ref(0)

const learningCards = [
  { titleKey: 'home.learning.ja', descKey: 'home.learning.jaDesc', route: '/learn/alphabet', color: '#FF6B45' },
  { titleKey: 'home.learning.alphabet', descKey: 'home.learning.alphabetDesc', route: '/learn/alphabet', color: '#10B981' },
  { titleKey: 'home.learning.grammar', descKey: 'home.learning.grammarDesc', route: '/learn/grammar', color: '#3B82F6' },
  { titleKey: 'home.learning.flashcards', descKey: 'home.learning.flashcardsDesc', route: '/learn/flashcards', color: '#F59E0B' },
]

async function loadDueCount() {
  if (!userStore.isLoggedIn.value) return
  try {
    const decks = await listDecks()
    dueCount.value = decks.reduce((sum, d) => sum + (d.due_cards || 0), 0)
  } catch { /* ignore */ }
}

onMounted(loadDueCount)

import { scenes as allScenes } from '@/data/scenes'
const scenes = allScenes.slice(0, 8)

function startLearning() {
  if (userStore.isLoggedIn.value) {
    router.push('/scenes')
  } else {
    router.push('/login')
  }
}

function goScene(_key: string) {
  if (!userStore.isLoggedIn.value) {
    router.push('/login')
    return
  }
  router.push('/scenes')
}
</script>

<style scoped>
.home-page {
  min-height: 100vh;
  background: var(--color-bg);
}

/* ── Hero Section ──────────────────────────────────── */
.hero {
  padding: 64px 24px 56px;
  border-bottom: 1px solid var(--color-border);
}
.hero__container {
  max-width: 720px;
  margin: 0 auto;
  text-align: center;
}
.hero__title {
  font-size: 42px;
  font-weight: 800;
  line-height: 1.2;
  margin-bottom: 16px;
  color: #0F172A;
  letter-spacing: -1px;
}
.hero__subtitle {
  font-size: 16px;
  color: #475569;
  margin-bottom: 32px;
  line-height: 1.6;
  max-width: 560px;
  margin-left: auto;
  margin-right: auto;
}
.hero__actions {
  display: flex;
  gap: 12px;
  justify-content: center;
}
.hero-primary-btn {
  height: 44px !important;
  padding: 0 28px !important;
  font-size: 15px !important;
  border-radius: 8px !important;
}
.hero-secondary-btn {
  height: 44px;
  padding: 0 24px;
  font-size: 15px;
  font-weight: 600;
  color: #334155;
  background: white;
  border: 1px solid #CBD5E1;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.15s ease;
}
.hero-secondary-btn:hover {
  background: #F8FAFC;
  border-color: #94A3B8;
  color: #0F172A;
}

/* ── Section Header ────────────────────────────────── */
.section-title {
  font-size: 24px;
  font-weight: 700;
  color: #0F172A;
  margin-bottom: 4px;
  letter-spacing: -0.4px;
  text-align: center;
}
.section-subtitle {
  font-size: 14px;
  color: #64748B;
  text-align: center;
  margin-bottom: 28px;
}

/* ── Learning Hub Section ──────────────────────────── */
.learning {
  padding: 48px 24px;
}
.learning__container {
  max-width: 960px;
  margin: 0 auto;
}
.due-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 18px;
  background: #FFF7ED;
  border: 1px solid #FFEDD5;
  border-radius: 8px;
  margin-bottom: 24px;
  cursor: pointer;
  font-size: 14px;
  color: #C2410C;
  transition: background 0.15s ease;
}
.due-banner:hover {
  background: #FFEDD5;
}
.due-banner strong {
  color: #EA580C;
}
.due-arrow {
  font-size: 13px;
  font-weight: 700;
  color: #EA580C;
  white-space: nowrap;
}
.learning__grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 14px;
}
.learn-card {
  padding: 22px 20px;
  background: white;
  border-radius: 10px;
  border: 1px solid var(--color-border);
  cursor: pointer;
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}
.learn-card:hover {
  border-color: #CBD5E1;
  box-shadow: var(--shadow-sm);
}
.learn-card h3 {
  font-size: 16px;
  font-weight: 700;
  color: #0F172A;
  margin: 0 0 6px;
}
.learn-card p {
  font-size: 13px;
  color: #64748B;
  margin: 0;
  line-height: 1.5;
}

/* ── Scenes Section ────────────────────────────────── */
.scenes {
  padding: 48px 24px 64px;
}
.scenes__container {
  max-width: 960px;
  margin: 0 auto;
}
.scenes__grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(210px, 1fr));
  gap: 14px;
}
.scene-card {
  padding: 20px;
  background: white;
  border-radius: 10px;
  border: 1px solid var(--color-border);
  cursor: pointer;
  display: flex;
  flex-direction: column;
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}
.scene-card:hover {
  border-color: #CBD5E1;
  box-shadow: var(--shadow-sm);
}
.scene-card__icon {
  font-size: 28px;
  margin-bottom: 10px;
}
.scene-card h3 {
  font-size: 16px;
  font-weight: 700;
  color: #0F172A;
  margin-bottom: 4px;
}
.scene-card p {
  font-size: 13px;
  color: #64748B;
  line-height: 1.5;
  margin: 0;
}

@media (max-width: 768px) {
  .hero {
    padding: 40px 20px 36px;
  }
  .hero__title {
    font-size: 30px;
  }
  .hero__subtitle {
    font-size: 14px;
  }
  .hero__actions {
    flex-direction: column;
  }
  .learning, .scenes {
    padding: 36px 16px;
  }
  .learning__grid, .scenes__grid {
    grid-template-columns: 1fr;
  }
  .due-banner {
    flex-direction: column;
    align-items: flex-start;
    gap: 4px;
  }
}
</style>
