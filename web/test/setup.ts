/**
 * Global test setup — runs before every test file.
 *
 * Mocks browser-only APIs (speechSynthesis, Audio, fetch) so modules that
 * touch them at import time or during tests don't throw in the jsdom
 * environment. The mocks are deliberately minimal: they exist to satisfy
 * `typeof` / `in` checks and record calls for assertion, not to implement
 * full browser behaviour.
 */

// ─── speechSynthesis ────────────────────────────────────────────────────────

const mockUtteranceQueue: SpeechSynthesisUtterance[] = []

// Return a fake voice so the audio module's loadVoices() marks voices as
// loaded at import time — otherwise waitForVoices() blocks for 2 s in tests.
const FAKE_VOICE = {
  default: false,
  lang: 'vi-VN',
  localService: true,
  name: 'Fake Vietnamese',
  voiceURI: 'fake-vi',
} as unknown as SpeechSynthesisVoice

const mockSpeechSynthesis = {
  getVoices: () => [FAKE_VOICE] as SpeechSynthesisVoice[],
  speak: (u: SpeechSynthesisUtterance) => {
    mockUtteranceQueue.push(u)
    Promise.resolve().then(() => {
      if (typeof u.onend === 'function') u.onend(new SpeechSynthesisEvent('end'))
    })
  },
  cancel: () => {
    mockUtteranceQueue.length = 0
  },
  pause: () => {},
  resume: () => {},
  onvoiceschanged: null as ((...args: unknown[]) => void) | null,
  pending: () => 0,
  speaking: false,
  paused: false,
}

// vi.stubGlobal sets it on globalThis, but the audio module checks
// `'speechSynthesis' in window`. jsdom's `window` is a separate object, so
// assign to both to make the import-time guard fire.
vi.stubGlobal('speechSynthesis', mockSpeechSynthesis)
if (typeof window !== 'undefined') {
  // @ts-expect-error — test-only global on jsdom window
  window.speechSynthesis = mockSpeechSynthesis
}

// ─── SpeechSynthesisUtterance ───────────────────────────────────────────────
// jsdom has no Web Speech API. Provide a minimal constructor so `new
// SpeechSynthesisUtterance(text)` in the audio module doesn't throw.
class MockSpeechSynthesisUtterance {
  text: string
  lang = 'vi-VN'
  rate = 1
  pitch = 1
  volume = 1
  voice: SpeechSynthesisVoice | null = null
  onend: ((e: unknown) => void) | null = null
  onerror: ((e: unknown) => void) | null = null
  constructor(text: string) {
    this.text = text
  }
}

vi.stubGlobal('SpeechSynthesisUtterance', MockSpeechSynthesisUtterance)

// ─── SpeechSynthesisEvent ───────────────────────────────────────────────────
class MockSpeechSynthesisEvent extends Event {
  error = 'no-error'
  constructor(type: string, opts?: any) {
    super(type, opts)
  }
}

vi.stubGlobal('SpeechSynthesisEvent', MockSpeechSynthesisEvent)

// ─── Audio ──────────────────────────────────────────────────────────────────

class MockAudio {
  src: string
  constructor(src = '') {
    this.src = src
  }
  onended: (() => void) | null = null
  onerror: ((e: unknown) => void) | null = null
  async play() {
    // Simulate async completion so playBlobUrl's audio.onended fires.
    Promise.resolve().then(() => {
      if (this.onended) this.onended()
    })
  }
  pause() {}
}

vi.stubGlobal('Audio', MockAudio)

// ─── URL.createObjectURL / revokeObjectURL ──────────────────────────────────
//
// The Web Speech / fetch pipeline uses URL.createObjectURL(blob) to turn a
// response Blob into a playable src. Node's URL class has no such method, so
// attach it as a static property without replacing the constructor (which
// would break `new URL(...)` used everywhere in the app).

let blobUrlCounter = 0
const blobUrls = new Map<string, Blob>()

if (!(URL as any).createObjectURL) {
  ;(URL as any).createObjectURL = (blob: Blob) => {
    const id = `blob:test:${++blobUrlCounter}`
    blobUrls.set(id, blob)
    return id
  }
}
if (!(URL as any).revokeObjectURL) {
  ;(URL as any).revokeObjectURL = (url: string) => {
    blobUrls.delete(url)
  }
}

// ─── Expose the mock queue so tests can inspect / reset it ──────────────────

// @ts-expect-error — test-only global
globalThis.__mockSpeechSynthesis = mockSpeechSynthesis
// @ts-expect-error — test-only global
globalThis.__mockUtteranceQueue = mockUtteranceQueue
