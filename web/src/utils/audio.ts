/**
 * TTS Engine — Web Speech API + Server-side fallback
 *
 * Strategy:
 *   1. Server TTS (gpt-4o-tts) — best quality, cached as MP3 blob URLs
 *   2. Browser SpeechSynthesis — free, instant, quality varies by device
 *
 * For language learning: rate=0.8 (slower), pitch=1.0 (natural)
 */

// ─── Voice Management ───────────────────────────────────────

let voices: SpeechSynthesisVoice[] = []
let voicesLoaded = false
let voicesResolve: (() => void) | null = null

/** Load voices (async on some browsers). */
function loadVoices() {
  voices = speechSynthesis.getVoices()
  if (voices.length > 0) {
    voicesLoaded = true
    voicesResolve?.()
    voicesResolve = null
  }
}

if (typeof window !== 'undefined' && 'speechSynthesis' in window) {
  loadVoices()
  speechSynthesis.onvoiceschanged = loadVoices
}

/** Wait until voices are loaded (max 2s). */
function waitForVoices(): Promise<void> {
  if (voicesLoaded) return Promise.resolve()
  return new Promise((resolve) => {
    voicesResolve = resolve
    setTimeout(resolve, 2000) // timeout fallback
  })
}

// ─── Voice Selection ────────────────────────────────────────

const LANG_MAP: Record<string, string[]> = {
  vi: ['vi-VN', 'vi'],
  ja: ['ja-JP', 'ja'],
  en: ['en-US', 'en-GB', 'en-AU', 'en'],
}

/** Find the best voice for a language. Prefer local/native voices. */
function selectVoice(lang: string): SpeechSynthesisVoice | null {
  const langCodes = LANG_MAP[lang] || [lang]

  // Exact match first
  for (const code of langCodes) {
    const match = voices.find((v) => v.lang === code)
    if (match) return match
  }

  // Prefix match (e.g., "en-US" matches "en")
  for (const code of langCodes) {
    const prefix = code.split('-')[0]
    const match = voices.find((v) => v.lang.startsWith(prefix))
    if (match) return match
  }

  return null
}

/** Check if a language has any local voice available. */
function hasVoice(lang: string): boolean {
  return selectVoice(lang) !== null
}

// ─── Server TTS Cache ───────────────────────────────────────

const ttsCache = new Map<string, string>() // key = "text|lang" → blob URL

function cacheKey(text: string, lang: string): string {
  return `${text}|${lang}`
}

async function fetchServerTTS(text: string, lang: string): Promise<string | null> {
  try {
    const token = localStorage.getItem('token')
    const resp = await fetch('/api/pronunciation/tts', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
      },
      body: JSON.stringify({ text, language: lang }),
    })
    if (!resp.ok) return null
    const blob = await resp.blob()
    return URL.createObjectURL(blob)
  } catch {
    return null
  }
}

// ─── Playback ───────────────────────────────────────────────

let currentAudio: HTMLAudioElement | null = null

/** Play audio from a blob URL (server TTS). */
function playBlobUrl(url: string): Promise<void> {
  return new Promise((resolve, reject) => {
    stopAll()
    const audio = new Audio(url)
    currentAudio = audio
    audio.onended = () => { currentAudio = null; resolve() }
    audio.onerror = () => { currentAudio = null; reject(new Error('audio error')) }
    audio.play().catch((e) => { currentAudio = null; reject(e) })
  })
}

/** Play text using browser SpeechSynthesis. */
function playBrowserTTS(text: string, lang: string, rate: number): Promise<void> {
  return new Promise((resolve, reject) => {
    if (!('speechSynthesis' in window)) {
      reject(new Error('SpeechSynthesis not supported'))
      return
    }

    stopAll()

    const utter = new SpeechSynthesisUtterance(text)
    const langCodes = LANG_MAP[lang] || [lang]
    utter.lang = langCodes[0]
    utter.rate = rate
    utter.pitch = 1.0
    utter.volume = 1.0

    // Select best voice
    const voice = selectVoice(lang)
    if (voice) utter.voice = voice

    utter.onstart = () => { /* playing */ }
    utter.onend = () => resolve()
    utter.onerror = (e) => {
      if (e.error === 'canceled') return resolve() // cancel is not an error
      reject(new Error(`speech error: ${e.error}`))
    }

    speechSynthesis.speak(utter)
  })
}

// ─── Public API ─────────────────────────────────────────────

/** Stop all current playback (both server audio and browser TTS). */
export function stopAll() {
  if (currentAudio) {
    currentAudio.pause()
    currentAudio.src = ''
    currentAudio = null
  }
  if ('speechSynthesis' in window) {
    speechSynthesis.cancel()
  }
}

/** Pause browser TTS playback. */
export function pauseTTS() {
  if ('speechSynthesis' in window) speechSynthesis.pause()
}

/** Resume browser TTS playback. */
export function resumeTTS() {
  if ('speechSynthesis' in window) speechSynthesis.resume()
}

/**
 * Play text as speech.
 *
 * Reads tts_mode and tts_rate from localStorage (set in Settings page).
 * tts_mode='local': browser SpeechSynthesis only
 * tts_mode='server': server TTS first, fallback to browser
 *
 * @param text - Text to speak
 * @param lang - Language code: 'vi' | 'ja' | 'en'
 * @param rate - Speech rate override (default from settings, fallback 0.8)
 */
export async function playAudio(text: string, lang: 'vi' | 'ja' | 'en' = 'vi', rate?: number): Promise<void> {
  const mode = (localStorage.getItem('tts_mode') as 'local' | 'server') || 'local'
  const savedRate = parseFloat(localStorage.getItem('tts_rate') || '0.8')
  const actualRate = rate ?? savedRate

  // Local-only mode: skip server TTS
  if (mode === 'local') {
    await waitForVoices()
    await playBrowserTTS(text, lang, actualRate)
    return
  }

  // Server mode: try server first, fallback to browser
  const key = cacheKey(text, lang)

  // 1. Try cached server TTS
  if (ttsCache.has(key)) {
    try {
      await playBlobUrl(ttsCache.get(key)!)
      return
    } catch {
      ttsCache.delete(key)
    }
  }

  // 2. Try server TTS (gpt-4o-tts, higher quality)
  const url = await fetchServerTTS(text, lang)
  if (url) {
    ttsCache.set(key, url)
    try {
      await playBlobUrl(url)
      return
    } catch {
      // server audio failed, fall through
    }
  }

  // 3. Fallback: browser SpeechSynthesis
  await waitForVoices()
  await playBrowserTTS(text, lang, actualRate)
}

/**
 * Check if browser has a voice for the given language.
 * Useful for showing a "voice available" indicator in the UI.
 */
export function hasVoiceFor(lang: string): boolean {
  return hasVoice(lang)
}

/**
 * Get all available voice names for a language (for settings UI).
 */
export function getVoiceNames(lang: string): string[] {
  const langCodes = LANG_MAP[lang] || [lang]
  return voices
    .filter((v) => langCodes.some((code) => v.lang.startsWith(code)))
    .map((v) => v.name)
}

/** Play Vietnamese text (backward compatibility). */
export function playVietnamese(text: string, rate = 0.8): Promise<void> {
  return playAudio(text, 'vi', rate)
}
