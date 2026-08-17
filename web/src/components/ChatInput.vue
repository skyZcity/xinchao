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
        size="default"
        :loading="loading"
        :disabled="!inputText.trim() || loading"
        @click="handleSend"
        class="send-btn"
      >
        发送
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
  padding: 16px 24px;
  background: #FFFFFF;
  border-top: 1px solid var(--color-border);
}
.chat-input-box {
  display: flex;
  align-items: flex-end;
  gap: 12px;
  max-width: 860px;
  margin: 0 auto;
  background: white;
  padding: 6px 6px 6px 14px;
  border-radius: 12px;
  border: 1px solid #CBD5E1;
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}
.chat-input-box:focus-within {
  border-color: #F97316;
  box-shadow: 0 0 0 1px #F97316;
}
.custom-textarea :deep(.el-textarea__inner) {
  resize: none;
  border: none !important;
  box-shadow: none !important;
  padding: 6px 0;
  font-size: 14px;
  line-height: 1.5;
  color: #0F172A;
  background: transparent !important;
}
.send-btn {
  border-radius: 8px !important;
  height: 38px !important;
  padding: 0 18px !important;
  font-size: 14px !important;
  flex-shrink: 0;
}
</style>