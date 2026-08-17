<template>
  <div class="stats-page">
    <AppHeader />
    <div class="stats-content">
      <div class="page-header">
        <h1>学习记录</h1>
        <p class="page-desc">坚持学习，每天进步一点点</p>
      </div>

      <div v-if="loading" class="skeleton-section">
        <div class="skeleton-header"></div>
        <div class="skeleton-stats-grid">
          <div class="skeleton-stat-card" v-for="i in 4" :key="i"></div>
        </div>
        <div class="skeleton-header skeleton-header--sm"></div>
        <div class="skeleton-stats-grid">
          <div class="skeleton-stat-card" v-for="i in 3" :key="i"></div>
        </div>
        <div class="skeleton-header skeleton-header--sm"></div>
        <div class="skeleton-chart">
          <div class="skeleton-chart-bar" v-for="i in 7" :key="i"></div>
        </div>
      </div>

      <template v-else>
        <!-- Today's Stats -->
        <section class="stats-section">
          <h2>今日学习</h2>
          <div class="stats-cards">
            <div class="stat-card">
              <div class="stat-value">{{ summary?.today.conversations || 0 }}</div>
              <div class="stat-label">对话数</div>
            </div>
            <div class="stat-card">
              <div class="stat-value">{{ summary?.today.messages || 0 }}</div>
              <div class="stat-label">消息数</div>
            </div>
            <div class="stat-card">
              <div class="stat-value">{{ summary?.today.vocabulary || 0 }}</div>
              <div class="stat-label">新单词</div>
            </div>
            <div class="stat-card">
              <div class="stat-value">{{ summary?.today.streak || 0 }}</div>
              <div class="stat-label">连续天数</div>
            </div>
          </div>
        </section>

        <!-- Total Stats -->
        <section class="stats-section">
          <h2>累计学习</h2>
          <div class="stats-cards">
            <div class="stat-card stat-card--muted">
              <div class="stat-value">{{ summary?.total.conversations || 0 }}</div>
              <div class="stat-label">总对话</div>
            </div>
            <div class="stat-card stat-card--muted">
              <div class="stat-value">{{ summary?.total.messages || 0 }}</div>
              <div class="stat-label">总消息</div>
            </div>
            <div class="stat-card stat-card--muted">
              <div class="stat-value">{{ summary?.total.vocabulary || 0 }}</div>
              <div class="stat-label">总单词</div>
            </div>
          </div>
        </section>

        <!-- 7-Day Chart -->
        <section class="stats-section">
          <h2>近 7 天学习</h2>
          <div class="chart-container">
            <div class="chart-bar" v-for="(row, idx) in chartRows" :key="idx">
              <div class="chart-bar-inner" :style="{ height: row.barHeight }"></div>
              <div class="chart-label">{{ row.formattedDate }}</div>
              <div class="chart-count">{{ row.message_count }}</div>
            </div>
          </div>
          <div class="chart-legend">
            <span v-if="dailyStats.length > 0">
              最近 7 天共 {{ totalMessages }} 条
            </span>
          </div>
        </section>

        <!-- Weak-point analysis -->
        <section v-if="weakPoints.length > 0" class="stats-section weak-section">
          <h2>🎯 弱项分析与推荐</h2>
          <p class="weak-desc">AI 根据你的学习记录识别出以下薄弱环节，点击可直达对应练习</p>
          <div class="weak-grid">
            <div
              v-for="(wp, idx) in weakPoints"
              :key="idx"
              class="weak-card hover-card"
              @click="wp.recommended_grammar_id && $router.push(`/learn/grammar/${wp.recommended_grammar_id}`)"
            >
              <div class="weak-topic">{{ wp.topic }}</div>
              <p class="weak-desc-text">{{ wp.description || '该知识点需要加强练习' }}</p>
              <div v-if="wp.recommended_grammar_id" class="weak-action">
                练习该语法点 →
              </div>
            </div>
          </div>
        </section>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import AppHeader from '@/components/AppHeader.vue'
import { getStatsSummary, getDailyStats, type StatsSummary, type DailyStats } from '@/api/stats'
import { getLearningPath } from '@/api/learn'
import type { WeakPoint } from '@/api/learn'

const summary = ref<StatsSummary | null>(null)
const dailyStats = ref<DailyStats[]>([])
const loading = ref(true)
const weakPoints = ref<WeakPoint[]>([])

// Precompute the peak message count once per load so getBarHeight is O(1)
// instead of scanning the full array on every v-for iteration (O(n^2) total).
const maxMessageCount = computed(() =>
  Math.max(...dailyStats.value.map(s => s.message_count), 1)
)

const totalMessages = computed(() =>
  dailyStats.value.reduce((sum, s) => sum + s.message_count, 0)
)

// Enriched chart rows with bar height and formatted date precomputed so the
// v-for template never calls functions on every render — each row carries its
// derived values, turning per-frame work into a single computed pass.
type ChartRow = DailyStats & { barHeight: string; formattedDate: string }
const chartRows = computed<ChartRow[]>(() =>
  dailyStats.value.map(s => ({
    ...s,
    barHeight: `${Math.max(10, (s.message_count / maxMessageCount.value) * 100)}%`,
    formattedDate: (() => { const d = new Date(s.stat_date); return `${d.getMonth() + 1}/${d.getDate()}` })(),
  }))
)

