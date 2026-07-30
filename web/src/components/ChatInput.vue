<template>
  <div class="chat-input-wrapper">
    <div class="chat-input-box">
      <el-input
        v-model="inputText"
        type="textarea"
        :rows="1"
        :autosize="{ minRows: 1, maxRows: 4 }"
        placeholder="输入消息 (Enter 发送, Shift+Enter 换行)..."
        @keydown.enter.exact.prevent="handleSend"
        :disabled="loading"
        class="custom-textarea"
      />
      <el-button
        type="primary"
        :loading="loading"
        @click="handleSend"
        class="send-btn"
        :disabled="!inputText.trim()"
      >
        <span class="send-icon">🚀</span>
        <span class="send-text">发送</span>
      </el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'

const props = defineProps<{
  loading?: boolean
}>()

const emit = defineEmits<{
  send: [text: string]
}>()

const inputText = ref('')

function handleSend() {
  if (inputText.value.trim() && !props.loading) {
    emit('send', inputText.value.trim())
    inputText.value = ''
  }
}
</script>

<style scoped>
.chat-input-wrapper {
  padding: 16px 24px 20px;
  background: rgba(255, 255, 255, 0.85);
  backdrop-filter: blur(12px);
  border-top: 1px solid #E2E8F0;
}
.chat-input-box {
  display: flex;
  align-items: flex-end;
  gap: 12px;
  max-width: 900px;
  margin: 0 auto;
  background: white;
  padding: 6px 8px 6px 16px;
  border-radius: 20px;
  border: 1px solid #CBD5E1;
  box-shadow: 0 4px 20px -2px rgba(0, 0, 0, 0.05);
  transition: border-color 0.2s ease, box-shadow 0.2s ease;
}
.chat-input-box:focus-within {
  border-color: #10B981;
  box-shadow: 0 4px 24px -2px rgba(16, 185, 129, 0.2);
}
.custom-textarea :deep(.el-textarea__inner) {
  resize: none;
  border: none !important;
  box-shadow: none !important;
  padding: 8px 0;
  font-size: 15px;
  line-height: 1.5;
  color: #0F172A;
  background: transparent !important;
}
.send-btn {
  border-radius: 14px !important;
  height: 42px !important;
  padding: 0 20px !important;
  flex-shrink: 0;
}
.send-icon {
  margin-right: 4px;
}
</style>