<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { listGrammarPoints } from '@/api/learn'
import type { GrammarPoint } from '@/api/learn'

const route = useRoute()
const router = useRouter()
const lang = ref((route.query.lang as string) || 'vi')
const points = ref<GrammarPoint[]>([])
const loading = ref(true)
const activeLevel = ref('')
const activeTopic = ref('')
const activeJlpt = ref('')

const levels = ['beginner', 'intermediate', 'advanced']
const levelLabels: Record<string, string> = { beginner: '入门', intermediate: '进阶', advanced: '高级' }

const jlptLevels = ['N5', 'N4', 'N3', 'N2', 'N1']

function jlptColor(jlpt: string) {
  const map: Record<string, string> = { N5: '#10B981', N4: '#3B82F6', N3: '#F59E0B', N2: '#EF4444', N1: '#7C3AED' }
  return map[jlpt] || '#9CA3AF'
}

const topics = computed(() => {
  const set = new Set(points.value.map(p => p.topic))
  return Array.from(set)
})

const topicLabels: Record<string, string> = {
  // Vietnamese / English
  classifiers: '量词', tense: '时态', negation: '否定', 'question-words': '疑问词',
  'word-order': '语序', possession: '所属', plural: '复数', comparison: '比较',
  'modal-verbs': '情态动词', conjunctions: '连词', prepositions: '介词',
  // Japanese
  particles: '助词', adjectives: '形容词', counters: '计数', conditionals: '条件句',
  articles: '冠词', pronouns: '代词', politeness: '礼貌体', demonstratives: '指示词',
  'verb-forms': '动词变形', invitations: '邀请', experience: '经验', desire: '意愿',
  'giving-receiving': '授受', 'time-relations': '时间关系', 'simultaneous-actions': '同时动作',
  opinion: '意见', honorific: '敬语', transitivity: '自他动词', obligation: '义务',
  overview: '总览',
}

const filtered = computed(() => {
  let list = points.value
  if (activeLevel.value) list = list.filter(p => p.level === activeLevel.value)
  if (activeTopic.value) list = list.filter(p => p.topic === activeTopic.value)
  if (activeJlpt.value) list = list.filter(p => p.jlpt_level === activeJlpt.value)
  return list
})

function levelColor(level: string) {
  if (level === 'beginner') return '#10B981'
  if (level === 'intermediate') return '#F59E0B'
  return '#EF4444'
}

function goDetail(id: string) {
  router.push({ path: `/learn/grammar/${id}`, query: { lang: lang.value } })
}

async function loadData() {
  loading.value = true
  try {
    points.value = await listGrammarPoints(lang.value)
  } catch { points.value = [] }
  loading.value = false
}

onMounted(loadData)
</script>

