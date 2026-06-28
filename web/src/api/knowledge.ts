import api from './index'

export interface KnowledgeSource {
  id: number
  user_id: number
  title: string
  description: string
  source_type: string
  language: string
  chunk_count: number
  created_at: string
}

export interface KnowledgeChunk {
  content: string
  score: number
  source_id: number
}

export async function createKnowledgeSource(data: {
  title: string
  description?: string
  source_type?: string
  language?: string
}): Promise<{ code: number; data: KnowledgeSource }> {
  return api.post('/knowledge/sources', data)
}

export async function listKnowledgeSources(): Promise<{ code: number; data: KnowledgeSource[] }> {
  return api.get('/knowledge/sources')
}

export async function getKnowledgeSource(id: number): Promise<{ code: number; data: KnowledgeSource }> {
  return api.get(`/knowledge/sources/${id}`)
}

export async function deleteKnowledgeSource(id: number): Promise<{ code: number; data: { message: string } }> {
  return api.delete(`/knowledge/sources/${id}`)
}

export async function importKnowledgeContent(sourceId: number, content: string): Promise<{ code: number; data: { message: string } }> {
  return api.post('/knowledge/import', { source_id: sourceId, content })
}

export async function searchKnowledge(query: string, limit?: number): Promise<{ code: number; data: KnowledgeChunk[] }> {
  return api.post('/knowledge/search', { query, limit: limit || 5 })
}
