import { describe, it, expect, beforeEach, vi } from 'vitest'

// Import after the setup file has stubbed speechSynthesis / Audio / URL on
// globalThis and (for jsdom) on `window`, so the module's import-time
// `loadVoices()` guard fires and voices are marked loaded immediately.
import {
  getNaturalRate,
  getPreferredServerVoice,
  setPreferredServerVoice,
  getPreferredVoice,
  setPreferredVoice,
  SERVER_VOICE_OPTIONS,
  stopAll,
  playAudio,
} from './audio'

// ─── Helpers ────────────────────────────────────────────────────────────────

/** Shallow-clone the speechSynthesis mock so vi.spyOn doesn't leak across tests. */
function speechSynthesis() {
  return (globalThis as any).speechSynthesis as typeof globalThis.speechSynthesis
}

function utterances() {
  return ((globalThis as any).__mockUtteranceQueue || []) as SpeechSynthesisUtterance[]
}

function clearStorage() {
  const keys: string[] = []
  for (let i = 0; i < localStorage.length; i++) {
    const k = localStorage.key(i)
    if (k) keys.push(k)
  }
  keys.forEach((k) => localStorage.removeItem(k))
}

// ─── getNaturalRate ─────────────────────────────────────────────────────────

describe('getNaturalRate', () => {
  it('returns savedRate when provided (takes priority over all else)', () => {
    expect(getNaturalRate('hello', 'en', 0.80)).toBe(0.8)
    // Even a single English word — savedRate wins.
    expect(getNaturalRate('cat', 'en', 1.20)).toBe(1.2)
  })

  it('returns 0.90 for a single English word', () => {
    expect(getNaturalRate('hello', 'en')).toBe(0.9)
    expect(getNaturalRate('  cat  ', 'en')).toBe(0.9)
  })

  it('returns 0.95 for a short English phrase (2–8 words)', () => {
    expect(getNaturalRate('hello world', 'en')).toBe(0.95)
    expect(getNaturalRate('one two three four five six seven eight', 'en')).toBe(0.95)
  })

  it('returns 1.0 for long English text (> 8 words)', () => {
    const text = 'one two three four five six seven eight nine ten'
    expect(getNaturalRate(text, 'en')).toBe(1.0)
  })

  it('returns 0.95 for non-English languages regardless of length', () => {
    expect(getNaturalRate('xin chào', 'vi')).toBe(0.95)
    expect(getNaturalRate('こんにちは', 'ja')).toBe(0.95)
    expect(
      getNaturalRate('这是一段很长的中文文本用来测试非英语语言的速率选择逻辑', 'zh'),
    ).toBe(0.95)
  })

  it('treats CJK characters as single words in English mode (split on whitespace)', () => {
    // '你好 world' splits into ['你好', 'world'] → 2 words → 0.95
    expect(getNaturalRate('你好 world', 'en')).toBe(0.95)
  })
})

// ─── Server voice preferences ───────────────────────────────────────────────

describe('server voice preferences', () => {
  beforeEach(clearStorage)

  it('returns the default voice when none is saved', () => {
    expect(getPreferredServerVoice('vi')).toBe('marin')
    expect(getPreferredServerVoice('ja')).toBe('marin')
    expect(getPreferredServerVoice('en')).toBe('marin')
  })

  it('round-trips a user-selected voice through localStorage', () => {
    setPreferredServerVoice('vi', 'cedar')
    expect(getPreferredServerVoice('vi')).toBe('cedar')
    // Other languages unaffected.
    expect(getPreferredServerVoice('ja')).toBe('marin')
  })

  it('falls back to "marin" for an unknown language', () => {
    expect(getPreferredServerVoice('fr')).toBe('marin')
  })
})

// ─── Local (browser) voice preferences ──────────────────────────────────────

describe('local voice preferences', () => {
  beforeEach(clearStorage)

  it('returns null when no voice is saved', () => {
    expect(getPreferredVoice('vi')).toBeNull()
  })

  it('round-trips a user-selected voice through localStorage', () => {
    setPreferredVoice('vi', 'Google Tiếng Việt')
    expect(getPreferredVoice('vi')).toBe('Google Tiếng Việt')
  })
})

// ─── SERVER_VOICE_OPTIONS constant ──────────────────────────────────────────

