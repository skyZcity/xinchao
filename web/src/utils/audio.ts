/**
 * TTS Engine — Web Speech API + Server-side fallback
 *
 * Strategy:
 *   1. Server TTS (gpt-4o-mini-tts) — best quality, cached as MP3 blob URLs
 *   2. Browser SpeechSynthesis — free, instant, quality varies by device
 *
 * Voice selection: preference-based by name (not first-match), user choice saved to localStorage.
 * Rate: 0.90 (single word) / 0.95 (short phrase) / 1.0 (long text) — never 0.8.
 * Pitch: 1.0 (natural, do not distort).
 */

// ─── Voice Management ───────────────────────────────────────

let voices: SpeechSynthesisVoice[] = []
let voicesLoaded = false
let voicesResolve: (() => void) | null = null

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

function waitForVoices(): Promise<void> {
  if (voicesLoaded) return Promise.resolve()
  return new Promise((resolve) => {
    voicesResolve = resolve
    setTimeout(resolve, 2000)
  })
}

// ─── Language → Locale codes ─────────────────────────────────

const LANG_MAP: Record<string, string[]> = {
  vi: ['vi-VN', 'vi'],
  ja: ['ja-JP', 'ja'],
  en: ['en-US', 'en-GB', 'en-AU', 'en'],
  zh: ['zh-CN', 'zh-TW', 'zh-HK', 'zh'],
}

// ─── Voice Preference (by name, per language) ────────────────
/**
 * Ranked list of known-good voice names per language.
 * Web Speech API has no gender / quality field, so we match by name.
 * Higher in the list = higher priority.
 */
const VOICE_PREFERENCES: Record<string, string[]> = {
  en: [
    // Chrome / Google Voices
    'Google US English',
    // macOS
    'Ava',
    'Samantha',
    'Allison',
    'Serena',
    // Windows
    'Microsoft Aria',
    'Microsoft Jenny',
    'Microsoft Zira',
  ],
  vi: [
    'Google Tiếng Việt',
  ],
  ja: [
    'Google 日本語',
    'Kyoko',
  ],
  zh: [
    'Google 普通话',
    'Google 國語',
    'Microsoft Xiaoxiao',
    'Sin-ji',
  ],
}

// ─── Voice Selection ─────────────────────────────────────────

/**
 * Select the best voice for a language using multi-tier preference:
 *   ① User-saved preference (highest priority)
 *   ② Known-good voice names (VOICE_PREFERENCES)
 *   ③ Natural / Premium / Enhanced voices
 *   ④ Exact locale match (en-US before en-GB)
 *   ⑤ Any matching voice
 */
function selectVoice(lang: string): SpeechSynthesisVoice | null {
  const langCodes = LANG_MAP[lang] || [lang]

  const candidates = voices.filter((voice) =>
    langCodes.some((code) => {
      const prefix = code.split('-')[0]
      return (
        voice.lang === code ||
        voice.lang.toLowerCase().startsWith(prefix.toLowerCase())
      )
    })
  )

  if (!candidates.length) return null

  // ① User-saved preference
  const savedVoice = localStorage.getItem(`tts_voice_${lang}`)
  if (savedVoice) {
    const match = candidates.find((v) => v.name === savedVoice)
    if (match) return match
  }

  // ② Known-good voice names
  const preferences = VOICE_PREFERENCES[lang] || []
  for (const preferred of preferences) {
    const match = candidates.find((v) =>
      v.name.toLowerCase().includes(preferred.toLowerCase())
    )
    if (match) return match
  }

  // ③ Natural / Premium / Enhanced voices
  const hq = candidates.find((v) => /natural|premium|enhanced/i.test(v.name))
  if (hq) return hq

  // ④ en-US preferred for English
  if (lang === 'en') {
    const us = candidates.find((v) => v.lang.toLowerCase() === 'en-us')
    if (us) return us
  }

  // ⑤ Fallback
  return candidates[0]
}

function hasVoice(lang: string): boolean {
  return selectVoice(lang) !== null
}

