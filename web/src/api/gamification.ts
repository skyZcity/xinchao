import api from './index'

export interface DailyTask {
  id: number
  user_id: number
  task_date: string
  task_type: string
  target: number
  progress: number
  completed: boolean
  reward: number
}

export interface Achievement {
  id: number
  badge_type: string
  badge_name: string
  description: string
  earned_at: string
}

export interface UserPoints {
  user_id: number
  total_points: number
  level: number
}

export async function getDailyTasks(): Promise<{ code: number; data: DailyTask[] }> {
  return api.get('/gamification/tasks')
}

export async function getAchievements(): Promise<{ code: number; data: Achievement[] }> {
  return api.get('/gamification/achievements')
}

export async function getUserPoints(): Promise<{ code: number; data: UserPoints }> {
  return api.get('/gamification/points')
}
