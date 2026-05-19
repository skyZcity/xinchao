<template>
  <div class="message-card" :class="[`message-card--${role}`]">
    <!-- User message -->
    <div v-if="role === 'user'" class="message-card__user">
      <div class="message-bubble">{{ content }}</div>
    </div>

    <!-- AI message -->
    <div v-else class="message-card__ai">
      <div class="message-card__vietnamese">{{ aiContent.vietnamese }}</div>
      <div class="message-card__chinese">{{ aiContent.chinese }}</div>
      <div class="message-card__pronunciation">
        <span class="pronunciation-label">发音：</span>
        {{ aiContent.pronunciation }}
      </div>
      <div class="message-card__explanation" v-if="aiContent.explanation">
        {{ aiContent.explanation }}
      </div>
      <div class="message-card__grammar" v-if="aiContent.grammar">
        <span class="grammar-label">语法：</span>{{ aiContent.grammar }}
      </div>
      <div class="message-card__actions">
        <el-button size="small" @click="handlePlay">
          🔊 播放
        </el-button>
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

const props = defineProps<{
  role: 'user' | 'assistant'
  content: string | AIMessage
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
        chinese: '',
        pronunciation: '',
        explanation: '',
        grammar: '',
        next_question: '',
      }
    }
  }
  return props.content
})

function handlePlay() {
  emit('play', aiContent.value.vietnamese)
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
.message-card__vietnamese {
  font-size: 24px;
  font-weight: 600;
  color: var(--color-primary);
  margin-bottom: 8px;
}
.message-card__chinese {
  font-size: 18px;
  color: var(--color-text);
  margin-bottom: 8px;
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