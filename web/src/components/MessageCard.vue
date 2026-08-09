<template>
  <div class="message-card" :class="[`message-card--${role}`]">
    <!-- User message -->
    <div v-if="role === 'user'" class="message-card__user">
      <div class="message-bubble">{{ content }}</div>
    </div>

    <!-- AI message - streaming -->
    <div v-else-if="streaming" class="message-card__ai">
      <div class="message-card__streaming">
        <span class="streaming-text">{{ streamingText }}</span>
        <span class="streaming-cursor">|</span>
      </div>
    </div>

    <!-- AI message - structured multilingual -->
    <div v-else class="message-card__ai">
      <div class="ai-header">
        <div class="ai-badge">
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
            <circle cx="12" cy="12" r="10"/>
            <path d="M12 8v8M8 12h8"/>
          </svg>
          <span>{{ t('ai.tutor') }}</span>
        </div>
      </div>

      <!-- Vietnamese -->
      <div class="lang-row" v-if="aiContent.vietnamese">
        <span class="lang-code-badge vi-badge">VI</span>
        <div class="lang-text-wrap">
          <span class="lang-text lang-vi">{{ aiContent.vietnamese }}</span>
          <span v-if="aiContent.pronunciation_vi" class="lang-ipa">[{{ aiContent.pronunciation_vi }}]</span>
        </div>
        <button class="lang-play" @click="handlePlay('vi', aiContent.vietnamese)" :title="t('play.voice')">
          <svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor">
            <path d="M8 5v14l11-7z"/>
          </svg>
        </button>
      </div>
      <!-- Japanese -->
      <div class="lang-row" v-if="aiContent.japanese">
        <span class="lang-code-badge ja-badge">JA</span>
        <div class="lang-text-wrap">
          <span class="lang-text lang-ja" v-html="furiganaHTML(aiContent.japanese)"></span>
          <span v-if="aiContent.pronunciation_ja" class="lang-ipa">[{{ aiContent.pronunciation_ja }}]</span>
        </div>
        <button class="lang-play" @click="handlePlay('ja', aiContent.japanese)" :title="t('play.voice')">
          <svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor">
            <path d="M8 5v14l11-7z"/>
          </svg>
        </button>
      </div>
      <!-- English -->
      <div class="lang-row" v-if="aiContent.english">
        <span class="lang-code-badge en-badge">EN</span>
        <div class="lang-text-wrap">
          <span class="lang-text lang-en">{{ aiContent.english }}</span>
          <span v-if="aiContent.pronunciation_en" class="lang-ipa">[{{ aiContent.pronunciation_en }}]</span>
        </div>
        <button class="lang-play" @click="handlePlay('en', aiContent.english)" :title="t('play.voice')">
          <svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor">
            <path d="M8 5v14l11-7z"/>
          </svg>
        </button>
      </div>
      <!-- Chinese -->
      <div class="lang-row lang-row--zh" v-if="aiContent.chinese">
        <span class="lang-code-badge zh-badge">ZH</span>
        <div class="lang-text-wrap">
          <span class="lang-text lang-zh">{{ aiContent.chinese }}</span>
          <span v-if="aiContent.pinyin" class="lang-pinyin">{{ aiContent.pinyin }}</span>
        </div>
        <button class="lang-play" @click="handlePlay('zh', aiContent.chinese)" :title="t('play.voice')">
          <svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor">
            <path d="M8 5v14l11-7z"/>
          </svg>
        </button>
      </div>

      <!-- Explanation -->
      <div class="message-card__explanation" v-if="aiContent.explanation">
        {{ aiContent.explanation }}
      </div>
      <div class="message-card__grammar" v-if="aiContent.grammar">
        <span class="grammar-label">{{ t('grammar.label') }}</span>{{ aiContent.grammar }}
      </div>

      <!-- Correction card -->
      <div class="message-card__correction" v-if="aiContent.correction">
        <div class="correction-header">
          <span class="correction-tag">{{ t('correction.tag') }}</span>
        </div>
        <div class="correction-body">
          <div class="correction-original">{{ t('correction.original') }}: {{ aiContent.correction.original }}</div>
          <div class="correction-corrected">{{ t('correction.corrected') }}: {{ aiContent.correction.corrected }}</div>
          <div class="correction-explanation">{{ aiContent.correction.explanation }}</div>
        </div>
      </div>

      <div class="message-card__footer">
        <button class="action-btn" @click="handleSave">
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/>
          </svg>
          {{ t('chat.save') }}
        </button>
      </div>

      <div class="message-card__next" v-if="aiContent.next_question">
        <span class="next-label">{{ t('chat.nextLabel') }}</span> {{ aiContent.next_question }}
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { AIMessage } from '@/api/chat'
import { playAudio } from '@/utils/audio'
import { t } from '@/i18n/ui'

const props = defineProps<{
  role: 'user' | 'assistant'
  content: string | AIMessage
  streaming?: boolean
  streamingText?: string
}>()

const emit = defineEmits<{
  play: [text: string]
  save: [item: AIMessage]
}>()

/**
 * Convert furigana notation like 漢{かん}字{じ} into HTML <ruby> tags.
 * Text immediately before {reading} becomes the <rb> base, {reading} becomes <rt>.
 * Plain text outside braces is emitted as-is.
 */
