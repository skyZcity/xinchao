<template>
  <div class="pronunciation-card">
    <div class="pronunciation-header">
      <span class="pronunciation-label">发音练习</span>
      <div class="pronunciation-score" v-if="score !== null">
        <div class="score-circle" :class="scoreClass">
          {{ score }}
        </div>
        <span class="score-text">{{ feedback }}</span>
      </div>
    </div>

    <div class="pronunciation-target">
      <div class="target-text">{{ expectedText }}</div>
      <el-button size="small" @click="$emit('play', expectedText)">
        播放
      </el-button>
    </div>

    <div v-if="recognizedText" class="pronunciation-result">
      <div class="result-label">识别结果：</div>
      <div class="result-text">{{ recognizedText }}</div>
    </div>

    <div v-if="details.length > 0" class="pronunciation-details">
      <span
        v-for="(detail, idx) in details"
        :key="idx"
        :class="['detail-' + detail.type]"
      >
        {{ detail.expected || detail.recognized }}
      </span>
    </div>

    <div class="pronunciation-actions">
      <el-button
        v-if="!recording && !evaluating"
        type="primary"
        @click="startRecording"
      >
        开始录音
      </el-button>
      <el-button
        v-if="recording"
        type="danger"
        @click="stopRecording"
      >
        停止录音 ({{ recordingTime }}s)
      </el-button>
      <el-button
        v-if="evaluating"
        loading
      >
        评分中...
      </el-button>
      <el-button
        v-if="score !== null && !recording"
        @click="reset"
      >
        重新尝试
      </el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { evaluatePronunciation, type PronunciationScore } from '@/api/pronunciation'

const props = defineProps<{
  expectedText: string
}>()

defineEmits<{
  play: [text: string]
}>()

const score = ref<number | null>(null)
const feedback = ref('')
const recognizedText = ref('')
const details = ref<PronunciationScore['details']>([])
const recording = ref(false)
const evaluating = ref(false)
const recordingTime = ref(0)

let mediaRecorder: MediaRecorder | null = null
let audioChunks: Blob[] = []
let timer: ReturnType<typeof setInterval> | null = null

const scoreClass = computed(() => {
  if (score.value === null) return ''
  if (score.value >= 90) return 'score-excellent'
  if (score.value >= 70) return 'score-good'
  if (score.value >= 50) return 'score-fair'
  return 'score-poor'
})

async function startRecording() {
  try {
    const stream = await navigator.mediaDevices.getUserMedia({ audio: true })
    mediaRecorder = new MediaRecorder(stream, { mimeType: 'audio/webm' })
    audioChunks = []

    mediaRecorder.ondataavailable = (e) => {
      if (e.data.size > 0) {
        audioChunks.push(e.data)
      }
    }

    mediaRecorder.onstop = async () => {
      stream.getTracks().forEach(t => t.stop())
      const audioBlob = new Blob(audioChunks, { type: 'audio/webm' })
      await evaluateAudio(audioBlob)
    }

    mediaRecorder.start()
    recording.value = true
    recordingTime.value = 0
    timer = setInterval(() => {
      recordingTime.value++
      if (recordingTime.value >= 30) {
        stopRecording()
      }
    }, 1000)
  } catch {
    ElMessage.error('无法访问麦克风，请检查权限设置')
  }
}

function stopRecording() {
  if (mediaRecorder && recording.value) {
    mediaRecorder.stop()
    recording.value = false
    if (timer) {
      clearInterval(timer)
      timer = null
    }
  }
}

async function evaluateAudio(audioBlob: Blob) {
  evaluating.value = true
  try {
    const res = await evaluatePronunciation(audioBlob, props.expectedText)
    if (res.code === 0) {
      score.value = res.data.score
      feedback.value = res.data.feedback
      recognizedText.value = res.data.recognized
      details.value = res.data.details
    }
  } catch {
    ElMessage.error('发音评估失败，请重试')
  } finally {
    evaluating.value = false
  }
}

function reset() {
  score.value = null
  feedback.value = ''
  recognizedText.value = ''
  details.value = []
  recordingTime.value = 0
}
</script>

<style scoped>
.pronunciation-card {
  background: #F9FAFB;
  border-radius: 12px;
  padding: 16px;
  margin-top: 8px;
}
.pronunciation-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}
.pronunciation-label {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-secondary);
}
.pronunciation-score {
  display: flex;
  align-items: center;
  gap: 8px;
}
.score-circle {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 14px;
  font-weight: 700;
  color: white;
}
.score-excellent { background: #10B981; }
.score-good { background: #3B82F6; }
.score-fair { background: #F59E0B; }
.score-poor { background: #EF4444; }
.score-text {
  font-size: 12px;
  color: var(--color-text-secondary);
  max-width: 150px;
}
.pronunciation-target {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: white;
  padding: 12px;
  border-radius: 8px;
  margin-bottom: 12px;
}
.target-text {
  font-size: 18px;
  font-weight: 500;
  color: var(--color-primary);
}
.pronunciation-result {
  margin-bottom: 12px;
}
.result-label {
  font-size: 12px;
  color: var(--color-text-secondary);
  margin-bottom: 4px;
}
.result-text {
  font-size: 15px;
}
.pronunciation-details {
  margin-bottom: 12px;
  font-size: 16px;
  line-height: 2;
}
.detail-correct {
  color: #10B981;
}
.detail-replace {
  color: #EF4444;
  text-decoration: underline;
}
.detail-missing {
  color: #F59E0B;
  opacity: 0.6;
}
.detail-extra {
  color: #6B7280;
  font-style: italic;
}
.pronunciation-actions {
  display: flex;
  gap: 8px;
}
</style>
