import api from './index'

export interface Lesson {
  title: string
  vietnamese: string
  chinese: string
  pronunciation: string
  grammar_note: string
  example_sentences: Array<{
    vietnamese: string
    chinese: string
    pronunciation: string
  }>
  practice_questions: string[]
}

export interface Course {
  topic: string
  level: string
  lessons: Lesson[]
}

export async function generateCourse(topic: string, level?: string, lessonCount?: number): Promise<{ code: number; data: { course: Course } }> {
  return api.post('/course/generate', {
    topic,
    level: level || 'beginner',
    lesson_count: lessonCount || 5,
  })
}
