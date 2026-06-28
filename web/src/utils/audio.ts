/**
 * Play Vietnamese text using browser Speech Synthesis.
 */
export function playVietnamese(text: string, rate = 0.8): Promise<void> {
  return new Promise((resolve, reject) => {
    if (!window.speechSynthesis) {
      reject(new Error('Speech synthesis not supported'))
      return
    }
    const utterance = new SpeechSynthesisUtterance(text)
    utterance.lang = 'vi-VN'
    utterance.rate = rate
    utterance.onend = () => resolve()
    utterance.onerror = () => reject(new Error('Speech synthesis error'))
    speechSynthesis.speak(utterance)
  })
}
