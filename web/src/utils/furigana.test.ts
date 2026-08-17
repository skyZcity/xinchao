import { describe, it, expect } from 'vitest'
import { furiganaHTML } from './furigana'

describe('furiganaHTML', () => {
  it('returns empty string for empty input', () => {
    expect(furiganaHTML('')).toBe('')
  })

  it('returns empty string for null/undefined', () => {
    expect(furiganaHTML(null as unknown as string)).toBe('')
    expect(furiganaHTML(undefined as unknown as string)).toBe('')
  })

  it('passes through plain text with no braces', () => {
    expect(furiganaHTML('こんにちは')).toBe('こんにちは')
    expect(furiganaHTML('Hello world')).toBe('Hello world')
  })

  it('converts a single ruby annotation', () => {
    expect(furiganaHTML('漢{かん}')).toBe('<ruby>漢<rt>かん</rt></ruby>')
  })

  it('converts multiple consecutive ruby annotations', () => {
    const result = furiganaHTML('漢{かん}字{じ}')
    expect(result).toBe(
      '<ruby>漢<rt>かん</rt></ruby><ruby>字<rt>じ</rt></ruby>',
    )
  })

  it('emits trailing plain text after the last ruby', () => {
    const result = furiganaHTML('漢{かん}字{じ}です')
    expect(result).toBe(
      '<ruby>漢<rt>かん</rt></ruby><ruby>字<rt>じ</rt></ruby>です',
    )
  })

  it('emits leading plain text before the first ruby as part of the first base', () => {
    // The regex captures everything from the start of the (remaining) string up
    // to the first `{` as the ruby base. So leading text `私は` is absorbed
    // into the first <ruby> element's base rather than emitted separately.
    const result = furiganaHTML('私は漢{かん}字{じ}が好き')
    expect(result).toBe(
      '<ruby>私は漢<rt>かん</rt></ruby><ruby>字<rt>じ</rt></ruby>が好き',
    )
  })

  it('escapes HTML special characters in the base text (XSS prevention)', () => {
    const result = furiganaHTML('<script>alert(1)</script>{かん}')
    expect(result).toBe(
      '<ruby>&lt;script&gt;alert(1)&lt;/script&gt;<rt>かん</rt></ruby>',
    )
  })

  it('escapes HTML special characters in the reading', () => {
    const result = furiganaHTML('漢{<b>かん</b>}')
    expect(result).toBe('<ruby>漢<rt>&lt;b&gt;かん&lt;/b&gt;</rt></ruby>')
  })

  it('handles an unclosed brace as plain text', () => {
    // No closing `}` — the regex never matches, so the whole string is
    // emitted as escaped plain text.
    const result = furiganaHTML('漢{かん')
    expect(result).toBe('漢{かん')
  })

  it('handles empty braces as plain text (reading must be non-empty)', () => {
    // `{}` has no reading content, so the regex `[^}]+` fails to match.
    const result = furiganaHTML('漢{}字')
    expect(result).toBe('漢{}字')
  })

  it('handles braces inside the reading text', () => {
    // The reading itself contains braces — the regex stops at the first `}`.
    const result = furiganaHTML('漢{か{ん}字')
    expect(result).toBe('<ruby>漢<rt>か{ん</rt></ruby>字')
  })
})
