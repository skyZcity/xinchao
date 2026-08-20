<template>
  <div class="learn-page">
    <AppHeader />
    <div class="learn-container">
      <div class="learn-header">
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
      <div v-if="dueCount > 0" class="due-banner" @click="go('/learn/flashcards')">
        <span>有 <strong>{{ dueCount }}</strong> 张卡片待复习</span>
        <span class="due-action">复习 →</span>
      </div>
      <div v-if="grammarDueCount > 0" class="due-banner grammar-due-banner" @click="go('/learn/grammar/review')">
        <span>有 <strong>{{ grammarDueCount }}</strong> 个语法点待复习</span>
        <span class="due-action">复习 →</span>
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

      <!-- Learning path progress bar -->
      <div v-if="pathLoaded" class="path-section">
        <h3 class="path-section-title">🗺️ 学习路径</h3>
        <div class="path-steps">
          <div
            v-for="step in pathSteps"
            :key="step.key"
            class="path-step"
            :class="step.status"
            @click="$router.push(step.route)"
          >
            <div class="step-icon" :style="{ background: stepColor(step.status) }">
              {{ step.icon }}
            </div>
            <div class="step-info">
              <div class="step-title">{{ step.title }}</div>
              <div class="step-progress-bar">
                <div
                  class="step-progress-fill"
                  :style="{ width: step.progress + '%', background: stepColor(step.status) }"
                ></div>
              </div>
              <div class="step-status-text">
                {{ step.status === 'completed' ? '✅ 已完成' : step.status === 'in_progress' ? `进行中 ${step.progress}%` : '未开始' }}
              </div>
            </div>
          </div>
        </div>
        <div v-if="recommendation" class="path-recommendation" :style="{ borderLeftColor: recommendation.color }">
          <span class="rec-label" :style="{ color: recommendation.color }">下一步推荐</span>
          <span class="rec-title">{{ recommendation.title }}</span>
          <span class="rec-reason">{{ recommendation.reason }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import AppHeader from '@/components/AppHeader.vue'
import { listDecks, getDueGrammarPoints, getLearningPath } from '@/api/learn'
import type { ModuleProgress, Recommendation } from '@/api/learn'

const router = useRouter()
const language = ref('vi')
const dueCount = ref(0)
const grammarDueCount = ref(0)
const loading = ref(false)
const pathLoaded = ref(false)
const pathSteps = ref<ModuleProgress[]>([])
const recommendation = ref<Recommendation | null>(null)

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
  {
    key: 'mockexam',
    title: '📝 能力考模考',
    desc: 'JLPT N5-N4 / VSTEP A2-B1 全真模拟 · 计时作答 · 自动评分 · 错题本',
    route: '/learn/mock-exam',
  },
]

async function loadDueCount() {
  loading.value = true
  try {
    const decks = await listDecks(language.value)
    dueCount.value = decks.reduce((sum, d) => sum + (d.due_cards || 0), 0)
  } catch { /* ignore */ }
  try {
    const pts = await getDueGrammarPoints(language.value, 100)
    grammarDueCount.value = pts.length
  } catch { /* ignore */ }
  loading.value = false
}

async function loadPath() {
  try {
    const path = await getLearningPath()
    // Show only steps relevant to the current language plus conversation.
    pathSteps.value = path.completed_modules.filter(
      m => m.language === '' || m.language === language.value,
    )
    recommendation.value = path.recommended_next
  } catch { /* best-effort */ }
  pathLoaded.value = true
}

function switchLang(lang: string) {
  language.value = lang
  loadDueCount()
  loadPath()
}

function go(route: string) {
  router.push({ path: route, query: { lang: language.value } })
}

function stepColor(status: string): string {
  if (status === 'completed') return '#10B981'
  if (status === 'in_progress') return '#3B82F6'
  return '#CBD5E1'
}

onMounted(() => { loadDueCount(); loadPath() })
</script>

