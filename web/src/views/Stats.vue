<template>
  <div class="stats-page">
    <AppHeader />
    <div class="stats-content">
      <div class="page-header">
        <h1>📊 学习记录</h1>
        <p class="page-desc">坚持学习，每天进步一点点</p>
      </div>

      <div v-if="loading" v-loading="true" element-loading-text="加载中..." class="loading-container"></div>

      <template v-else>
        <!-- Today's Stats -->
        <section class="stats-section">
          <h2>今日学习</h2>
          <div class="stats-cards">
            <div class="stat-card stat-card--blue">
              <div class="stat-card__icon">💬</div>
              <div class="stat-value">{{ summary?.today.conversations || 0 }}</div>
              <div class="stat-label">对话数</div>
            </div>
            <div class="stat-card stat-card--green">
              <div class="stat-card__icon">📨</div>
              <div class="stat-value">{{ summary?.today.messages || 0 }}</div>
              <div class="stat-label">消息数</div>
            </div>
            <div class="stat-card stat-card--purple">
              <div class="stat-card__icon">📝</div>
              <div class="stat-value">{{ summary?.today.vocabulary || 0 }}</div>
              <div class="stat-label">新单词</div>
            </div>
            <div class="stat-card stat-card--orange">
              <div class="stat-card__icon">🔥</div>
              <div class="stat-value">{{ summary?.today.streak || 0 }}</div>
              <div class="stat-label">连续天数</div>
            </div>
          </div>
        </section>

        <!-- Total Stats -->
        <section class="stats-section">
          <h2>累计学习</h2>
          <div class="stats-cards">
            <div class="stat-card stat-card--outline">
              <div class="stat-value">{{ summary?.total.conversations || 0 }}</div>
              <div class="stat-label">总对话</div>
            </div>
            <div class="stat-card stat-card--outline">
              <div class="stat-value">{{ summary?.total.messages || 0 }}</div>
              <div class="stat-label">总消息</div>
            </div>
            <div class="stat-card stat-card--outline">
              <div class="stat-value">{{ summary?.total.vocabulary || 0 }}</div>
              <div class="stat-label">总单词</div>
            </div>
          </div>
        </section>

        <!-- 7-Day Chart -->
        <section class="stats-section">
          <h2>📈 近 7 天学习</h2>
          <div class="chart-container">
            <div class="chart-bar" v-for="(stat, idx) in dailyStats" :key="idx">
              <div class="chart-bar-inner" :style="{ height: getBarHeight(stat.message_count) }"></div>
              <div class="chart-label">{{ formatDate(stat.stat_date) }}</div>
              <div class="chart-count">{{ stat.message_count }}</div>
            </div>
          </div>
          <div class="chart-legend">
            <span>消息数</span>
            <span v-if="dailyStats.length > 0">
              最近 7 天共 {{ getTotalMessages() }} 条
            </span>
          </div>
        </section>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import AppHeader from '@/components/AppHeader.vue'
import { getStatsSummary, getDailyStats, type StatsSummary, type DailyStats } from '@/api/stats'

const summary = ref<StatsSummary | null>(null)
const dailyStats = ref<DailyStats[]>([])
const loading = ref(true)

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
}

function getBarHeight(count: number): string {
  const maxCount = Math.max(...dailyStats.value.map(s => s.message_count), 1)
  const pct = Math.max(10, (count / maxCount) * 100)
  return `${pct}%`
}

function formatDate(date: string): string {
  const d = new Date(date)
  return `${d.getMonth() + 1}/${d.getDate()}`
}

function getTotalMessages(): number {
  return dailyStats.value.reduce((sum, s) => sum + s.message_count, 0)
}

onMounted(() => {
  loadStats()
})
</script>

<style scoped>
.stats-page {
  min-height: 100vh;
  background: linear-gradient(180deg, #EFF6FF 0%, #F9FAFB 100%);
}
.stats-content {
  max-width: 800px;
  margin: 0 auto;
  padding: 40px 24px;
}
.page-header {
  margin-bottom: 32px;
  animation: fadeInUp 0.5s ease;
}
.page-header h1 {
  font-size: 32px;
  font-weight: 800;
  color: #1F2937;
  margin-bottom: 4px;
}
.page-desc {
  color: #9CA3AF;
  font-size: 14px;
}
@keyframes fadeInUp {
  from { opacity: 0; transform: translateY(16px); }
  to { opacity: 1; transform: translateY(0); }
}
.stats-section {
  margin-bottom: 36px;
  animation: fadeInUp 0.5s ease both;
}
.stats-section h2 {
  font-size: 18px;
  font-weight: 600;
  margin-bottom: 16px;
  color: #374151;
}
.stats-cards {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(140px, 1fr));
  gap: 12px;
}
.stat-card {
  background: white;
  border-radius: 16px;
  padding: 20px 16px;
  text-align: center;
  position: relative;
  overflow: hidden;
  transition: all 0.3s;
}
.stat-card:hover {
  transform: translateY(-3px);
  box-shadow: 0 8px 24px rgba(0,0,0,0.08);
}
.stat-card__icon {
  font-size: 24px;
  margin-bottom: 8px;
}
.stat-card--blue { border-bottom: 3px solid #3B82F6; }
.stat-card--green { border-bottom: 3px solid #10B981; }
.stat-card--purple { border-bottom: 3px solid #8B5CF6; }
.stat-card--orange { border-bottom: 3px solid #F97316; }
.stat-card--outline {
  border: 1px solid #E5E7EB;
  border-bottom: 3px solid #D1D5DB;
}
.stat-value {
  font-size: 32px;
  font-weight: 800;
  color: #1F2937;
  margin-bottom: 4px;
}
.stat-card--blue .stat-value { color: #3B82F6; }
.stat-card--green .stat-value { color: #10B981; }
.stat-card--purple .stat-value { color: #8B5CF6; }
.stat-card--orange .stat-value { color: #F97316; }
.stat-label {
  font-size: 13px;
  color: #9CA3AF;
}
.chart-container {
  display: flex;
  align-items: flex-end;
  gap: 8px;
  height: 180px;
  background: white;
  border-radius: 16px;
  padding: 20px 16px 12px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.06);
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
  max-width: 40px;
  background: linear-gradient(180deg, #3B82F6, #1D4ED8);
  border-radius: 6px 6px 0 0;
  min-height: 4px;
  transition: height 0.6s cubic-bezier(0.4, 0, 0.2, 1);
}
.chart-label {
  margin-top: 8px;
  font-size: 11px;
  color: #9CA3AF;
}
.chart-count {
  font-size: 11px;
  color: #6B7280;
  font-weight: 600;
}
.chart-legend {
  display: flex;
  justify-content: space-between;
  margin-top: 12px;
  font-size: 13px;
  color: #9CA3AF;
}

@media (max-width: 768px) {
  .stats-content {
    padding: 24px 16px;
  }
  .page-header h1 {
    font-size: 24px;
  }
  .stat-value {
    font-size: 24px;
  }
  .chart-container {
    height: 140px;
  }
}
</style>
