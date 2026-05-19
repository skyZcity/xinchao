import api from './index'

export interface StatsSummary {
  today: {
    conversations: number
    messages: number
    vocabulary: number
    streak: number
  }
  total: {
    conversations: number
    messages: number
    vocabulary: number
    streak: number
  }
}

export interface DailyStats {
  id: number
  user_id: number
  stat_date: string
  conversation_count: number
  message_count: number
  vocabulary_count: number
  streak_days: number
}

export function getStatsSummary() {
  return api.get<any, { code: number; data: StatsSummary }>('/stats/summary')
}

export function getDailyStats(days = 7) {
  return api.get<any, { code: number; data: DailyStats[] }>('/stats/daily', {
    params: { days },
  })
}