import api from './index'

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