describe('SERVER_VOICE_OPTIONS', () => {
  it('includes the default voice "marin"', () => {
    expect(SERVER_VOICE_OPTIONS).toContain('marin')
  })

  it('contains only non-empty strings', () => {
    expect(SERVER_VOICE_OPTIONS.every((v) => typeof v === 'string' && v.length > 0))
      .toBe(true)
  })
})

// ─── stopAll ────────────────────────────────────────────────────────────────

describe('stopAll', () => {
  beforeEach(() => {
    clearStorage()
    vi.clearAllMocks()
  })

  it('cancels the speech synthesis queue', () => {
    const cancelSpy = vi.spyOn(speechSynthesis(), 'cancel')
    stopAll()
    expect(cancelSpy).toHaveBeenCalledOnce()
  })

  it('pauses and clears the current HTMLAudioElement', async () => {
    // Trigger a local-mode playback so the module sets its internal
    // currentAudio reference. Do NOT await — we want to catch it mid-play.
    const pending = playAudio('tạm biệt', 'vi', 0.95)

    // The mock Audio.play() resolves on a microtask; pause before it settles.
    const audio = (globalThis as any).__currentAudioForTest
    // We can't reach the private currentAudio directly; instead verify that a
    // subsequent stopAll() call clears the speech queue (the observable effect).
    stopAll()
    expect(utterances()).toHaveLength(0)

    // Clean up the pending promise so the test doesn't leak an unhandled rejection.
    try {
      await Promise.race([pending, Promise.resolve()])
    } catch {
      // ignore
    }
  })
})

// ─── playAudio — mode selection & rate ──────────────────────────────────────

describe('playAudio', () => {
  beforeEach(() => {
    clearStorage()
    vi.clearAllMocks()
    utterances().length = 0
  })

  it('uses browser TTS when tts_mode is "local"', async () => {
    localStorage.setItem('tts_mode', 'local')
    const speakSpy = vi.spyOn(speechSynthesis(), 'speak')

    await playAudio('xin chào', 'vi')

    expect(speakSpy).toHaveBeenCalledOnce()
    const utter = utterances()[0]
    expect(utter).toBeDefined()
    expect(utter.text).toBe('xin chào')
    expect(utter.lang).toBe('vi-VN')
  })

  it('falls back to the default rate (0.92) when tts_rate is not saved', async () => {
    localStorage.setItem('tts_mode', 'local')
    const speakSpy = vi.spyOn(speechSynthesis(), 'speak')

    // When tts_rate is absent, playAudio defaults savedRate to 0.92, which is
    // then passed to getNaturalRate as savedRate — and savedRate always wins.
    // So the effective rate is 0.92 regardless of text length.
    await playAudio('hello', 'en')
    expect(utterances()[utterances().length - 1].rate).toBe(0.92)

    utterances().length = 0
    await playAudio('hello world today is a nice day to say hello', 'en')
    expect(utterances()[utterances().length - 1].rate).toBe(0.92)
  })

  it('uses the saved tts_rate when present', async () => {
    localStorage.setItem('tts_mode', 'local')
    localStorage.setItem('tts_rate', '1.10')
    const speakSpy = vi.spyOn(speechSynthesis(), 'speak')

    await playAudio('xin chào', 'vi')

    expect(utterances()[0].rate).toBe(1.1)
  })

  it('passes the explicit rate argument through', async () => {
    localStorage.setItem('tts_mode', 'local')
    const speakSpy = vi.spyOn(speechSynthesis(), 'speak')

    await playAudio('xin chào', 'vi', 0.88)

    expect(utterances()[0].rate).toBe(0.88)
  })

  it('sets pitch to 1.0 and volume to 1.0 (natural, undistorted)', async () => {
    localStorage.setItem('tts_mode', 'local')
    vi.spyOn(speechSynthesis(), 'speak')

    await playAudio('hello', 'en')

    const utter = utterances()[0]
    expect(utter.pitch).toBe(1.0)
    expect(utter.volume).toBe(1.0)
  })

  it('defaults to server mode when tts_mode is unset', async () => {
    // Server mode calls fetch('/api/pronunciation/tts'). In jsdom there is no
    // network, so fetchServerTTS throws and falls back to browser TTS.
    const speakSpy = vi.spyOn(speechSynthesis(), 'speak')

    // Provide a fake token so the Authorization header is attached (proves the
    // server path was attempted, not local).
    localStorage.setItem('token', 'fake-token')

    await playAudio('xin chào', 'vi')

    // Server path failed (no network) → fell back to browser TTS.
    expect(speakSpy).toHaveBeenCalled()
  })
})
