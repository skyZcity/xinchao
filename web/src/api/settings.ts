import api from './index'

export interface LLMSettings {
  api_key: string
  base_url: string
  model: string
  has_api_key?: boolean
  api_key_masked?: string
}

export function getLLMSettings() {
  return api.get<any, { code: number; data: LLMSettings }>('/settings/llm')
}

export function updateLLMSettings(data: LLMSettings) {
  return api.put<any, { code: number; data: LLMSettings }>('/settings/llm', data)
}
