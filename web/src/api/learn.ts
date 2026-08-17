import request from './index'
import {
  cacheDecks, cacheCards, cacheGrammarPoints,
  getDecksFromCache, getCardsFromCache, getGrammarFromCache,
  fetchWithOfflineFallback,
} from '@/utils/offline'

// --- Phonetics ---

export interface Letter {
  char: string
  romanization: string
  ipa: string
  audio_key: string
  stroke_url?: string
  group: string
  sort_order: number
}

export interface Tone {
  number: number
  name: string
  diacritic: string
  description: string
  example_word: string
  example_ipa: string
  audio_key: string
  sort_order: number
}

export interface Category {
  key: string
  name: string
  description: string
  items: Letter[] | Tone[]
}

export function getAlphabet(lang: string): Promise<Category> {
  return request.get(`/phonetics/${lang}/alphabet`).then(r => r.data)
}

export function getTones(lang: string): Promise<Category> {
  return request.get(`/phonetics/${lang}/tones`).then(r => r.data)
}

export function getKana(lang: string, script: string): Promise<Category> {
  return request.get(`/phonetics/${lang}/kana/${script}`).then(r => r.data)
}

// --- Grammar ---

export interface GrammarExample {
  target: string
  chinese: string
  pinyin: string
  audio_key: string
}

export interface GrammarPoint {
  id: string
  language: string
  title: string
  level: string
  jlpt_level?: string
  topic: string
  explanation: string
  pattern: string
  examples: GrammarExample[]
  notes: string
  related_ids: string[]
  sort_order: number
}

export function listGrammarPoints(lang: string, level?: string, topic?: string): Promise<GrammarPoint[]> {
  const network = () => request.get(`/grammar/${lang}/points`, { params: { level, topic } }).then(r => r.data)
  return fetchWithOfflineFallback(
    network,
    () => getGrammarFromCache() as Promise<GrammarPoint[] | null>,
    (data) => cacheGrammarPoints(data),
  )
}

export function getGrammarPoint(lang: string, id: string): Promise<GrammarPoint> {
  return request.get(`/grammar/${lang}/points/${id}`).then(r => r.data)
}

export interface Exercise {
  type: 'fill_blank' | 'sentence_build' | 'error_correction'
  question: string
  options: string[]
  answer: string
  explanation: string
}

export function generateExercises(lang: string, grammarId: string): Promise<{ exercises: Exercise[] }> {
  return request.post(`/grammar/${lang}/exercises`, { grammar_id: grammarId }).then(r => r.data)
}

// --- Flashcards ---

export interface FlashcardDeck {
  id: number
  title: string
  language: string
  description: string
  is_prebuilt: boolean
  sort_order: number
  total_cards: number
  learned_cards: number
  due_cards: number
}

export interface StudyCard {
  id: number
  deck_id: number
  front_text: string
  back_text: string
  pronunciation: string
  ipa: string
  furigana: string
  pinyin: string
  example_sentence: string
  example_translation: string
  sort_order: number
}

export interface ReviewCard {
  id: number
  deck_id: number
  front_text: string
  back_text: string
  pronunciation: string
  ipa: string
  furigana: string
  pinyin: string
  example_sentence: string
  example_translation: string
  ease_factor: number
  interval: number
  repetitions: number
  next_review: string
  last_review: string
}

export interface DeckStats {
  deck_id: number
  total_cards: number
  learned_cards: number
  due_cards: number
  new_cards: number
}

export function listDecks(lang?: string): Promise<FlashcardDeck[]> {
  const network = () => request.get('/flashcard/decks', { params: { language: lang } }).then(r => r.data)
  return fetchWithOfflineFallback(
    network,
    () => getDecksFromCache() as Promise<FlashcardDeck[] | null>,
    (data) => cacheDecks(data),
  )
}

export function listCards(deckId: number, limit = 200): Promise<StudyCard[]> {
  const network = () => request.get(`/flashcard/decks/${deckId}/cards`, { params: { limit } }).then(r => r.data)
  return fetchWithOfflineFallback(
    network,
    () => getCardsFromCache(deckId) as Promise<StudyCard[] | null>,
    (data) => cacheCards(data),
  )
}

export function getDueCards(deckId: number, limit = 20): Promise<ReviewCard[]> {
  return request.get('/flashcard/review', { params: { deck_id: deckId, limit } }).then(r => r.data)
}

export function submitReview(cardId: number, deckId: number, quality: number): Promise<any> {
  return request.post('/flashcard/review', { card_id: cardId, deck_id: deckId, quality }).then(r => r.data)
}

export function getDeckStats(deckId: number): Promise<DeckStats> {
  return request.get(`/flashcard/decks/${deckId}/stats`).then(r => r.data)
}

export function resetFlashcardProgress(): Promise<any> {
  return request.delete('/flashcard/reset').then(r => r.data)
}

// ─── Grammar SRS ─────────────────────────────────────────────────────────────

export interface GrammarReviewInfo {
  grammar_id: string
  title: string
  language: string
  level: string
  jlpt_level?: string
  topic: string
  pattern?: string
  explanation?: string
  ease_factor: number
  interval: number
  repetitions: number
  next_review: string
  last_review?: string
}

export interface GrammarReviewResult {
  id: number
  user_id: number
  grammar_id: string
  ease_factor: number
  interval: number
  repetitions: number
  next_review: string
  last_review: string
}

export function getDueGrammarPoints(lang: string, limit = 20): Promise<GrammarReviewInfo[]> {
  return request.get(`/grammar/${lang}/due`, { params: { limit } }).then(r => r.data)
}

export function submitGrammarReview(lang: string, grammarId: string, quality: number): Promise<GrammarReviewResult> {
  return request.post(`/grammar/${lang}/review`, { grammar_id: grammarId, quality }).then(r => r.data)
}

// ─── Unified Learning Path ──────────────────────────────────────────────────

export interface ModuleProgress {
  key: string
  title: string
  language: string
  route: string
  icon: string
  progress: number
  status: 'not_started' | 'in_progress' | 'completed'
}

export interface Recommendation {
  module_key: string
  title: string
  reason: string
  route: string
  color: string
}

export interface TaskProgress {
  type: string
  target: number
  progress: number
  completed: boolean
  reward: number
}

export interface TodayTodo {
  flashcard_due: number
  grammar_due: number
  tasks: TaskProgress[]
}

export interface WeakPoint {
  topic: string
  description: string
  recommended_grammar_id?: string
}

export interface LearningPath {
  completed_modules: ModuleProgress[]
  recommended_next: Recommendation
  today_todo: TodayTodo
  weak_points: WeakPoint[]
}

export function getLearningPath(): Promise<LearningPath> {
  return request.get('/learn/path').then(r => r.data)
}

// ─── Listening Comprehension ────────────────────────────────────────────────

export interface ListeningExercise {
  type: 'multiple_choice' | 'dictation'
  audio_text: string
  question: string
  options?: string[]
  answer: string
  explanation: string
  source: string
}

export function getListeningExercises(
  lang: string,
  typ: 'multiple_choice' | 'dictation' = 'multiple_choice',
  count = 5,
): Promise<{ exercises: ListeningExercise[]; lang: string; type: string; count: number }> {
  return request.get(`/listening/${lang}/exercise`, { params: { type: typ, count } }).then(r => r.data)
}
