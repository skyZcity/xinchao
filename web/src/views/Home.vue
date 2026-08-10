<template>
  <div class="home-page">
    <AppHeader />

    <!-- Hero Section -->
    <section class="hero">
      <div class="hero__container">
        <div class="hero__badge">
          <span class="badge-dot"></span>
          <span>{{ t('home.badge') }}</span>
        </div>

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

        <div class="hero__metrics">
          <div class="metric-item">
            <span class="metric-value">6+</span>
            <span class="metric-label">{{ t('home.metric.scenesLabel') }}</span>
          </div>
          <div class="metric-divider"></div>
          <div class="metric-item">
            <span class="metric-value">24/7</span>
            <span class="metric-label">{{ t('home.metric.aiLabel') }}</span>
          </div>
          <div class="metric-divider"></div>
          <div class="metric-item">
            <span class="metric-value">{{ t('home.metric.langs') }}</span>
            <span class="metric-label">{{ t('home.metric.langsLabel') }}</span>
          </div>
        </div>
      </div>
    </section>

    <!-- Features Section -->
    <section class="features">
      <div class="features__container">
        <div class="section-header">
          <span class="section-tag">CAPABILITIES</span>
          <h2 class="section-title">{{ t('home.features.title') }}</h2>
          <p class="section-subtitle">{{ t('home.features.subtitle') }}</p>
        </div>

        <div class="features__grid">
          <div
            v-for="f in features"
            :key="f.titleKey"
            class="feature-card hover-card"
          >
            <div class="feature-card__icon-wrap">
              <component :is="f.iconComponent" />
            </div>
            <h3>{{ t(f.titleKey) }}</h3>
            <p>{{ t(f.descKey) }}</p>
          </div>
        </div>
      </div>
    </section>

    <!-- Learning Hub Section -->
    <section class="learning">
      <div class="learning__container">
        <div class="section-header">
          <span class="section-tag">LEARNING</span>
          <h2 class="section-title">{{ t('home.learning.title') }}</h2>
          <p class="section-subtitle">{{ t('home.learning.subtitle') }}</p>
        </div>

        <!-- Due banner (logged-in users) -->
        <div v-if="userStore.isLoggedIn() && dueCount > 0" class="due-banner" @click="$router.push('/learn/flashcards')">
          <span class="due-icon">📚</span>
          <span>你有 <strong>{{ dueCount }}</strong> 张单词卡待复习</span>
          <span class="due-arrow">立即复习 →</span>
        </div>

        <div class="learning__grid">
          <div
            v-for="card in learningCards"
            :key="card.route"
            class="learn-card hover-card"
            :style="{ '--learn-color': card.color }"
            @click="$router.push(card.route)"
          >
            <div class="learn-card__accent"></div>
            <h3>{{ t(card.titleKey) }}</h3>
            <p>{{ t(card.descKey) }}</p>
            <span class="learn-arrow">
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
                <path d="M5 12h14M12 5l7 7-7 7"/>
              </svg>
            </span>
          </div>
        </div>
      </div>
    </section>

    <!-- Scenes Section -->
    <section class="scenes">
      <div class="scenes__container">
        <div class="section-header">
          <span class="section-tag">SCENARIOS</span>
          <h2 class="section-title">精选高频实战场景</h2>
          <p class="section-subtitle">根据目标灵活选择扮演角色，沉浸式实战演练</p>
        </div>

        <div class="scenes__grid">
          <div
            v-for="s in scenes"
            :key="s.name"
            class="scene-card hover-card"
            @click="goScene(s.key)"
          >
            <div class="scene-card__header">
              <span class="scene-card__icon">{{ s.icon }}</span>
              <span class="scene-card__tag">L{{ s.difficulty }} · 场景练习</span>
            </div>
            <h3>{{ s.name }}</h3>
            <p>{{ s.desc }}</p>
            <div class="scene-card__footer">
              <span class="scene-duration">{{ s.duration }}</span>
              <span class="scene-arrow">
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
                  <path d="M5 12h14M12 5l7 7-7 7"/>
                </svg>
              </span>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- CTA Section -->
    <section class="cta-section">
      <div class="cta-card">
        <h2>{{ t('home.cta.title') }}</h2>
        <p>{{ t('home.cta.desc') }}</p>
        <el-button type="primary" size="large" class="hero-primary-btn" @click="startLearning">
          {{ t('home.cta.btn') }}
        </el-button>
      </div>
    </section>

    <footer class="footer">
      <div class="footer__container">
        <p>{{ t('home.footer') }}</p>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { h, ref, onMounted } from 'vue'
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
  { titleKey: 'home.learning.ja', descKey: 'home.learning.jaDesc', route: '/learn/japanese', color: '#FF6B45' },
  { titleKey: 'home.learning.alphabet', descKey: 'home.learning.alphabetDesc', route: '/learn/alphabet', color: '#10B981' },
  { titleKey: 'home.learning.grammar', descKey: 'home.learning.grammarDesc', route: '/learn/grammar', color: '#3B82F6' },
  { titleKey: 'home.learning.flashcards', descKey: 'home.learning.flashcardsDesc', route: '/learn/flashcards', color: '#F59E0B' },
]

