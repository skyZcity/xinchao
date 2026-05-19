import api from './index'
import type { AIMessage } from './chat'

export interface VocabularyItem {
  id: number
  user_id: number
  vietnamese: string
  chinese_text: string
  pronunciation: string
  created_at: string
}

export function saveVocabulary(item: AIMessage) {
  return api.post<any, { code: number; data: VocabularyItem }>('/vocabulary', {
    vietnamese: item.vietnamese,
    chinese_text: item.chinese,
    pronunciation: item.pronunciation,
  })
}

export function listVocabulary(limit = 100) {
  return api.get<any, { code: number; data: VocabularyItem[] }>('/vocabulary', {
    params: { limit },
  })
}