<style scoped>
.learn-page {
  min-height: 100vh;
  background: var(--color-bg);
}
.learn-container {
  max-width: 720px;
  margin: 0 auto;
  padding: 36px 24px 56px;
}
.learn-header {
  text-align: center;
  margin-bottom: 24px;
}
.page-title {
  font-size: 26px;
  font-weight: 700;
  color: #0F172A;
  margin: 0 0 6px;
  letter-spacing: -0.4px;
}
.page-desc {
  font-size: 14px;
  color: #64748B;
}

.lang-switcher {
  display: flex;
  gap: 8px;
  margin-bottom: 24px;
  justify-content: center;
}
.lang-btn {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 16px;
  border: 1px solid var(--color-border);
  border-radius: 6px;
  background: #FFFFFF;
  cursor: pointer;
  transition: all 0.15s ease;
  font-size: 13px;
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
  font-size: 10px;
  font-weight: 800;
  padding: 1px 4px;
  border-radius: 4px;
  background: #F1F5F9;
  color: #475569;
  letter-spacing: 0.5px;
}

.due-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 16px;
  background: #FFF7ED;
  border: 1px solid #FFEDD5;
  border-radius: 8px;
  cursor: pointer;
  margin-bottom: 24px;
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
.due-action {
  font-size: 13px;
  font-weight: 700;
  color: #EA580C;
  white-space: nowrap;
}

.grammar-due-banner {
  background: #F0FDF4;
  border-color: #BBF7D0;
  color: #15803D;
}
.grammar-due-banner:hover {
  background: #BBF7D0;
}
.grammar-due-banner strong {
  color: #166534;
}

.module-grid {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.module-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 18px 22px;
  background: #FFFFFF;
  border-radius: 10px;
  border: 1px solid var(--color-border);
  cursor: pointer;
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}
.module-card:hover {
  border-color: #CBD5E1;
  box-shadow: var(--shadow-sm);
}
.mod-main {
  flex: 1;
}
.mod-title {
  font-size: 16px;
  font-weight: 700;
  color: #0F172A;
  margin: 0 0 2px;
}
.mod-desc {
  font-size: 13px;
  color: #64748B;
  margin: 0;
}
.mod-arrow {
  font-size: 16px;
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
    font-size: 22px;
  }
  .module-card {
    padding: 14px 16px;
  }
}

/* ── Learning Path ─────────────────────────────────── */
.path-section {
  margin-top: 32px;
}
.path-section-title {
  font-size: 16px;
  font-weight: 700;
  color: #0F172A;
  margin-bottom: 14px;
}
.path-steps {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.path-step {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  background: white;
  border-radius: 10px;
  border: 1px solid var(--color-border);
  cursor: pointer;
  transition: all 0.15s ease;
  opacity: 0.6;
}
.path-step.in_progress, .path-step.completed {
  opacity: 1;
}
.path-step:hover {
  border-color: #CBD5E1;
  box-shadow: var(--shadow-sm);
}
.path-step.locked { cursor: default; }
.step-icon {
  width: 36px;
  height: 36px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 16px;
  font-weight: 800;
  color: white;
  flex-shrink: 0;
}
.step-info { flex: 1; min-width: 0; }
.step-title {
  font-size: 14px;
  font-weight: 700;
  color: #0F172A;
  margin-bottom: 4px;
}
.step-progress-bar {
  height: 4px;
  background: #E5E7EB;
  border-radius: 9999px;
  overflow: hidden;
  margin-bottom: 4px;
}
.step-progress-fill {
  height: 100%;
  border-radius: 9999px;
  transition: width 0.3s ease;
}
.step-status-text {
  font-size: 11px;
  color: #6B7280;
  font-weight: 500;
}
.path-recommendation {
  margin-top: 14px;
  padding: 12px 16px;
  background: white;
  border-radius: 10px;
  border: 1px solid #E5E7EB;
  border-left: 4px solid #6D5CE7;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.rec-label {
  font-size: 11px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}
.rec-title {
  font-size: 14px;
  font-weight: 700;
  color: #0F172A;
}
.rec-reason {
  font-size: 12px;
  color: #6B7280;
}
</style>