async function loadDueCount() {
  if (!userStore.isLoggedIn()) return
  try {
    const decks = await listDecks()
    dueCount.value = decks.reduce((sum, d) => sum + (d.due_cards || 0), 0)
  } catch { /* ignore */ }
}

onMounted(loadDueCount)

// SVG icons for feature items to replace emojis
const FeatureIcons = {
  aiChat: h('svg', { width: 24, height: 24, viewBox: '0 0 24 24', fill: 'none', stroke: '#F97316', 'stroke-width': 2 }, [
    h('path', { d: 'M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z' })
  ]),
  kb: h('svg', { width: 24, height: 24, viewBox: '0 0 24 24', fill: 'none', stroke: '#F97316', 'stroke-width': 2 }, [
    h('path', { d: 'M4 19.5A2.5 2.5 0 0 1 6.5 17H20' }),
    h('path', { d: 'M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z' })
  ]),
  mic: h('svg', { width: 24, height: 24, viewBox: '0 0 24 24', fill: 'none', stroke: '#F97316', 'stroke-width': 2 }, [
    h('path', { d: 'M12 1a3 3 0 0 0-3 3v8a3 3 0 0 0 6 0V4a3 3 0 0 0-3-3z' }),
    h('path', { d: 'M19 10v2a7 7 0 0 1-14 0v-2' }),
    h('line', { x1: 12, y1: 19, x2: 12, y2: 23 })
  ]),
  course: h('svg', { width: 24, height: 24, viewBox: '0 0 24 24', fill: 'none', stroke: '#F97316', 'stroke-width': 2 }, [
    h('path', { d: 'M22 10v6M2 10l10-5 10 5-10 5z' }),
    h('path', { d: 'M6 12v5c3 3 9 3 12 0v-5' })
  ]),
  task: h('svg', { width: 24, height: 24, viewBox: '0 0 24 24', fill: 'none', stroke: '#F97316', 'stroke-width': 2 }, [
    h('polyline', { points: '9 11 12 14 22 4' }),
    h('path', { d: 'M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11' })
  ]),
  audio: h('svg', { width: 24, height: 24, viewBox: '0 0 24 24', fill: 'none', stroke: '#F97316', 'stroke-width': 2 }, [
    h('polygon', { points: '11 5 6 9 2 9 2 15 6 15 11 19 11 5' }),
    h('path', { d: 'M19.07 4.93a10 10 0 0 1 0 14.14M15.54 8.46a5 5 0 0 1 0 7.07' })
  ])
}

const features = [
  { iconComponent: FeatureIcons.aiChat, titleKey: 'feat.aiChat', descKey: 'feat.aiChatDesc' },
  { iconComponent: FeatureIcons.kb, titleKey: 'feat.kb', descKey: 'feat.kbDesc' },
  { iconComponent: FeatureIcons.mic, titleKey: 'feat.mic', descKey: 'feat.micDesc' },
  { iconComponent: FeatureIcons.course, titleKey: 'feat.course', descKey: 'feat.courseDesc' },
  { iconComponent: FeatureIcons.task, titleKey: 'feat.task', descKey: 'feat.taskDesc' },
  { iconComponent: FeatureIcons.audio, titleKey: 'feat.audio', descKey: 'feat.audioDesc' },
]

import { scenes as allScenes } from '@/data/scenes'
const scenes = allScenes.slice(0, 8)

function startLearning() {
  if (userStore.isLoggedIn()) {
    router.push('/scenes')
  } else {
    router.push('/login')
  }
}

function goScene(_key: string) {
  if (!userStore.isLoggedIn()) {
    router.push('/login')
    return
  }
  router.push('/scenes')
}
</script>

<style scoped>
/* Staggered card entrance animation */
@keyframes cardEntrance {
  from { opacity: 0; transform: translateY(14px); }
  to   { opacity: 1; transform: translateY(0); }
}

.home-page {
  min-height: 100vh;
  background: var(--color-bg);
}