function furiganaHTML(text: string): string {
  if (!text) return ''
  const esc = (s: string) =>
    s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
  const parts: string[] = []
  let remaining = text
  const re = /^([^{}]*?)\{([^}]+)\}/
  while (remaining) {
    const m = remaining.match(re)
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

const aiContent = computed(() => {
  if (typeof props.content === 'string') {
    try {
      return JSON.parse(props.content) as AIMessage
    } catch {
      return {
        vietnamese: props.content,
        japanese: '',
        english: '',
        chinese: '',
        pronunciation_vi: '',
        pronunciation_ja: '',
        pronunciation_en: '',
        furigana: '',
        pinyin: '',
        explanation: '',
        grammar: '',
        next_question: '',
        correction: undefined,
      }
    }
  }
  return props.content
})

function handlePlay(lang: 'vi' | 'ja' | 'en' | 'zh', text: string) {
  playAudio(text, lang as 'vi' | 'ja' | 'en' | 'zh').catch(() => {})
  emit('play', text)
}

function handleSave() {
  if (typeof props.content !== 'string') {
    emit('save', props.content)
  }
}
</script>

<style scoped>
.message-card {
  margin-bottom: 20px;
}
.message-card--user {
  display: flex;
  justify-content: flex-end;
}
.message-bubble {
  background: #1E293B;
  color: white;
  padding: 12px 18px;
  border-radius: 16px 16px 4px 16px;
  max-width: 75%;
  word-wrap: break-word;
  line-height: 1.55;
  font-size: 14px;
  font-weight: 500;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
}
.message-card__ai {
  background: #FFFFFF;
  border-radius: 16px;
  padding: 20px;
  border: 1px solid var(--color-border);
  box-shadow: var(--shadow-xs);
  max-width: 90%;
}
.ai-header {
  display: flex;
  align-items: center;
  margin-bottom: 14px;
}
.ai-badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  font-weight: 600;
  color: #EA580C;
  background: #FFF7ED;
  padding: 3px 8px;
  border-radius: 6px;
}

.message-card__streaming {
  font-size: 15px;
  line-height: 1.6;
  color: #0F172A;
  min-height: 24px;
}
.streaming-cursor {
  animation: blink 1s infinite;
  color: #F97316;
  font-weight: bold;
}
@keyframes blink {
  0%, 50% { opacity: 1; }
  51%, 100% { opacity: 0; }
}

/* Multilingual language rows */
.lang-row {
  display: flex;
  align-items: baseline;
  gap: 10px;
  padding: 6px 0;
}
.lang-row--zh {
  border-top: 1px dashed #E2E8F0;
  padding-top: 10px;
  margin-top: 4px;
}
.lang-code-badge {
  font-size: 11px;
  font-weight: 800;
  padding: 2px 6px;
  border-radius: 4px;
  flex-shrink: 0;
  letter-spacing: 0.5px;
}
.vi-badge { background: #FFF7ED; color: #EA580C; border: 1px solid #FFEDD5; }
.ja-badge { background: #EEF2FF; color: #4F46E5; border: 1px solid #E0E7FF; }
.en-badge { background: #F1F5F9; color: #475569; border: 1px solid #E2E8F0; }
.zh-badge { background: #FEF2F2; color: #DC2626; border: 1px solid #FEE2E2; }
.lang-text-wrap {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.lang-text {
  font-size: 17px;
  font-weight: 700;
  letter-spacing: -0.2px;
  line-height: 1.5;
}
.lang-vi { color: #0F172A; }
.lang-ja { color: #475569; }
.lang-en { color: #64748B; }
.lang-zh { color: #1E293B; }
.lang-ipa {
  font-size: 12px;
  color: #9CA3AF;
  font-family: 'Lucida Sans Unicode', 'Arial Unicode MS', monospace;
  letter-spacing: 0.5px;
}
.lang-pinyin {
  font-size: 12px;
  color: #DC2626;
  font-weight: 500;
  letter-spacing: 0.5px;
}
ruby {
  ruby-position: over;
  font-size: inherit;
}

.lang-play {
  width: 30px;
  height: 30px;
  border-radius: 50%;
  border: 1px solid #E2E8F0;
  background: #F8FAFC;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.15s ease;
  flex-shrink: 0;
  color: #64748B;
}
.lang-play:hover {
  background: #F97316;
  color: white;
  border-color: #F97316;
}

.message-card__explanation {
  font-size: 14px;
  color: #475569;
  margin: 10px 0 6px;
  line-height: 1.5;
}
.message-card__grammar {
  background: #F8FAFC;
  border-left: 3px solid #F97316;
  padding: 10px 14px;
  border-radius: 6px;
  font-size: 13px;
  margin-bottom: 12px;
  line-height: 1.5;
  color: #334155;
}
.grammar-label {
  font-weight: 700;
  color: #EA580C;
}

/* Correction card */
.message-card__correction {
  background: #FFF7ED;
  border: 1px solid #FFEDD5;
  border-radius: 10px;
  padding: 14px;
  margin-bottom: 12px;
}
.correction-tag {
  font-weight: 700;
  color: #C2410C;
  font-size: 12px;
}
.correction-original {
  text-decoration: line-through;
  color: #94A3B8;
  font-size: 13px;
  margin: 6px 0 2px;
}
.correction-corrected {
  color: #EA580C;
  font-weight: 700;
  font-size: 15px;
  margin-bottom: 4px;
}
.correction-explanation {
  color: #574F4A;
  font-size: 13px;
  line-height: 1.4;
}

.message-card__footer {
  display: flex;
  gap: 8px;
  margin-bottom: 8px;
}
.action-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  background: transparent;
  border: 1px solid #E2E8F0;
  color: #64748B;
  font-size: 12px;
  font-weight: 600;
  padding: 5px 12px;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.15s ease;
}
.action-btn:hover {
  border-color: #F97316;
  color: #F97316;
  background: #FFF7ED;
}

.message-card__next {
  background: #F8FAFC;
  padding: 10px 14px;
  border-radius: 8px;
  font-size: 13px;
  color: #475569;
  border: 1px solid #E2E8F0;
  line-height: 1.4;
  margin-top: 8px;
}
.next-label {
  font-weight: 700;
  color: #334155;
}
</style>
