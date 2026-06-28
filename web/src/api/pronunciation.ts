import api from './index'

export interface ToneError {
  char: string
  expected_tone: string
  recognized_tone: string
}

export interface ToneAnalysis {
  score: number
  errors: ToneError[]
  summary: string
}

export interface WordDetail {
  type: 'correct' | 'replace' | 'missing' | 'extra'
  expected: string
  recognized: string
}

export interface WordAnalysis {
  score: number
  details: WordDetail[]
}

export interface ScoreBreakdown {
  char_score: number
  tone_score: number
  word_score: number
}

export interface PronunciationScore {
  score: number
  expected: string
  recognized: string
  feedback: string
  details: Array<{
    type: 'correct' | 'replace' | 'missing' | 'extra'
    expected: string
    recognized: string
  }>
  tone_analysis?: ToneAnalysis
  word_analysis?: WordAnalysis
  breakdown?: ScoreBreakdown
}

export async function scorePronunciation(expectedText: string, userText: string): Promise<{ code: number; data: PronunciationScore }> {
  return api.post('/pronunciation/score', { expected_text: expectedText, user_text: userText })
}

export async function evaluatePronunciation(audioBlob: Blob, expectedText: string): Promise<{ code: number; data: PronunciationScore }> {
  const formData = new FormData()
  formData.append('audio', audioBlob, 'audio.wav')
  formData.append('expected_text', expectedText)
  return api.post('/pronunciation/evaluate', formData)
}