/* ── Hero Section ──────────────────────────────────── */
.hero {
  padding: 80px 24px 70px;
  background: radial-gradient(circle at 50% 0%, #FFF7ED 0%, #FAFAFA 70%);
  border-bottom: 1px solid var(--color-border);
}
.hero__container {
  max-width: 860px;
  margin: 0 auto;
  text-align: center;
}
.hero__badge {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  background: #FFFFFF;
  border: 1px solid #FFEDD5;
  padding: 6px 16px;
  border-radius: 9999px;
  font-size: 13px;
  font-weight: 600;
  color: #EA580C;
  margin-bottom: 28px;
  box-shadow: 0 1px 3px rgba(249, 115, 22, 0.08);
}
.badge-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #F97316;
}
.hero__title {
  font-size: 52px;
  font-weight: 800;
  line-height: 1.15;
  margin-bottom: 20px;
  color: #0F172A;
  letter-spacing: -1.2px;
}
.title-highlight {
  color: #F97316;
}
.hero__subtitle {
  font-size: 18px;
  color: #475569;
  margin-bottom: 36px;
  line-height: 1.6;
  max-width: 680px;
  margin-left: auto;
  margin-right: auto;
}
.hero__actions {
  display: flex;
  gap: 14px;
  justify-content: center;
  margin-bottom: 52px;
}
.hero-primary-btn {
  height: 48px !important;
  padding: 0 32px !important;
  font-size: 15px !important;
  border-radius: 10px !important;
}
.hero-secondary-btn {
  height: 48px;
  padding: 0 28px;
  font-size: 15px;
  font-weight: 600;
  color: #334155;
  background: white;
  border: 1px solid #CBD5E1;
  border-radius: 10px;
  cursor: pointer;
  transition: all 0.15s ease;
}
.hero-secondary-btn:hover {
  background: #F8FAFC;
  border-color: #94A3B8;
  color: #0F172A;
}
.hero__metrics {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 40px;
  padding: 16px 36px;
  background: white;
  border: 1px solid var(--color-border);
  border-radius: 14px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.04);
}
.metric-item {
  text-align: center;
}
.metric-value {
  display: block;
  font-size: 24px;
  font-weight: 800;
  color: #0F172A;
  letter-spacing: -0.5px;
}
.metric-label {
  font-size: 13px;
  color: #64748B;
  font-weight: 500;
}
.metric-divider {
  width: 1px;
  height: 32px;
  background: #E2E8F0;
}

/* ── Section Header ────────────────────────────────── */
.section-header {
  text-align: center;
  margin-bottom: 48px;
}
.section-tag {
  display: inline-block;
  font-size: 11px;
  font-weight: 800;
  letter-spacing: 1.5px;
  color: #EA580C;
  margin-bottom: 8px;
}
.section-title {
  font-size: 32px;
  font-weight: 800;
  color: #0F172A;
  margin-bottom: 8px;
  letter-spacing: -0.5px;
}
.section-subtitle {
  font-size: 15px;
  color: #64748B;
}

/* ── Features Section ──────────────────────────────── */
.features {
  padding: 80px 24px;
}
.features__container {
  max-width: 1140px;
  margin: 0 auto;
}
.features__grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
  gap: 24px;
}
.feature-card {
  padding: 32px;
  background: white;
  border-radius: 16px;
  border: 1px solid var(--color-border);
  animation: cardEntrance 0.45s ease both;
}
.feature-card:nth-child(1) { animation-delay: 0ms; }
.feature-card:nth-child(2) { animation-delay: 100ms; }
.feature-card:nth-child(3) { animation-delay: 200ms; }
.feature-card__icon-wrap {
  width: 48px;
  height: 48px;
  border-radius: 12px;
  background: #FFF7ED;
  border: 1px solid #FFEDD5;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 20px;
}
.feature-card h3 {
  font-size: 18px;
  font-weight: 700;
  margin-bottom: 8px;
  color: #0F172A;
}
.feature-card p {
  font-size: 14px;
  color: #64748B;
  line-height: 1.6;
}

