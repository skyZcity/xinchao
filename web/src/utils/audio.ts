/**
 * Play text using browser Speech Synthesis with language detection.
 */
export function playAudio(text: string, lang: 'vi' | 'ja' | 'en' = 'vi', rate = 0.8): Promise<void> {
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
 * Play Vietnamese text (backward compatibility).
 */
export function playVietnamese(text: string, rate = 0.8): Promise<void> {
  return playAudio(text, 'vi', rate)
}