<template>
  <div class="grammar-page">
    <div class="page-header">
      <button class="back-btn" @click="router.push({ path: '/learn', query: { lang: lang } })">← 返回学习中心</button>
      <h1 class="page-title">
        {{ lang === 'vi' ? '🇻🇳 越南语语法' : lang === 'ja' ? '🇯🇵 日语语法' : '🇬🇧 英语语法' }}
      </h1>
      <p class="page-desc">{{ points.length }} 个语法点，系统掌握核心结构</p>
    </div>

    <!-- Language switcher -->
    <div class="lang-tabs">
      <button
        v-for="l in [{code:'vi',label:'越南语'},{code:'ja',label:'日语'},{code:'en',label:'英语'}]"
        :key="l.code"
        class="lang-tab"
        :class="{ active: lang === l.code }"
        @click="lang = l.code; activeLevel = ''; activeTopic = ''; activeJlpt = ''; loadData()"
      >
        {{ l.label }}
      </button>
    </div>

    <!-- Filters -->
    <div class="filters">
      <div class="filter-group">
        <span class="filter-label">难度：</span>
        <button
          class="filter-btn"
          :class="{ active: activeLevel === '' }"
          @click="activeLevel = ''"
        >全部</button>
        <button
          v-for="lv in levels"
          :key="lv"
          class="filter-btn"
          :class="{ active: activeLevel === lv }"
          @click="activeLevel = lv"
        >
          {{ levelLabels[lv] || lv }}
        </button>
      </div>
      <div v-if="topics.length > 0" class="filter-group">
        <span class="filter-label">分类：</span>
        <button
          class="filter-btn"
          :class="{ active: activeTopic === '' }"
          @click="activeTopic = ''"
        >全部</button>
        <button
          v-for="tp in topics"
          :key="tp"
          class="filter-btn"
          :class="{ active: activeTopic === tp }"
          @click="activeTopic = tp"
        >
          {{ topicLabels[tp] || tp }}
        </button>
      </div>
      <!-- JLPT filter (Japanese only) -->
      <div v-if="lang === 'ja'" class="filter-group">
        <span class="filter-label">JLPT：</span>
        <button
          class="filter-btn"
          :class="{ active: activeJlpt === '' }"
          @click="activeJlpt = ''"
        >全部</button>
        <button
          v-for="jl in jlptLevels"
          :key="jl"
          class="filter-btn jlpt-filter"
          :class="{ active: activeJlpt === jl }"
          :style="activeJlpt === jl ? { borderColor: jlptColor(jl), color: jlptColor(jl), background: jlptColor(jl) + '08' } : {}"
          @click="activeJlpt = jl"
        >
          {{ jl }}
        </button>
      </div>
    </div>

    <div v-if="loading" class="loading">加载中...</div>

    <!-- Grammar list -->
    <div v-else class="grammar-list">
      <div
        v-for="point in filtered"
        :key="point.id"
        class="grammar-card"
        @click="goDetail(point.id)"
      >
        <div class="card-top">
          <span
            class="level-tag"
            :style="{ background: levelColor(point.level) + '18', color: levelColor(point.level) }"
          >
            {{ levelLabels[point.level] || point.level }}
          </span>
          <span v-if="point.jlpt_level" class="jlpt-tag" :style="{ background: jlptColor(point.jlpt_level) + '18', color: jlptColor(point.jlpt_level) }">
            {{ point.jlpt_level }}
          </span>
          <span class="topic-tag">{{ topicLabels[point.topic] || point.topic }}</span>
        </div>
        <h3 class="card-title">{{ point.title }}</h3>
        <p class="card-pattern">{{ point.pattern }}</p>
        <p class="card-examples">
          {{ point.examples?.[0]?.target || '' }}
          <span v-if="point.examples?.[0]?.chinese">→ {{ point.examples[0].chinese }}</span>
        </p>
      </div>

      <div v-if="filtered.length === 0" class="empty">
        <span class="empty-icon">📝</span>
        <p>暂无匹配的语法点</p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.grammar-page {
  max-width: 900px;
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

.back-btn {
  background: none;
  border: none;
  color: var(--color-primary);
  font-size: 14px;
  cursor: pointer;
  font-weight: 600;
  padding: 0;
  margin-bottom: 12px;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  transition: opacity 0.2s;
}
.back-btn:hover {
  opacity: 0.75;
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
  margin-bottom: 20px;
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

.filters {
  margin-bottom: 24px;
}

.filter-group {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 10px;
}

.filter-label {
  font-size: 13px;
  color: var(--color-text-secondary);
  flex-shrink: 0;
}

.filter-btn {
  padding: 5px 14px;
  border: 1px solid var(--color-border);
  border-radius: 8px;
  background: #fff;
  cursor: pointer;
  font-size: 12px;
  transition: all 0.2s;
}

.filter-btn.active {
  border-color: var(--color-primary);
  background: rgba(16, 185, 129, 0.08);
  color: var(--color-primary);
  font-weight: 600;
}

.jlpt-filter {
  font-weight: 800;
  font-size: 11px;
  padding: 5px 10px;
  transition: all 0.2s;
}

.loading {
  text-align: center;
  padding: 40px;
  color: var(--color-text-secondary);
}

.grammar-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 16px;
}

.grammar-card {
  padding: 20px;
  background: #fff;
  border-radius: 16px;
  border: 1px solid var(--color-border);
  cursor: pointer;
  transition: all 0.3s;
  animation: cardEntrance 0.35s ease both;
}
.grammar-card:nth-child(1)  { animation-delay: 0ms; }
.grammar-card:nth-child(2)  { animation-delay: 50ms; }
.grammar-card:nth-child(3)  { animation-delay: 100ms; }
.grammar-card:nth-child(4)  { animation-delay: 150ms; }
.grammar-card:nth-child(5)  { animation-delay: 200ms; }
.grammar-card:nth-child(6)  { animation-delay: 250ms; }
.grammar-card:nth-child(7)  { animation-delay: 300ms; }
.grammar-card:nth-child(8)  { animation-delay: 350ms; }
.grammar-card:nth-child(9)  { animation-delay: 400ms; }
.grammar-card:nth-child(10) { animation-delay: 450ms; }

@keyframes cardEntrance {
  from { opacity: 0; transform: translateY(8px); }
  to   { opacity: 1; transform: translateY(0); }
}

.grammar-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.1);
  border-color: transparent;
}

.card-top {
  display: flex;
  gap: 8px;
  margin-bottom: 10px;
}

.level-tag {
  font-size: 11px;
  font-weight: 600;
  padding: 3px 10px;
  border-radius: 6px;
}

.topic-tag {
  font-size: 11px;
  color: var(--color-text-secondary);
  padding: 3px 10px;
  border-radius: 6px;
  background: #F3F4F6;
}

.jlpt-tag {
  font-size: 11px;
  font-weight: 700;
  padding: 3px 8px;
  border-radius: 6px;
}

.card-title {
  font-size: 16px;
  font-weight: 700;
  color: var(--color-text);
  margin: 0 0 8px;
}

.card-pattern {
  font-size: 13px;
  color: #6D5CE7;
  font-family: monospace;
  margin: 0 0 8px;
  padding: 6px 10px;
  background: rgba(109, 92, 231, 0.06);
  border-radius: 8px;
}

.card-examples {
  font-size: 13px;
  color: var(--color-text-secondary);
  margin: 0;
}

.card-examples span {
  color: var(--color-text);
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
  .grammar-list {
    grid-template-columns: 1fr;
  }
}
</style>