/* ── Learning Hub Section ──────────────────────────── */
.learning {
  padding: 0 24px 80px;
}
.learning__container {
  max-width: 1140px;
  margin: 0 auto;
}
.due-banner {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 16px 24px;
  background: #FFF7ED;
  border: 1px solid #FFEDD5;
  border-radius: 14px;
  margin-bottom: 28px;
  cursor: pointer;
  font-size: 14px;
  color: #C2410C;
  transition: all 0.15s ease;
}
.due-banner:hover {
  background: #FFEDD5;
}
.due-banner strong {
  color: #EA580C;
}
.due-icon { font-size: 18px; }
.due-arrow {
  margin-left: auto;
  font-size: 13px;
  font-weight: 700;
  color: #EA580C;
  white-space: nowrap;
}
.learning__grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
  gap: 20px;
}
.learn-card {
  position: relative;
  padding: 28px 24px;
  background: white;
  border-radius: 16px;
  border: 1px solid var(--color-border);
  cursor: pointer;
  overflow: hidden;
  transition: all 0.25s cubic-bezier(0.4, 0, 0.2, 1);
  animation: cardEntrance 0.45s ease both;
}
.learn-card:nth-child(1) { animation-delay: 80ms; }
.learn-card:nth-child(2) { animation-delay: 160ms; }
.learn-card:nth-child(3) { animation-delay: 240ms; }
.learn-card:nth-child(4) { animation-delay: 320ms; }
.learn-card__accent {
  position: absolute;
  top: 0;
  left: 0;
  width: 4px;
  height: 100%;
  background: var(--learn-color);
  opacity: 0;
  transition: opacity 0.25s;
}
.learn-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.08);
  border-color: transparent;
}
.learn-card:hover .learn-card__accent {
  opacity: 1;
}
.learn-card h3 {
  font-size: 17px;
  font-weight: 700;
  color: #0F172A;
  margin: 0 0 8px;
}
.learn-card p {
  font-size: 13px;
  color: #64748B;
  margin: 0 0 16px;
  line-height: 1.6;
}
.learn-arrow {
  color: var(--learn-color);
  display: inline-flex;
  align-items: center;
  transition: transform 0.15s ease;
}
.learn-card:hover .learn-arrow {
  transform: translateX(4px);
}

/* ── Scenes Section ────────────────────────────────── */
.scenes {
  padding: 0 24px 80px;
}
.scenes__container {
  max-width: 1140px;
  margin: 0 auto;
}
.scenes__grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
}
.scene-card {
  padding: 24px;
  background: white;
  border-radius: 16px;
  border: 1px solid var(--color-border);
  cursor: pointer;
  display: flex;
  flex-direction: column;
  animation: cardEntrance 0.45s ease both;
}
.scene-card:nth-child(1) { animation-delay: 120ms; }
.scene-card:nth-child(2) { animation-delay: 200ms; }
.scene-card:nth-child(3) { animation-delay: 280ms; }
.scene-card:nth-child(4) { animation-delay: 360ms; }
.scene-card:nth-child(5) { animation-delay: 440ms; }
.scene-card:nth-child(6) { animation-delay: 520ms; }
.scene-card__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}
.scene-card__icon {
  font-size: 32px;
}
.scene-card__tag {
  font-size: 12px;
  font-weight: 600;
  color: #64748B;
  background: #F1F5F9;
  padding: 4px 8px;
  border-radius: 6px;
}
.scene-card h3 {
  font-size: 18px;
  font-weight: 700;
  color: #0F172A;
  margin-bottom: 6px;
}
.scene-card p {
  font-size: 13px;
  color: #64748B;
  line-height: 1.5;
  margin-bottom: 20px;
  flex: 1;
}
.scene-card__footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  border-top: 1px solid #F1F5F9;
  padding-top: 12px;
  font-size: 13px;
  color: #94A3B8;
}
.scene-arrow {
  color: #F97316;
  display: flex;
  align-items: center;
  transition: transform 0.15s ease;
}
.scene-card:hover .scene-arrow {
  transform: translateX(4px);
}

/* ── CTA Section ───────────────────────────────────── */
.cta-section {
  padding: 0 24px 80px;
}
.cta-card {
  max-width: 800px;
  margin: 0 auto;
  text-align: center;
  padding: 56px 40px;
  background: white;
  border: 1px solid var(--color-border);
  border-radius: 20px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.04);
}
.cta-card h2 {
  font-size: 28px;
  font-weight: 800;
  color: #0F172A;
  margin-bottom: 10px;
  letter-spacing: -0.5px;
}
.cta-card p {
  font-size: 16px;
  color: #64748B;
  margin-bottom: 28px;
}

/* ── Footer ────────────────────────────────────────── */
.footer {
  border-top: 1px solid var(--color-border);
  padding: 32px 24px;
  background: white;
  text-align: center;
  font-size: 13px;
  color: #94A3B8;
}

@media (max-width: 768px) {
  .hero {
    padding: 50px 20px 40px;
  }
  .hero__title {
    font-size: 36px;
  }
  .hero__subtitle {
    font-size: 15px;
  }
  .hero__actions {
    flex-direction: column;
  }
  .hero__metrics {
    flex-direction: column;
    gap: 16px;
  }
  .metric-divider {
    width: 40px;
    height: 1px;
  }
  .learning__grid {
    grid-template-columns: 1fr;
  }
  .due-banner {
    flex-wrap: wrap;
  }
  .due-arrow {
    margin-left: 0;
  }
}
</style>
