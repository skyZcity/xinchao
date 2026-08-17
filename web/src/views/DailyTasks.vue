<template>
  <div class="daily-tasks-page">
    <AppHeader />
    <div class="tasks-content">
      <div class="page-header">
        <h1>每日任务</h1>
        <p class="page-desc">完成任务获得积分，解锁成就</p>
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
              :stroke-width="8"
              :show-text="false"
              color="rgba(255,255,255,0.9)"
            />
            <div class="progress-text">距下一级还需 {{ pointsToNext }} 积分</div>
          </div>
        </div>
      </div>

      <!-- Tasks -->
      <section class="tasks-section">
        <h2>今日任务</h2>
        <div v-if="loading" class="skeleton-task-list">
          <div class="skeleton-task-item" v-for="i in 4" :key="i">
            <div class="skeleton-task-icon"></div>
            <div class="skeleton-task-info">
              <div class="skeleton-task-name"></div>
              <div class="skeleton-task-progress"></div>
            </div>
            <div class="skeleton-task-reward"></div>
          </div>
        </div>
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
        <h2>成就</h2>
        <div v-if="achievements.length === 0" class="empty-achievements">
          <p>继续学习解锁成就</p>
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
  background: var(--color-bg);
}
.tasks-content {
  max-width: 560px;
  margin: 0 auto;
  padding: 32px 24px;
}
.page-header {
  margin-bottom: 24px;
  text-align: center;
}
.page-header h1 {
  font-size: 24px;
  font-weight: 700;
  color: #1F2937;
  margin-bottom: 4px;
}
.page-desc {
  color: #9CA3AF;
  font-size: 13px;
}

/* Skeleton loading */
@keyframes shimmer {
  0% { background-position: -200% 0; }
  100% { background-position: 200% 0; }
}

.skeleton-task-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.skeleton-task-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 14px;
  background: #fff;
  border-radius: 8px;
  border: 1px solid #F3F4F6;
}

.skeleton-task-icon {
  width: 32px;
  height: 32px;
  border-radius: 6px;
  background: linear-gradient(90deg, #F0F0F0 25%, #E0E0E0 50%, #F0F0F0 75%);
  background-size: 200% 100%;
  animation: shimmer 1.5s infinite;
  flex-shrink: 0;
}

.skeleton-task-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.skeleton-task-name {
  height: 14px;
  width: 60%;
  border-radius: 4px;
  background: linear-gradient(90deg, #F0F0F0 25%, #E0E0E0 50%, #F0F0F0 75%);
  background-size: 200% 100%;
  animation: shimmer 1.5s infinite;
}

.skeleton-task-progress {
  height: 8px;
  width: 100%;
  border-radius: 4px;
  background: linear-gradient(90deg, #F0F0F0 25%, #E0E0E0 50%, #F0F0F0 75%);
  background-size: 200% 100%;
  animation: shimmer 1.5s infinite;
}

.skeleton-task-reward {
  width: 40px;
  height: 22px;
  border-radius: 6px;
  background: linear-gradient(90deg, #F0F0F0 25%, #E0E0E0 50%, #F0F0F0 75%);
  background-size: 200% 100%;
  animation: shimmer 1.5s infinite;
  flex-shrink: 0;
}
.points-card {
  display: flex;
  align-items: center;
  gap: 20px;
  background: linear-gradient(135deg, #F59E0B, #D97706);
  border-radius: 12px;
  padding: 20px;
  color: white;
  margin-bottom: 24px;
  box-shadow: 0 2px 8px rgba(245,158,11,0.25);
}
.points-card__left {
  text-align: center;
  min-width: 70px;
}
.points-level {
  font-size: 28px;
  font-weight: 800;
  line-height: 1;
  margin-bottom: 2px;
}
.points-total {
  font-size: 12px;
  opacity: 0.9;
}
.points-card__right {
  flex: 1;
}
.progress-text {
  font-size: 11px;
  opacity: 0.8;
  margin-top: 6px;
}
/* Sections */
.tasks-section, .achievements-section {
  margin-bottom: 28px;
}
.tasks-section h2, .achievements-section h2 {
  font-size: 16px;
  font-weight: 600;
  margin-bottom: 12px;
  color: #374151;
}
.task-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.task-item {
  display: flex;
  align-items: center;
  gap: 10px;
  background: white;
  padding: 12px 14px;
  border-radius: 8px;
  border: 1px solid #F3F4F6;
  transition: all 0.2s;
}
.task-item:hover {
  box-shadow: var(--shadow-xs);
  border-color: #E5E7EB;
}
.task-completed {
  opacity: 0.55;
  background: #F9FAFB;
}
.task-icon {
  font-size: 20px;
  width: 32px;
  text-align: center;
  flex-shrink: 0;
}
.task-info {
  flex: 1;
}
.task-name {
  font-size: 13px;
  font-weight: 600;
  color: #374151;
  margin-bottom: 6px;
}
.task-progress {
  display: flex;
  align-items: center;
  gap: 6px;
}
.task-progress .el-progress {
  flex: 1;
}
.progress-label {
  font-size: 11px;
  color: #9CA3AF;
  white-space: nowrap;
}
.task-reward {
  font-size: 13px;
  font-weight: 700;
  color: #F59E0B;
  background: #FEF3C7;
  padding: 3px 8px;
  border-radius: 6px;
  flex-shrink: 0;
}
.loading-container {
  min-height: 200px;
}
.empty-achievements {
  text-align: center;
  padding: 32px 0;
  color: #9CA3AF;
  font-size: 14px;
}
.achievement-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.achievement-item {
  display: flex;
  align-items: center;
  gap: 8px;
  background: white;
  padding: 10px 12px;
  border-radius: 8px;
  border: 1px solid #F3F4F6;
  min-width: 160px;
  transition: all 0.2s;
}
.achievement-item:hover {
  box-shadow: var(--shadow-xs);
}
.achievement-icon {
  font-size: 22px;
}
.achievement-name {
  font-size: 13px;
  font-weight: 600;
  color: #374151;
}
.achievement-desc {
  font-size: 11px;
  color: #9CA3AF;
}

@media (max-width: 768px) {
  .tasks-content {
    padding: 24px 16px;
  }
  .page-header h1 {
    font-size: 20px;
  }
  .points-card {
    flex-direction: column;
    text-align: center;
    gap: 12px;
  }
  .points-level {
    font-size: 24px;
  }
  .achievement-item {
    min-width: 130px;
  }
}
</style>
