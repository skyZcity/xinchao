/**
 * TTS audio playback with server-side API and browser fallback.
 * Uses POST /api/pronunciation/tts for high-quality speech,
 * falls back to browser SpeechSynthesis if server is unavailable.
 */

// MP3 blob URL cache: key = "text|lang"
const ttsCache = new Map<string, string>()

// Currently playing audio element
let currentAudio: HTMLAudioElement | null = null

function cacheKey(text: string, lang: string): string {
  return `${text}|${lang}`
}

/**
 * Fetch TTS audio from server and return a blob URL.
 * Returns null if server is unavailable.
 */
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
    const url = URL.createObjectURL(blob)
    return url
  } catch {
    return null
  }
}

/**
 * Play audio from a blob URL.
 */
function playBlobUrl(url: string): Promise<void> {
  return new Promise((resolve, reject) => {
    if (currentAudio) {
      currentAudio.pause()
      currentAudio = null
    }
    const audio = new Audio(url)
    currentAudio = audio
    audio.onended = () => {
      currentAudio = null
      resolve()
    }
    audio.onerror = () => {
      currentAudio = null
      reject(new Error('Audio playback error'))
    }
    audio.play().catch(reject)
  })
}

/**
 * Play text using browser Speech Synthesis (fallback).
 */
function playBrowserTTS(text: string, lang: string, rate = 0.8): Promise<void> {
  return new Promise((resolve, reject) => {
    if (!window.speechSynthesis) {
      reject(new Error('Speech synthesis not supported'))
      return
    }
    const langMap: Record<string, string> = {
      vi: 'vi-VN',
      ja: 'ja-JP',
      en: 'en-US',
    }
    const utterance = new SpeechSynthesisUtterance(text)
    utterance.lang = langMap[lang] || 'vi-VN'
    utterance.rate = rate
    utterance.onend = () => resolve()
    utterance.onerror = () => reject(new Error('Speech synthesis error'))
    speechSynthesis.speak(utterance)
  })
}

/**
 * Play text with language detection.
 * Priority: cached server TTS > fresh server TTS > browser SpeechSynthesis.
 */
export async function playAudio(text: string, lang: 'vi' | 'ja' | 'en' = 'vi', rate = 0.8): Promise<void> {
  const key = cacheKey(text, lang)

  // Check cache first
  if (ttsCache.has(key)) {
    try {
      await playBlobUrl(ttsCache.get(key)!)
      return
    } catch {
      // Cache entry broken, remove it
      ttsCache.delete(key)
    }
  }

  // Try server TTS
  const url = await fetchServerTTS(text, lang)
  if (url) {
    ttsCache.set(key, url)
    try {
      await playBlobUrl(url)
      return
    } catch {
      // Server audio failed, fall through to browser
    }
  }

  // Fallback to browser SpeechSynthesis
  await playBrowserTTS(text, lang, rate)
}

/**
 * Play Vietnamese text (backward compatibility).
 */
export function playVietnamese(text: string, rate = 0.8): Promise<void> {
  return playAudio(text, 'vi', rate)
}
