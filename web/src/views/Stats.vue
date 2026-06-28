<template>
  <div class="stats-page">
    <AppHeader />
    <div class="stats-content">
      <h1>学习记录</h1>

      <div v-if="loading" v-loading="true" element-loading-text="加载中..." class="loading-container"></div>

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
            <div class="stat-card streak">
              <div class="stat-value">{{ summary?.today.streak || 0 }}</div>
              <div class="stat-label">连续天数</div>
              <span class="streak-fire">🔥</span>
            </div>
          </div>
        </section>

        <!-- Total Stats -->
        <section class="stats-section">
          <h2>累计学习</h2>
          <div class="stats-cards">
            <div class="stat-card">
              <div class="stat-value">{{ summary?.total.conversations || 0 }}</div>
              <div class="stat-label">总对话</div>
            </div>
            <div class="stat-card">
              <div class="stat-value">{{ summary?.total.messages || 0 }}</div>
              <div class="stat-label">总消息</div>
            </div>
            <div class="stat-card">
              <div class="stat-value">{{ summary?.total.vocabulary || 0 }}</div>
              <div class="stat-label">总单词</div>
            </div>
          </div>
        </section>

        <!-- 7-Day Chart -->
        <section class="stats-section">
          <h2>近7天学习</h2>
          <div class="chart-container">
            <div class="chart-bar" v-for="(stat, idx) in dailyStats" :key="idx">
              <div class="chart-bar-inner" :style="{ height: getBarHeight(stat.message_count) }"></div>
              <div class="chart-label">{{ formatDate(stat.stat_date) }}</div>
            </div>
          </div>
          <div class="chart-legend">
            <span>消息数</span>
            <span v-if="dailyStats.length > 0">
              最近7天共 {{ getTotalMessages() }} 条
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

async function loadData() {
  loading.value = true
  try {
    const [summaryRes, dailyRes] = await Promise.all([
      getStatsSummary(),
      getDailyStats(7),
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
  const height = (count / maxCount) * 100
  return `${Math.max(height, 5)}%`
}

function formatDate(dateStr: string): string {
  const date = new Date(dateStr)
  return `${date.getMonth() + 1}/${date.getDate()}`
}

function getTotalMessages(): number {
  return dailyStats.value.reduce((sum, s) => sum + s.message_count, 0)
}

onMounted(() => {
  loadData()
})
</script>

<style scoped>
.stats-page {
  min-height: 100vh;
  background: var(--color-bg);
}
.stats-content {
  max-width: 900px;
  margin: 0 auto;
  padding: 40px 24px;
}
.stats-content h1 {
  font-size: 28px;
  margin-bottom: 32px;
}
.loading-container {
  min-height: 200px;
  text-align: center;
  padding: 60px 0;
  color: var(--color-text-secondary);
}
.stats-section {
  margin-bottom: 40px;
}
.stats-section h2 {
  font-size: 18px;
  margin-bottom: 20px;
  color: var(--color-text);
}
.stats-cards {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(140px, 1fr));
  gap: 16px;
}
.stat-card {
  background: white;
  border-radius: 12px;
  padding: 24px 16px;
  text-align: center;
  box-shadow: 0 1px 3px rgba(0,0,0,0.08);
  position: relative;
}
.stat-value {
  font-size: 36px;
  font-weight: 700;
  color: var(--color-primary);
  margin-bottom: 8px;
}
.stat-label {
  font-size: 14px;
  color: var(--color-text-secondary);
}
.stat-card.streak .stat-value {
  color: #F59E0B;
}
.streak-fire {
  position: absolute;
  top: 8px;
  right: 8px;
  font-size: 20px;
}
.chart-container {
  display: flex;
  align-items: flex-end;
  gap: 12px;
  height: 200px;
  background: white;
  border-radius: 12px;
  padding: 20px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.08);
}
.chart-bar {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  height: 100%;
}
.chart-bar-inner {
  width: 100%;
  max-width: 40px;
  background: var(--color-primary);
  border-radius: 4px 4px 0 0;
  min-height: 4px;
  transition: height 0.3s ease;
}
.chart-label {
  margin-top: 8px;
  font-size: 12px;
  color: var(--color-text-secondary);
}
.chart-legend {
  display: flex;
  justify-content: space-between;
  margin-top: 12px;
  font-size: 14px;
  color: var(--color-text-secondary);
}

@media (max-width: 768px) {
  .stats-content {
    padding: 24px 16px;
  }
  .stats-content h1 {
    font-size: 22px;
  }
  .stat-value {
    font-size: 28px;
  }
  .chart-container {
    height: 150px;
  }
}
</style>