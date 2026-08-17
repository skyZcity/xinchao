import api from './index'

export interface Correction {
  original: string
  corrected: string
  explanation: string
}

export interface AIMessage {
  vietnamese: string
  japanese?: string
  english?: string
  chinese: string
  pronunciation?: string
  pronunciation_vi?: string
  pronunciation_ja?: string
  pronunciation_en?: string
  furigana?: string
  pinyin?: string
  explanation: string
  grammar: string
  next_question: string
  correction?: Correction
}

export interface Message {
  id: number
  conversation_id: number
  role: 'user' | 'assistant' | 'system'
  content: string
  created_at: string
}

export interface Conversation {
  id: number
  user_id: number
  title: string
  scene: string
  created_at: string
  updated_at: string
}

export interface ConversationDetail {
  id: number
  scene: string
  title: string
  messages: Message[]
}

export function createConversation(scene: string) {
  return api.post<any, { code: number; data: Conversation }>('/chat/session', { scene })
}

export function sendMessage(conversationId: number, message: string) {
  return api.post<any, { code: number; data: AIMessage }>('/chat/send', {
    conversation_id: conversationId,
    message,
  })
}

export function getConversation(id: number, options?: { signal?: AbortSignal }) {
  return api.get<any, { code: number; data: ConversationDetail }>(`/chat/conversation/${id}`, {
    signal: options?.signal,
  })
}

export function listConversations(limit = 20) {
  return api.get<any, { code: number; data: Conversation[] }>('/chat/conversations', {
    params: { limit },
  })
}
