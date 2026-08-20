import request from './index'

// --- Types ---

export interface ExamSpec {
  exam_type: string       // "jlpt" | "vstep"
  level: string           // "N5" | "N4" | "A2" | "B1"
  language: string        // "ja" | "vi"
  display_name: string
  description: string
  sections: string[]      // section keys
  duration_min: number
}

export interface ExamSectionMeta {
  name: string
  label: string
  count: number
}

export interface Question {
  id: string
  type: string            // vocab | grammar | reading | listening
  question: string
  options: string[]
  answer: string
  explanation: string
  source_id: string
  jlpt_level: string
  topic: string
}

export interface WrongQuestion {
  question_id: string
  type: string
  question: string
  correct_answer: string
  user_answer: string
  explanation: string
  jlpt_level: string
  topic: string
}

export interface ExamResult {
  session_id: number
  exam_type: string
  level: string
  total_questions: number
  correct_count: number
  score_percent: number
  section_scores: Record<string, string>   // "vocab": "7/12"
  weak_points: { section: string; label: string; score: string; percent: number }[]
  wrong_questions: WrongQuestion[]
}

// --- API ---

export function getExamCatalog(): Promise<{ exams: ExamSpec[] }> {
  return request.get('/mockexam/catalog').then(r => r.data)
}

export function startExam(examType: string, level: string): Promise<{
  session_id: number
  exam_type: string
  level: string
  language: string
  duration_min: number
  total_questions: number
  sections: ExamSectionMeta[]
}> {
  return request.post('/mockexam/start', { exam_type: examType, level }).then(r => r.data)
}

export function getSection(sessionId: number, section: string): Promise<{
  session_id: number
  section: string
  label: string
  questions: Question[]
  count: number
}> {
  return request.get(`/mockexam/${sessionId}/section/${section}`).then(r => r.data)
}

export function submitExam(sessionId: number, answers: Record<string, string>): Promise<ExamResult> {
  return request.post(`/mockexam/${sessionId}/submit`, { answers }).then(r => r.data)
}

export function getWrongNotebook(): Promise<{ wrong_answers: any[]; count: number }> {
  return request.get('/mockexam/wrong').then(r => r.data)
}

export function getExamHistory(): Promise<{ sessions: any[]; count: number }> {
  return request.get('/mockexam/history').then(r => r.data)
}
