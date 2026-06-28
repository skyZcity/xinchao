<template>
  <div class="voice-chat" :class="{ 'voice-active': isListening || isSpeaking }">
    <div class="voice-indicator" v-if="isListening">
      <div class="pulse-ring"></div>
      <div class="pulse-ring delay"></div>
      <span class="voice-status">正在听...</span>
    </div>

    <div class="voice-indicator" v-else-if="isSpeaking">
      <div class="speaking-wave">
        <span></span><span></span><span></span><span></span><span></span>
      </div>
      <span class="voice-status">AI 正在回答...</span>
    </div>

    <div class="voice-controls">
      <el-button
        v-if="!isActive"
        type="primary"
        circle
        size="large"
        class="voice-btn"
        @click="startVoiceMode"
      >
        <el-icon :size="24"><Microphone /></el-icon>
      </el-button>

      <el-button
        v-else-if="isListening"
        type="danger"
        circle
        size="large"
        class="voice-btn listening"
        @click="stopListening"
      >
        <el-icon :size="24"><Microphone /></el-icon>
      </el-button>

      <el-button
        v-else-if="isSpeaking"
        type="warning"
        circle
        size="large"
        class="voice-btn"
        @click="stopSpeaking"
      >
        <el-icon :size="24"><VideoPause /></el-icon>
      </el-button>

      <el-button
        v-else
        type="primary"
        circle
        size="large"
        class="voice-btn"
        @click="startListening"
      >
        <el-icon :size="24"><Microphone /></el-icon>
      </el-button>

      <el-button
        v-if="isActive"
        size="small"
        @click="stopVoiceMode"
        class="voice-exit"
      >
        退出语音
      </el-button>
    </div>

    <div v-if="transcript" class="voice-transcript">
      <div class="transcript-label">识别内容：</div>
      <div class="transcript-text">{{ transcript }}</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onUnmounted } from 'vue'
import { Microphone, VideoPause } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'

const props = defineProps<{
  language?: string
}>()

const emit = defineEmits<{
  transcript: [text: string]
  speakEnd: []
}>()

const isActive = ref(false)
const isListening = ref(false)
const isSpeaking = ref(false)
const transcript = ref('')

let recognition: any = null

function startVoiceMode() {
  isActive.value = true
  startListening()
}

function stopVoiceMode() {
  stopListening()
  stopSpeaking()
  isActive.value = false
  transcript.value = ''
}

function startListening() {
  const SpeechRecognition = (window as any).SpeechRecognition || (window as any).webkitSpeechRecognition
  if (!SpeechRecognition) {
    ElMessage.error('当前浏览器不支持语音识别')
    return
  }

  stopSpeaking()

  recognition = new SpeechRecognition()
  recognition.lang = props.language || 'vi-VN'
  recognition.interimResults = true
  recognition.continuous = false
  recognition.maxAlternatives = 1

  recognition.onstart = () => {
    isListening.value = true
    transcript.value = ''
  }

  recognition.onresult = (event: any) => {
    let finalText = ''
    let interimText = ''
    for (let i = 0; i < event.results.length; i++) {
      if (event.results[i].isFinal) {
        finalText += event.results[i][0].transcript
      } else {
        interimText += event.results[i][0].transcript
      }
    }
    transcript.value = finalText || interimText

    if (finalText) {
      isListening.value = false
      emit('transcript', finalText.trim())
    }
  }

  recognition.onerror = (event: any) => {
    isListening.value = false
    if (event.error === 'no-speech') {
      ElMessage.warning('没有检测到语音，请再试一次')
    } else if (event.error === 'not-allowed') {
      ElMessage.error('请允许麦克风权限')
    }
  }

  recognition.onend = () => {
    isListening.value = false
  }

  recognition.start()
}

function stopListening() {
  if (recognition) {
    recognition.stop()
    recognition = null
  }
  isListening.value = false
}

function speak(text: string) {
  stopListening()

  const utterance = new SpeechSynthesisUtterance(text)
  utterance.lang = 'vi-VN'
  utterance.rate = 0.9
  utterance.pitch = 1

  utterance.onstart = () => {
    isSpeaking.value = true
  }

  utterance.onend = () => {
    isSpeaking.value = false
    emit('speakEnd')
    if (isActive.value) {
      setTimeout(() => startListening(), 500)
    }
  }

  utterance.onerror = () => {
    isSpeaking.value = false
  }

  speechSynthesis.speak(utterance)
}

function stopSpeaking() {
  speechSynthesis.cancel()
  isSpeaking.value = false
}

onUnmounted(() => {
  stopVoiceMode()
})

defineExpose({ speak, isActive })
</script>

<style scoped>
.voice-chat {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  padding: 16px;
  border-radius: 16px;
  background: linear-gradient(135deg, #F0FDF4, #ECFDF5);
  transition: all 0.3s;
}
.voice-active {
  background: linear-gradient(135deg, #DBEAFE, #EDE9FE);
}
.voice-indicator {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  height: 60px;
  justify-content: center;
}
.voice-status {
  font-size: 13px;
  color: var(--color-text-secondary);
}
.pulse-ring {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  background: rgba(16, 185, 129, 0.3);
  animation: pulse 1.5s infinite;
}
.pulse-ring.delay {
  position: absolute;
  animation-delay: 0.5s;
}
@keyframes pulse {
  0% { transform: scale(0.8); opacity: 1; }
  100% { transform: scale(1.8); opacity: 0; }
}
.speaking-wave {
  display: flex;
  align-items: center;
  gap: 3px;
  height: 30px;
}
.speaking-wave span {
  display: block;
  width: 4px;
  height: 10px;
  background: #3B82F6;
  border-radius: 2px;
  animation: wave 1s ease-in-out infinite;
}
.speaking-wave span:nth-child(2) { animation-delay: 0.1s; }
.speaking-wave span:nth-child(3) { animation-delay: 0.2s; }
.speaking-wave span:nth-child(4) { animation-delay: 0.3s; }
.speaking-wave span:nth-child(5) { animation-delay: 0.4s; }
@keyframes wave {
  0%, 100% { height: 10px; }
  50% { height: 25px; }
}
.voice-controls {
  display: flex;
  align-items: center;
  gap: 12px;
}
.voice-btn {
  width: 56px !important;
  height: 56px !important;
  font-size: 20px;
}
.voice-btn.listening {
  animation: pulse-btn 1s infinite;
}
@keyframes pulse-btn {
  0%, 100% { box-shadow: 0 0 0 0 rgba(239, 68, 68, 0.4); }
  50% { box-shadow: 0 0 0 12px rgba(239, 68, 68, 0); }
}
.voice-exit {
  font-size: 12px;
}
.voice-transcript {
  text-align: center;
  max-width: 300px;
}
.transcript-label {
  font-size: 11px;
  color: var(--color-text-secondary);
  margin-bottom: 4px;
}
.transcript-text {
  font-size: 14px;
  color: var(--color-text);
}
</style>
