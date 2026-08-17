import api from './index'
import type { AIMessage } from './chat'

export interface VocabularyItem {
  id: number
  user_id: number
  vietnamese: string
  japanese?: string
  english?: string
  chinese_text: string
  pronunciation: string
  pronunciation_ja?: string
  pronunciation_en?: string
  furigana?: string
  pinyin?: string
  created_at: string
}

export function saveVocabulary(item: AIMessage) {
  return api.post<any, { code: number; data: VocabularyItem }>('/vocabulary', {
    vietnamese: item.vietnamese,
    japanese: item.japanese || '',
    english: item.english || '',
    chinese_text: item.chinese,
    pronunciation: item.pronunciation_vi || item.pronunciation || '',
    pronunciation_ja: item.pronunciation_ja || '',
    pronunciation_en: item.pronunciation_en || '',
    furigana: item.furigana || '',
    pinyin: item.pinyin || '',
  })
}

export function listVocabulary(limit = 200) {
  return api.get<any, { code: number; data: VocabularyItem[] }>('/vocabulary', {
    params: { limit },
  })
}
