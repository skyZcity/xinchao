<template>
  <div class="daily-tasks-page">
    <AppHeader />
    <div class="tasks-content">
      <div class="page-header">
        <h1>🎯 每日任务</h1>
        <p class="page-desc">完成任务获得积分，解锁成就徽章</p>
      </div>

      <!-- Points Card -->
      <div class="points-card">
        <div class="points-card__left">
          <div class="points-level">Lv.{{ userPoints.level }}</div>
          <div class="points-total">{{ userPoints.total_points }} 积分</div>
        </div>
        <div class="points-card__right">
          <div class="points-progress">
            <el-progress
              :percentage="levelProgress"
              :stroke-width="10"
              :show-text="false"
              color="rgba(255,255,255,0.9)"
            />
            <div class="progress-text">距下一级还需 {{ pointsToNext }} 积分</div>
          </div>
        </div>
      </div>

      <!-- Tasks -->
      <section class="tasks-section">
        <h2>📋 今日任务</h2>
        <div v-if="loading" v-loading="true" element-loading-text="加载中..." class="loading-container"></div>
        <div v-else class="task-list">
          <div
            v-for="task in tasks"
            :key="task.id"
            class="task-item"
            :class="{ 'task-completed': task.completed }"
          >
            <div class="task-icon">{{ task.completed ? '✅' : taskIcons[task.task_type] || '📋' }}</div>
            <div class="task-info">
              <div class="task-name">{{ taskNames[task.task_type] || task.task_type }}</div>
              <div class="task-progress">
                <el-progress
                  :percentage="Math.min(100, (task.progress / task.target) * 100)"
                  :stroke-width="8"
                  :show-text="false"
                  :color="task.completed ? '#10B981' : '#3B82F6'"
                />
                <span class="progress-label">{{ task.progress }}/{{ task.target }}</span>
              </div>
            </div>
            <div class="task-reward">+{{ task.reward }}</div>
          </div>
        </div>
      </section>

      <!-- Achievements -->
      <section class="achievements-section">
        <h2>🏆 成就</h2>
        <div v-if="achievements.length === 0" class="empty-achievements">
          <span class="empty-icon">🏅</span>
          <p>继续学习解锁成就徽章</p>
        </div>
        <div v-else class="achievement-list">
          <div
            v-for="achievement in achievements"
            :key="achievement.id"
            class="achievement-item"
          >
            <div class="achievement-icon">{{ badgeIcons[achievement.badge_type] || '🏆' }}</div>
            <div class="achievement-info">
              <div class="achievement-name">{{ achievement.badge_name }}</div>
              <div class="achievement-desc">{{ achievement.description }}</div>
            </div>
          </div>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import AppHeader from '@/components/AppHeader.vue'
import {
  getDailyTasks,
  getAchievements,
  getUserPoints,
  type DailyTask,
  type Achievement,
  type UserPoints,
} from '@/api/gamification'

const tasks = ref<DailyTask[]>([])
const achievements = ref<Achievement[]>([])
const userPoints = ref<UserPoints>({ user_id: 0, total_points: 0, level: 1 })
const loading = ref(true)

const taskNames: Record<string, string> = {
  send_messages: '发送消息',
  learn_vocabulary: '收藏生词',
  start_conversation: '开始对话',
  play_audio: '播放发音',
}

const taskIcons: Record<string, string> = {
  send_messages: '💬',
  learn_vocabulary: '📝',
  start_conversation: '🗣️',
  play_audio: '🔊',
}

const badgeIcons: Record<string, string> = {
  first_conversation: '🎉',
  vocabulary_collector: '📚',
  streak_3: '🔥',
  streak_7: '⭐',
  streak_30: '👑',
  message_100: '💯',
  message_500: '🏆',
  level_5: '📈',
  level_10: '🌟',
}

const pointsToNext = computed(() => {
  const level = userPoints.value.level
  const threshold = level * 50 + 100
  return Math.max(0, threshold - userPoints.value.total_points)
})

const levelProgress = computed(() => {
  const level = userPoints.value.level
  const threshold = level * 50 + 100
  const prevThreshold = (level - 1) * 50 + 100
  const progress = userPoints.value.total_points - prevThreshold
  const needed = threshold - prevThreshold
  return Math.min(100, Math.max(0, (progress / needed) * 100))
})

