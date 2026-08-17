<template>
  <div class="follow-along-card">
    <div class="follow-header">
      <span class="follow-label">跟读练习</span>
      <div class="follow-step">{{ stepText }}</div>
    </div>

    <div class="follow-content">
      <div class="target-sentence">
        <div class="sentence-vietnamese">{{ vietnamese }}</div>
        <div class="sentence-pronunciation">{{ pronunciation }}</div>
        <div class="sentence-chinese">{{ chinese }}</div>
      </div>

      <div class="follow-actions">
        <el-button
          v-if="step === 'listen'"
          type="primary"
          size="large"
          @click="playAndAdvance"
        >
          播放并跟读
        </el-button>

        <el-button
          v-if="step === 'speak'"
          :type="recording ? 'danger' : 'primary'"
          size="large"
          @click="toggleRecording"
        >
          {{ recording ? `停止录音 (${recordingTime}s)` : '开始录音' }}
        </el-button>

        <el-button
          v-if="step === 'result'"
          type="primary"
          size="large"
          @click="reset"
        >
          再试一次
        </el-button>
      </div>

      <div v-if="step === 'result' && score !== null" class="follow-result">
        <div class="result-score" :class="scoreClass">
          <div class="score-number">{{ score }}</div>
          <div class="score-label">分</div>
        </div>
        <div class="result-feedback">{{ feedback }}</div>
        <div v-if="recognizedText" class="result-recognized">
          识别结果：{{ recognizedText }}
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import { evaluatePronunciation } from '@/api/pronunciation'
import { playAudio } from '@/utils/audio'

const props = defineProps<{
  vietnamese: string
  pronunciation: string
  chinese: string
}>()

const step = ref<'listen' | 'speak' | 'result'>('listen')
const recording = ref(false)
const recordingTime = ref(0)
const score = ref<number | null>(null)
const feedback = ref('')
const recognizedText = ref('')

let mediaRecorder: MediaRecorder | null = null
let audioChunks: Blob[] = []
let timer: ReturnType<typeof setInterval> | null = null

const stepText = computed(() => {
  switch (step.value) {
    case 'listen': return '第一步：听示范'
    case 'speak': return '第二步：跟读'
    case 'result': return '评分结果'
  }
})

const scoreClass = computed(() => {
  if (score.value === null) return ''
  if (score.value! >= 90) return 'score-excellent'
  if (score.value! >= 70) return 'score-good'
  if (score.value! >= 50) return 'score-fair'
  return 'score-poor'
})

async function playAndAdvance() {
  await playAudio(props.vietnamese, 'vi')
  step.value = 'speak'
}

async function toggleRecording() {
  if (recording.value) {
    stopRecording()
  } else {
    await startRecording()
  }
}

async function startRecording() {
  try {
    const stream = await navigator.mediaDevices.getUserMedia({ audio: true })
    mediaRecorder = new MediaRecorder(stream, { mimeType: 'audio/webm' })
    audioChunks = []

    mediaRecorder.ondataavailable = (e) => {
      if (e.data.size > 0) audioChunks.push(e.data)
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
      if (recordingTime.value >= 15) stopRecording()
    }, 1000)
  } catch {
    ElMessage.error('无法访问麦克风')
  }
}

function stopRecording() {
  if (mediaRecorder && recording.value) {
    mediaRecorder.stop()
    recording.value = false
    if (timer) { clearInterval(timer); timer = null }
  }
}

async function evaluateAudio(audioBlob: Blob) {
  try {
    const res = await evaluatePronunciation(audioBlob, props.vietnamese)
    if (res.code === 0) {
      score.value = res.data.score
      feedback.value = res.data.feedback
      recognizedText.value = res.data.recognized
      step.value = 'result'
    }
  } catch {
    ElMessage.error('评估失败')
  }
}

function reset() {
  step.value = 'listen'
  score.value = null
  feedback.value = ''
  recognizedText.value = ''
  recordingTime.value = 0
}

// Release the microphone MediaStream and stop the recording timer if the
// component is unmounted mid-recording.
onUnmounted(() => {
  stopRecording()
})
</script>

<style scoped>
.follow-along-card {
  background: linear-gradient(135deg, #F0FDF4, #ECFDF5);
  border: 1px solid #BBF7D0;
  border-radius: 16px;
  padding: 20px;
  margin-top: 12px;
}
.follow-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}
.follow-label {
  font-size: 14px;
  font-weight: 600;
  color: #059669;
}
.follow-step {
  font-size: 12px;
  color: #6B7280;
  background: white;
  padding: 4px 12px;
  border-radius: 20px;
}
.follow-content {
  text-align: center;
}
.target-sentence {
  margin-bottom: 20px;
}
.sentence-vietnamese {
  font-size: 22px;
  font-weight: 600;
  color: #059669;
  margin-bottom: 4px;
}
.sentence-pronunciation {
  font-size: 14px;
  color: #6B7280;
  margin-bottom: 4px;
}
.sentence-chinese {
  font-size: 14px;
  color: #374151;
}
.follow-actions {
  margin-bottom: 20px;
}
.follow-result {
  background: white;
  border-radius: 12px;
  padding: 20px;
}
.result-score {
  display: inline-flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  width: 80px;
  height: 80px;
  border-radius: 50%;
  margin-bottom: 12px;
}
.score-excellent { background: #D1FAE5; color: #059669; }
.score-good { background: #DBEAFE; color: #2563EB; }
.score-fair { background: #FEF3C7; color: #D97706; }
.score-poor { background: #FEE2E2; color: #DC2626; }
.score-number {
  font-size: 28px;
  font-weight: 700;
  line-height: 1;
}
.score-label {
  font-size: 12px;
}
.result-feedback {
  font-size: 14px;
  color: #374151;
  margin-bottom: 8px;
}
.result-recognized {
  font-size: 13px;
  color: #6B7280;
}
</style>
