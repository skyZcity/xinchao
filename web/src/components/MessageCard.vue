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
      <div class="ai-header">
        <div class="ai-avatar">🤖</div>
        <span class="ai-name">XinChao AI 导师</span>
      </div>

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
        <span class="grammar-label">💡 语法解析：</span>{{ aiContent.grammar }}
      </div>

      <!-- Correction card -->
      <div class="message-card__correction" v-if="aiContent.correction">
        <div class="correction-label">🎯 智能纠错</div>
        <div class="correction-content">
          <div class="correction-original">原句: {{ aiContent.correction.original }}</div>
          <div class="correction-arrow">↓ 推荐地道表达</div>
          <div class="correction-corrected">{{ aiContent.correction.corrected }}</div>
          <div class="correction-explanation">{{ aiContent.correction.explanation }}</div>
        </div>
        <div class="correction-saved">✨ 已自动记入生词辅导库</div>
      </div>

      <div class="message-card__actions">
        <el-button size="small" @click="handleSave" class="action-btn">
          ⭐ 收藏该对话
        </el-button>
      </div>
      <div class="message-card__next" v-if="aiContent.next_question">
        <span class="next-icon">💡 拓展引导：</span> {{ aiContent.next_question }}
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
  margin-bottom: 24px;
  animation: fadeInUp 0.4s ease;
}
.message-card--user {
  display: flex;
  justify-content: flex-end;
}
.message-bubble {
  background: linear-gradient(135deg, #10B981, #059669);
  color: white;
  padding: 14px 20px;
  border-radius: 20px 20px 4px 20px;
  max-width: 75%;
  word-wrap: break-word;
  line-height: 1.5;
  font-size: 15px;
  font-weight: 500;
  box-shadow: 0 4px 14px rgba(16, 185, 129, 0.25);
}
.message-card__ai {
  background: #FFFFFF;
  border-radius: 20px;
  padding: 24px;
  border: 1px solid #E2E8F0;
  box-shadow: 0 4px 20px -2px rgba(0, 0, 0, 0.05);
  max-width: 88%;
}
.ai-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 16px;
  padding-bottom: 10px;
  border-bottom: 1px dashed #F1F5F9;
}
.ai-avatar {
  font-size: 18px;
  width: 28px;
  height: 28px;
  border-radius: 8px;
  background: #ECFDF5;
  display: flex;
  align-items: center;
  justify-content: center;
}
.ai-name {
  font-size: 13px;
  font-weight: 700;
  color: #64748B;
}

.message-card__streaming {
  font-size: 16px;
  line-height: 1.6;
  color: #0F172A;
  min-height: 24px;
}
.streaming-cursor {
  animation: blink 1s infinite;
  color: #10B981;
  font-weight: bold;
}
@keyframes blink {
  0%, 50% { opacity: 1; }
  51%, 100% { opacity: 0; }
}

/* Trilingual language rows */
.lang-row {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 0;
}
.lang-flag {
  font-size: 22px;
  flex-shrink: 0;
}
.lang-text {
  font-size: 20px;
  font-weight: 700;
  flex: 1;
  letter-spacing: -0.3px;
}
.lang-vi { color: #DC2626; }
.lang-ja { color: #6366F1; }
.lang-en { color: #2563EB; }
.lang-play {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  border: 1px solid #E2E8F0;
  background: #F8FAFC;
  cursor: pointer;
  font-size: 13px;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1);
  flex-shrink: 0;
  color: #475569;
}
.lang-play:hover {
  background: #10B981;
  color: white;
  border-color: #10B981;
  transform: scale(1.08);
  box-shadow: 0 4px 12px rgba(16, 185, 129, 0.3);
}

/* Pronunciation row */
.pronunciation-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin: 10px 0;
}
.pronunciation-tag {
  font-size: 13px;
  color: #475569;
  background: #F1F5F9;
  padding: 5px 12px;
  border-radius: 9999px;
  font-weight: 500;
}

.message-card__chinese {
  font-size: 16px;
  color: #1E293B;
  margin: 12px 0 8px;
  font-weight: 500;
}
.message-card__explanation {
  font-size: 14px;
  color: #475569;
  margin-bottom: 10px;
  line-height: 1.6;
}
.message-card__grammar {
  background: #F8FAFC;
  border-left: 3px solid #6366F1;
  padding: 12px 16px;
  border-radius: 12px;
  font-size: 14px;
  margin-bottom: 14px;
  line-height: 1.6;
  color: #334155;
}
.grammar-label {
  font-weight: 700;
  color: #4F46E5;
}

/* Correction card */
.message-card__correction {
  background: #FFFBEB;
  border: 1px solid #FCD34D;
  border-radius: 14px;
  padding: 16px;
  margin-bottom: 14px;
}
.correction-label {
  font-weight: 800;
  color: #D97706;
  margin-bottom: 10px;
  font-size: 14px;
}
.correction-original {
  text-decoration: line-through;
  color: #94A3B8;
  font-size: 14px;
}
.correction-arrow {
  color: #D97706;
  font-size: 12px;
  font-weight: 700;
  margin: 4px 0;
}
.correction-corrected {
  color: #059669;
  font-weight: 700;
  font-size: 16px;
  margin-bottom: 6px;
}
.correction-explanation {
  color: #475569;
  font-size: 13px;
  line-height: 1.5;
  margin-bottom: 8px;
}
.correction-saved {
  font-size: 12px;
  color: #059669;
  font-weight: 600;
}

.message-card__actions {
  display: flex;
  gap: 8px;
  margin-bottom: 14px;
}
.action-btn {
  border-radius: 9999px !important;
  border: 1px solid #E2E8F0 !important;
  color: #64748B !important;
}
.action-btn:hover {
  border-color: #10B981 !important;
  color: #10B981 !important;
}

.message-card__next {
  background: #ECFDF5;
  padding: 12px 16px;
  border-radius: 12px;
  font-size: 14px;
  color: #047857;
  border: 1px solid #A7F3D0;
  line-height: 1.5;
}
.next-icon {
  font-weight: 700;
}
</style>