async function loadData() {
  loading.value = true
  try {
    const [tasksRes, achievementsRes, pointsRes] = await Promise.all([
      getDailyTasks(),
      getAchievements(),
      getUserPoints(),
    ])
    if (tasksRes.code === 0) tasks.value = tasksRes.data
    if (achievementsRes.code === 0) achievements.value = achievementsRes.data
    if (pointsRes.code === 0) userPoints.value = pointsRes.data
  } catch {
    ElMessage.error('加载任务数据失败')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadData()
})
</script>

<style scoped>
.daily-tasks-page {
  min-height: 100vh;
  background: linear-gradient(180deg, #FEF3C7 0%, #F9FAFB 100%);
}
.tasks-content {
  max-width: 600px;
  margin: 0 auto;
  padding: 40px 24px;
}
.page-header {
  margin-bottom: 28px;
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
/* Points Card */
.points-card {
  display: flex;
  align-items: center;
  gap: 24px;
  background: linear-gradient(135deg, #F59E0B, #D97706);
  border-radius: 20px;
  padding: 28px 24px;
  color: white;
  margin-bottom: 32px;
  box-shadow: 0 4px 14px rgba(245,158,11,0.3);
  animation: fadeInUp 0.5s ease 0.1s both;
}
.points-card__left {
  text-align: center;
  min-width: 80px;
}
.points-level {
  font-size: 36px;
  font-weight: 800;
  line-height: 1;
  margin-bottom: 4px;
}
.points-total {
  font-size: 13px;
  opacity: 0.9;
}
.points-card__right {
  flex: 1;
}
.progress-text {
  font-size: 12px;
  opacity: 0.8;
  margin-top: 8px;
}
/* Sections */
.tasks-section, .achievements-section {
  margin-bottom: 32px;
  animation: fadeInUp 0.5s ease 0.2s both;
}
.tasks-section h2, .achievements-section h2 {
  font-size: 18px;
  font-weight: 600;
  margin-bottom: 16px;
  color: #374151;
}
.task-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.task-item {
  display: flex;
  align-items: center;
  gap: 12px;
  background: white;
  padding: 16px;
  border-radius: 14px;
  border: 1px solid #F3F4F6;
  transition: all 0.3s;
}
.task-item:hover {
  box-shadow: 0 4px 12px rgba(0,0,0,0.06);
  border-color: #E5E7EB;
}
.task-completed {
  opacity: 0.6;
  background: #F9FAFB;
}
.task-icon {
  font-size: 24px;
  width: 40px;
  text-align: center;
}
.task-info {
  flex: 1;
}
.task-name {
  font-size: 14px;
  font-weight: 600;
  color: #374151;
  margin-bottom: 8px;
}
.task-progress {
  display: flex;
  align-items: center;
  gap: 8px;
}
.task-progress .el-progress {
  flex: 1;
}
.progress-label {
  font-size: 12px;
  color: #9CA3AF;
  white-space: nowrap;
}
.task-reward {
  font-size: 14px;
  font-weight: 700;
  color: #F59E0B;
  background: #FEF3C7;
  padding: 4px 10px;
  border-radius: 8px;
}
.loading-container {
  min-height: 200px;
}
.empty-achievements {
  text-align: center;
  padding: 40px 0;
  color: #9CA3AF;
}
.empty-icon {
  font-size: 48px;
  display: block;
  margin-bottom: 12px;
}
.achievement-list {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}
.achievement-item {
  display: flex;
  align-items: center;
  gap: 10px;
  background: white;
  padding: 14px 16px;
  border-radius: 14px;
  border: 1px solid #F3F4F6;
  min-width: 200px;
  transition: all 0.3s;
}
.achievement-item:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0,0,0,0.06);
}
.achievement-icon {
  font-size: 28px;
}
.achievement-name {
  font-size: 14px;
  font-weight: 600;
  color: #374151;
}
.achievement-desc {
  font-size: 12px;
  color: #9CA3AF;
}

@media (max-width: 768px) {
  .tasks-content {
    padding: 24px 16px;
  }
  .page-header h1 {
    font-size: 24px;
  }
  .points-card {
    flex-direction: column;
    text-align: center;
    gap: 16px;
  }
  .points-level {
    font-size: 28px;
  }
  .achievement-item {
    min-width: 150px;
  }
}
</style>