async function loadStats() {
  loading.value = true
  try {
    const [summaryRes, dailyRes] = await Promise.all([
      getStatsSummary(),
      getDailyStats(),
    ])
    if (summaryRes.code === 0) {
      summary.value = summaryRes.data
    }
    if (dailyRes.code === 0) {
      dailyStats.value = dailyRes.data.reverse()
    }
  } catch (e) {
    ElMessage.error('加载学习记录失败')
  } finally {
    loading.value = false
  }
  // Weak-point analysis is best-effort and independent of the main stats.
  try {
    const path = await getLearningPath()
    weakPoints.value = path.weak_points
  } catch { /* ignore */ }
}

onMounted(() => {
  loadStats()
})
</script>

<style scoped>
.stats-page {
  min-height: 100vh;
  background: var(--color-bg);
}
.stats-content {
  max-width: 720px;
  margin: 0 auto;
  padding: 36px 24px;
}
.page-header {
  margin-bottom: 28px;
  text-align: center;
}
.page-header h1 {
  font-size: 26px;
  font-weight: 700;
  color: #1F2937;
  margin-bottom: 4px;
}
.page-desc {
  color: #9CA3AF;
  font-size: 14px;
}

/* Skeleton loading */
@keyframes shimmer {
  0% { background-position: -200% 0; }
  100% { background-position: 200% 0; }
}

.skeleton-section { animation: fadeInUp 0.3s ease; }

.skeleton-header {
  height: 24px;
  width: 40%;
  margin: 0 auto 20px;
  border-radius: 6px;
  background: linear-gradient(90deg, #F0F0F0 25%, #E0E0E0 50%, #F0F0F0 75%);
  background-size: 200% 100%;
  animation: shimmer 1.5s infinite;
}
.skeleton-header--sm { height: 18px; width: 30%; }

.skeleton-stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
  gap: 12px;
  margin-bottom: 32px;
}

.skeleton-stat-card {
  height: 80px;
  border-radius: 8px;
  background: linear-gradient(90deg, #F0F0F0 25%, #E0E0E0 50%, #F0F0F0 75%);
  background-size: 200% 100%;
  animation: shimmer 1.5s infinite;
}

.skeleton-chart {
  display: flex;
  align-items: flex-end;
  justify-content: space-around;
  height: 140px;
  padding: 0 8px;
  border-radius: 8px;
  background: #F9FAFB;
  border: 1px solid var(--color-border);
}

.skeleton-chart-bar {
  width: 28px;
  border-radius: 4px;
  background: linear-gradient(180deg, #E0E0E0 0%, #F0F0F0 100%);
  animation: shimmer 1.5s infinite;
}
.skeleton-chart-bar:nth-child(odd) { height: 60%; }
.skeleton-chart-bar:nth-child(even) { height: 80%; }
.stats-section {
  margin-bottom: 32px;
}
.stats-section h2 {
  font-size: 16px;
  font-weight: 600;
  margin-bottom: 12px;
  color: #374151;
}
.stats-cards {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(120px, 1fr));
  gap: 10px;
}
.stat-card {
  background: white;
  border-radius: 8px;
  padding: 16px 12px;
  text-align: center;
  border: 1px solid var(--color-border);
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}
.stat-card:hover {
  border-color: #CBD5E1;
  box-shadow: var(--shadow-sm);
}
.stat-card--muted .stat-value {
  color: #6B7280;
}
.stat-value {
  font-size: 28px;
  font-weight: 800;
  color: #1F2937;
  margin-bottom: 2px;
}
.stat-label {
  font-size: 12px;
  color: #9CA3AF;
}
.chart-container {
  display: flex;
  align-items: flex-end;
  gap: 6px;
  height: 140px;
  background: white;
  border-radius: 8px;
  padding: 16px 12px 8px;
  border: 1px solid var(--color-border);
}
.chart-bar {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  height: 100%;
  justify-content: flex-end;
}
.chart-bar-inner {
  width: 100%;
  max-width: 32px;
  background: var(--color-primary);
  border-radius: 4px 4px 0 0;
  min-height: 4px;
  transition: height 0.6s cubic-bezier(0.4, 0, 0.2, 1);
}
.chart-label {
  margin-top: 6px;
  font-size: 10px;
  color: #9CA3AF;
}
.chart-count {
  font-size: 10px;
  color: #6B7280;
  font-weight: 600;
}
.chart-legend {
  margin-top: 8px;
  font-size: 12px;
  color: #9CA3AF;
  text-align: center;
}

/* ── Weak-point analysis ───────────────────────────── */
.weak-section h2 { margin-bottom: 4px; }
.weak-desc {
  font-size: 13px;
  color: #6B7280;
  margin-bottom: 14px;
}
.weak-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 10px;
}
.weak-card {
  background: white;
  border-radius: 10px;
  padding: 16px;
  border: 1px solid #E5E7EB;
  border-left: 4px solid #EF4444;
  cursor: pointer;
  transition: all 0.15s ease;
}
.weak-card:hover {
  border-color: #CBD5E1;
  box-shadow: var(--shadow-sm);
}
.weak-topic {
  font-size: 15px;
  font-weight: 700;
  color: #0F172A;
  margin-bottom: 4px;
}
.weak-desc-text {
  font-size: 12px;
  color: #6B7280;
  margin: 0 0 8px;
  line-height: 1.5;
}
.weak-action {
  font-size: 12px;
  font-weight: 700;
  color: #6D5CE7;
}

@media (max-width: 768px) {
  .stats-content {
    padding: 24px 16px;
  }
  .page-header h1 {
    font-size: 22px;
  }
  .stat-value {
    font-size: 22px;
  }
  .chart-container {
    height: 120px;
  }
}
</style>