// ─── User Voice Preference ────────────────────────────────────

export interface TTSVoiceInfo {
  name: string
  lang: string
  local: boolean
  default: boolean
}

export function getVoicesFor(lang: string): TTSVoiceInfo[] {
  const langCodes = LANG_MAP[lang] || [lang]
  return voices
    .filter((v) =>
      langCodes.some((code) =>
        v.lang.toLowerCase().startsWith(code.split('-')[0].toLowerCase())
      )
    )
    .map((v) => ({
      name: v.name,
      lang: v.lang,
      local: v.localService,
      default: v.default,
    }))
}

export function setPreferredVoice(lang: string, voiceName: string) {
  localStorage.setItem(`tts_voice_${lang}`, voiceName)
}

export function getPreferredVoice(lang: string): string | null {
  return localStorage.getItem(`tts_voice_${lang}`)
}

// ─── Server (AI) Voice Preference ─────────────────────────────
/**
 * Default AI voice per language for OpenAI-compatible Speech API.
 * Users can override via setPreferredServerVoice; the choice is saved
 * to localStorage so cache keys stay consistent with the selected voice.
 * See: https://platform.openai.com/docs/api-reference/audio/voice-consent-list
 */
const SERVER_VOICE_DEFAULTS: Record<string, string> = {
  en: 'marin',
  vi: 'marin',
  ja: 'marin',
  zh: 'marin',
}

/**
 * Available AI voices for the OpenAI Speech API (gpt-4o-mini-tts).
 * Used to populate the server-voice selector in the settings UI.
 */
export const SERVER_VOICE_OPTIONS: string[] = [
  'marin',
  'cedar',
  'coral',
  'nova',
]

export function setPreferredServerVoice(lang: string, voice: string) {
  localStorage.setItem(`tts_server_voice_${lang}`, voice)
}

export function getPreferredServerVoice(lang: string): string {
  return (
    localStorage.getItem(`tts_server_voice_${lang}`) ||
    SERVER_VOICE_DEFAULTS[lang] ||
    'marin'
  )
}

// ─── Natural Rate ─────────────────────────────────────────────

/**
 * Choose a natural speaking rate based on text length.
 * rate=0.8 makes most voices sound robotic; 0.90–0.95 is much more natural.
 */
export function getNaturalRate(
  text: string,
  lang: string,
  savedRate?: number
): number {
  if (savedRate !== undefined) return savedRate
  if (lang === 'en') {
    const words = text.trim().split(/\s+/).filter(Boolean)
    if (words.length === 1) return 0.90
    if (words.length <= 8) return 0.95
    return 1.0
  }
  return 0.95
}

// ─── Server TTS Cache ────────────────────────────────────────
/**
 * Cache key includes voice + rate so that changing voice/settings
 * does not serve stale audio from a previous configuration.
 *
 * Each entry holds a blob URL, which keeps the underlying Blob alive and
 * prevents GC. Without a cap, a long session with many distinct phrases
 * would accumulate memory indefinitely. We evict the oldest half whenever
 * the cache exceeds MAX_TTS_CACHE_SIZE; Map preserves insertion order so
 * the first entries iterated are the least recently added.
 */
const MAX_TTS_CACHE_SIZE = 200
const ttsCache = new Map<string, string>()

function cacheKey(text: string, lang: string, voice = '', rate = 1): string {
  return [text, lang, voice, rate].join('|')
}

function setTTSCache(key: string, url: string) {
  // Touching an existing key re-inserts it at the tail, effectively making
  // it the most-recently-used — simple LRU behaviour without a linked list.
  ttsCache.delete(key)
  ttsCache.set(key, url)
  if (ttsCache.size > MAX_TTS_CACHE_SIZE) {
    const evict = Math.ceil(ttsCache.size / 2)
    const it = ttsCache.keys()
    for (let i = 0; i < evict; i++) {
      const k = it.next().value
      if (k !== undefined) {
        const url = ttsCache.get(k)
        if (url) URL.revokeObjectURL(url)
        ttsCache.delete(k)
      }
    }
  }
}

