<template>
  <div class="daily-tasks-page">
    <AppHeader />
    <div class="tasks-content">
      <h1>每日任务</h1>

      <div class="points-card">
        <div class="points-info">
          <div class="points-level">Lv.{{ userPoints.level }}</div>
          <div class="points-total">{{ userPoints.total_points }} 积分</div>
        </div>
        <div class="points-progress">
          <el-progress
            :percentage="levelProgress"
            :stroke-width="8"
            :show-text="false"
            color="#10B981"
          />
          <div class="progress-text">距下一级还需 {{ pointsToNext }} 积分</div>
        </div>
      </div>

      <div class="tasks-section">
        <h2>今日任务</h2>
        <div v-if="loading" v-loading="true" element-loading-text="加载中..." class="loading-container"></div>
        <div v-else class="task-list">
          <div
            v-for="task in tasks"
            :key="task.id"
            class="task-item"
            :class="{ 'task-completed': task.completed }"
          >
            <div class="task-icon">
              {{ task.completed ? '✅' : taskIcons[task.task_type] || '📋' }}
            </div>
            <div class="task-info">
              <div class="task-name">{{ taskNames[task.task_type] || task.task_type }}</div>
              <div class="task-progress">
                <el-progress
                  :percentage="Math.min(100, (task.progress / task.target) * 100)"
                  :stroke-width="6"
                  :show-text="false"
                  :color="task.completed ? '#10B981' : '#3B82F6'"
                />
                <span class="progress-label">{{ task.progress }}/{{ task.target }}</span>
              </div>
            </div>
            <div class="task-reward">
              +{{ task.reward }}
            </div>
          </div>
        </div>
      </div>

      <div class="achievements-section">
        <h2>成就</h2>
        <div v-if="achievements.length === 0" class="empty-achievements">
          继续学习解锁成就徽章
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
      </div>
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
  background: var(--color-bg);
}
.tasks-content {
  max-width: 600px;
  margin: 0 auto;
  padding: 40px 24px;
}
.tasks-content h1 {
  font-size: 28px;
  margin-bottom: 24px;
}
.points-card {
  background: linear-gradient(135deg, #10B981, #059669);
  border-radius: 16px;
  padding: 24px;
  color: white;
  margin-bottom: 32px;
}
.points-info {
  display: flex;
  align-items: baseline;
  gap: 12px;
  margin-bottom: 16px;
}
.points-level {
  font-size: 32px;
  font-weight: 700;
}
.points-total {
  font-size: 16px;
  opacity: 0.9;
}
.points-progress {
  position: relative;
}
.progress-text {
  font-size: 12px;
  opacity: 0.8;
  margin-top: 8px;
}
.tasks-section h2,
.achievements-section h2 {
  font-size: 20px;
  margin-bottom: 16px;
}
.task-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-bottom: 32px;
}
.task-item {
  display: flex;
  align-items: center;
  gap: 12px;
  background: white;
  padding: 16px;
  border-radius: 12px;
  transition: all 0.2s;
}
.task-completed {
  opacity: 0.7;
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
  font-weight: 500;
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
  color: var(--color-text-secondary);
  white-space: nowrap;
}
.task-reward {
  font-size: 14px;
  font-weight: 600;
  color: #10B981;
}
.loading-container {
  min-height: 200px;
  text-align: center;
  padding: 40px 0;
  color: var(--color-text-secondary);
}
.empty-achievements {
  text-align: center;
  padding: 40px 0;
  color: var(--color-text-secondary);
}
.achievement-list {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}
.achievement-item {
  display: flex;
  align-items: center;
  gap: 8px;
  background: white;
  padding: 12px 16px;
  border-radius: 12px;
  min-width: 200px;
}
.achievement-icon {
  font-size: 28px;
}
.achievement-name {
  font-size: 14px;
  font-weight: 500;
}
.achievement-desc {
  font-size: 12px;
  color: var(--color-text-secondary);
}

@media (max-width: 768px) {
  .tasks-content {
    padding: 24px 16px;
  }
  .tasks-content h1 {
    font-size: 22px;
  }
  .points-level {
    font-size: 24px;
  }
  .achievement-item {
    min-width: 150px;
  }
  .achievement-list {
    gap: 8px;
  }
}
</style>
