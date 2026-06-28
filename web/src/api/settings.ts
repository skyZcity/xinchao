import api from './index'

export interface LLMSettings {
  api_key: string
  base_url: string
  model: string
}

export function getLLMSettings() {
  return api.get<any, { code: number; data: LLMSettings }>('/settings/llm')
}

export function updateLLMSettings(data: LLMSettings) {
  return api.put<any, { code: number; data: LLMSettings }>('/settings/llm', data)
}