async function fetchServerTTS(
  text: string,
  lang: string,
  opts?: { voice?: string; speed?: number; style?: string }
): Promise<string | null> {
  try {
    const token = localStorage.getItem('token')
    const body: Record<string, unknown> = { text, language: lang }
    if (opts?.voice) body.voice = opts.voice
    if (opts?.speed !== undefined) body.speed = opts.speed
    if (opts?.style) body.style = opts.style

    const resp = await fetch('/api/pronunciation/tts', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
      },
      body: JSON.stringify(body),
    })
    if (!resp.ok) return null
    const blob = await resp.blob()
    return URL.createObjectURL(blob)
  } catch {
    return null
  }
}

// ─── Playback ────────────────────────────────────────────────

let currentAudio: HTMLAudioElement | null = null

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

    // Natural rate — never force 0.8
    utter.rate = rate
    utter.pitch = 1.0
    utter.volume = 1.0

    const voice = selectVoice(lang)
    if (voice) {
      utter.voice = voice
      console.debug('[TTS]', {
        voice: voice.name,
        lang: voice.lang,
        local: voice.localService,
        rate: utter.rate,
      })
    }

    utter.onend = () => resolve()
    utter.onerror = (e) => {
      if (e.error === 'canceled') return resolve()
      reject(new Error(`speech error: ${e.error}`))
    }

    speechSynthesis.speak(utter)
  })
}

// ─── Public API ──────────────────────────────────────────────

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

export function pauseTTS() {
  if ('speechSynthesis' in window) speechSynthesis.pause()
}

export function resumeTTS() {
  if ('speechSynthesis' in window) speechSynthesis.resume()
}

/**
 * Play text as speech.
 *
 * Default mode is 'server' (AI TTS, higher quality), falling back to
 * browser SpeechSynthesis on network error. Set tts_mode='local' to
 * use browser-only TTS.
 *
 * @param text - Text to speak
 * @param lang - Language code: 'vi' | 'ja' | 'en'
 * @param rate - Speech rate override (auto-computed from text length if omitted)
 */
export async function playAudio(
  text: string,
  lang: 'vi' | 'ja' | 'en' | 'zh' = 'vi',
  rate?: number
): Promise<void> {
  const mode = (localStorage.getItem('tts_mode') as 'local' | 'server') || 'server'
  const savedRate = parseFloat(localStorage.getItem('tts_rate') || '0.92')
  const actualRate = rate ?? getNaturalRate(text, lang, savedRate || undefined)

  // Local-only mode: skip server TTS
  if (mode === 'local') {
    await waitForVoices()
    await playBrowserTTS(text, lang, actualRate)
    return
  }

  // Server mode: try server first, fallback to browser
  const serverVoice = getPreferredServerVoice(lang)
  const key = cacheKey(text, lang, serverVoice, actualRate)

  // 1. Try cached server TTS
  if (ttsCache.has(key)) {
    try {
      await playBlobUrl(ttsCache.get(key)!)
      return
    } catch {
      ttsCache.delete(key)
    }
  }

  // 2. Try server TTS (gpt-4o-mini-tts, higher quality)
  const url = await fetchServerTTS(text, lang, {
    voice: serverVoice,
    speed: actualRate,
    style: lang === 'en' ? 'natural_language_tutor' : 'natural',
  })
  if (url) {
    setTTSCache(key, url)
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

export function hasVoiceFor(lang: string): boolean {
  return hasVoice(lang)
}

/**
 * Get all available voice names for a language (for settings UI).
 * @deprecated Use getVoicesFor(lang) for full voice metadata.
 */
export function getVoiceNames(lang: string): string[] {
  return getVoicesFor(lang).map((v) => v.name)
}

/** Play Vietnamese text (backward compatibility). */
export function playVietnamese(text: string, rate = 0.92): Promise<void> {
  return playAudio(text, 'vi', rate)
}
