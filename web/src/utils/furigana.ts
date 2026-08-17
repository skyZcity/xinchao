/**
 * Convert furigana notation like 漢{かん}字{じ} into HTML <ruby> tags.
 *
 * Text immediately before {reading} becomes the <rb> base, {reading} becomes <rt>.
 * Plain text outside braces is emitted as-is. Used across MessageCard,
 * FlashcardReview, FlashcardStudy, Vocabulary, and VocabularyQuiz — defined
 * once here so a bug fix or behaviour change only needs one edit.
 *
 * The regex scans left-to-right: `^([^{}]*?)\{([^}]+)\}` captures the next
 * plain-text run and its following {reading}, then we slice past the match
 * and repeat until no more braces remain.
 */
const FURIGANA_RE = /^([^{}]*?)\{([^}]+)\}/

export function furiganaHTML(text: string): string {
  if (!text) return ''
  const esc = (s: string) =>
    s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
  const parts: string[] = []
  let remaining = text
  while (remaining) {
    const m = remaining.match(FURIGANA_RE)
    if (!m) {
      parts.push(esc(remaining))
      break
    }
    const [, base, reading] = m
    parts.push(`<ruby>${esc(base)}<rt>${esc(reading)}</rt></ruby>`)
    remaining = remaining.slice(m[0].length)
  }
  return parts.join('')
}
