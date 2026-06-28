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

export async function importKnowledgeFromPDF(sourceId: number, file: File): Promise<{ code: number; data: { message: string; text_length: number } }> {
  const formData = new FormData()
  formData.append('source_id', String(sourceId))
  formData.append('file', file)
  return api.post('/knowledge/import-pdf', formData)
}

export async function importKnowledgeFromURL(sourceId: number, url: string): Promise<{ code: number; data: { message: string; text_length: number } }> {
  const formData = new FormData()
  formData.append('source_id', String(sourceId))
  formData.append('url', url)
  return api.post('/knowledge/import-url', formData)
}

export interface KnowledgeStats {
  total_sources: number
  total_chunks: number
  sources: KnowledgeSource[]
}

export async function getKnowledgeStats(): Promise<{ code: number; data: KnowledgeStats }> {
  return api.get('/knowledge/stats')
}
