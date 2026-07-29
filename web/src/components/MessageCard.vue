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

    <!-- AI message - structured trilingual -->
    <div v-else class="message-card__ai">
      <!-- Vietnamese -->
      <div class="lang-row" v-if="aiContent.vietnamese">
        <span class="lang-flag">🇻🇳</span>
        <span class="lang-text lang-vi">{{ aiContent.vietnamese }}</span>
        <button class="lang-play" @click="handlePlay('vi', aiContent.vietnamese)" title="播放越南语">▶</button>
      </div>
      <!-- Japanese -->
      <div class="lang-row" v-if="aiContent.japanese">
        <span class="lang-flag">🇯🇵</span>
        <span class="lang-text lang-ja">{{ aiContent.japanese }}</span>
        <button class="lang-play" @click="handlePlay('ja', aiContent.japanese)" title="播放日语">▶</button>
      </div>
      <!-- English -->
      <div class="lang-row" v-if="aiContent.english">
        <span class="lang-flag">🇬🇧</span>
        <span class="lang-text lang-en">{{ aiContent.english }}</span>
        <button class="lang-play" @click="handlePlay('en', aiContent.english)" title="播放英语">▶</button>
      </div>

      <!-- Pronunciation -->
      <div class="pronunciation-row" v-if="hasPronunciation">
        <span class="pronunciation-tag" v-if="aiContent.pronunciation_vi || aiContent.pronunciation">
          🇻🇳 {{ aiContent.pronunciation_vi || aiContent.pronunciation }}
        </span>
        <span class="pronunciation-tag" v-if="aiContent.pronunciation_ja">
          🇯🇵 {{ aiContent.pronunciation_ja }}
        </span>
        <span class="pronunciation-tag" v-if="aiContent.pronunciation_en">
          🇬🇧 {{ aiContent.pronunciation_en }}
        </span>
      </div>

      <!-- Chinese explanation -->
      <div class="message-card__chinese" v-if="aiContent.chinese">
        💬 {{ aiContent.chinese }}
      </div>

      <div class="message-card__explanation" v-if="aiContent.explanation">
        {{ aiContent.explanation }}
      </div>
      <div class="message-card__grammar" v-if="aiContent.grammar">
        <span class="grammar-label">语法：</span>{{ aiContent.grammar }}
      </div>

      <!-- Correction card -->
      <div class="message-card__correction" v-if="aiContent.correction">
        <div class="correction-label">纠错</div>
        <div class="correction-original">{{ aiContent.correction.original }}</div>
        <div class="correction-arrow">→</div>
        <div class="correction-corrected">{{ aiContent.correction.corrected }}</div>
        <div class="correction-explanation">{{ aiContent.correction.explanation }}</div>
        <div class="correction-saved">已自动收藏到生词本</div>
      </div>

      <div class="message-card__actions">
        <el-button size="small" @click="handleSave">
          ⭐ 收藏
        </el-button>
      </div>
      <div class="message-card__next" v-if="aiContent.next_question">
        {{ aiContent.next_question }}
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { AIMessage } from '@/api/chat'
import { playAudio } from '@/utils/audio'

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
        explanation: '',
        grammar: '',
        next_question: '',
        correction: undefined,
      }
    }
  }
  return props.content
})

const hasPronunciation = computed(() => {
  const c = aiContent.value
  return c.pronunciation_vi || c.pronunciation || c.pronunciation_ja || c.pronunciation_en
})

function handlePlay(lang: 'vi' | 'ja' | 'en', text: string) {
  playAudio(text, lang).catch(() => {})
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
  margin-bottom: 16px;
}
.message-card--user {
  display: flex;
  justify-content: flex-end;
}
.message-bubble {
  background: var(--color-primary);
  color: white;
  padding: 12px 16px;
  border-radius: 16px 16px 4px 16px;
  max-width: 70%;
  word-wrap: break-word;
  line-height: 1.5;
}
.message-card__ai {
  background: white;
  border-radius: 16px;
  padding: 20px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.08);
  max-width: 85%;
}
.message-card__streaming {
  font-size: 16px;
  line-height: 1.6;
  color: var(--color-text);
  min-height: 24px;
}
.streaming-cursor {
  animation: blink 1s infinite;
  color: var(--color-primary);
}
@keyframes blink {
  0%, 50% { opacity: 1; }
  51%, 100% { opacity: 0; }
}

/* Trilingual language rows */
.lang-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 6px 0;
}
.lang-flag {
  font-size: 20px;
  flex-shrink: 0;
}
.lang-text {
  font-size: 20px;
  font-weight: 600;
  flex: 1;
}
.lang-vi { color: #DC2626; }
.lang-ja { color: #7C3AED; }
.lang-en { color: #2563EB; }
.lang-play {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  border: 1px solid #E5E7EB;
  background: #F9FAFB;
  cursor: pointer;
  font-size: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.2s;
  flex-shrink: 0;
}
.lang-play:hover {
  background: var(--color-primary);
  color: white;
  border-color: var(--color-primary);
}

/* Pronunciation row */
.pronunciation-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin: 8px 0;
}
.pronunciation-tag {
  font-size: 13px;
  color: #6B7280;
  background: #F3F4F6;
  padding: 4px 10px;
  border-radius: 12px;
}

.message-card__chinese {
  font-size: 15px;
  color: var(--color-text);
  margin: 8px 0;
}
.message-card__pronunciation {
  color: var(--color-text-secondary);
  font-size: 14px;
  margin-bottom: 12px;
}
.pronunciation-label {
  color: var(--color-text-secondary);
}
.message-card__explanation {
  font-size: 14px;
  color: var(--color-text);
  margin-bottom: 8px;
  line-height: 1.6;
}
.message-card__grammar {
  background: #F3F4F6;
  padding: 12px;
  border-radius: 8px;
  font-size: 14px;
  margin-bottom: 12px;
  line-height: 1.5;
}
.grammar-label {
  font-weight: 500;
  margin-right: 4px;
}
.message-card__correction {
  background: #FFF7ED;
  border: 1px solid #FDBA74;
  border-radius: 8px;
  padding: 12px;
  margin-bottom: 12px;
}
.correction-label {
  font-weight: 600;
  color: #EA580C;
  margin-bottom: 8px;
  font-size: 14px;
}
.correction-original {
  text-decoration: line-through;
  color: #9CA3AF;
  font-size: 14px;
  margin-bottom: 4px;
}
.correction-arrow {
  color: #EA580C;
  font-size: 14px;
  margin-bottom: 4px;
}
.correction-corrected {
  color: #16A34A;
  font-weight: 500;
  font-size: 16px;
  margin-bottom: 4px;
}
.correction-explanation {
  color: #78716C;
  font-size: 13px;
  line-height: 1.5;
  margin-bottom: 8px;
}
.correction-saved {
  font-size: 12px;
  color: #16A34A;
}
.message-card__actions {
  display: flex;
  gap: 8px;
  margin-bottom: 12px;
}
.message-card__next {
  background: #ECFDF5;
  padding: 12px;
  border-radius: 8px;
  font-size: 14px;
  color: var(--color-primary-dark);
  border-left: 3px solid var(--color-primary);
  line-height: 1.5;
}
</style>
