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

    <div v-if="score !== null && breakdown" class="score-breakdown">
      <div class="breakdown-item">
        <div class="breakdown-label">文字</div>
        <el-progress :percentage="breakdown.char_score" :stroke-width="6" :show-text="false" color="#3B82F6" />
        <span class="breakdown-value">{{ breakdown.char_score }}</span>
      </div>
      <div class="breakdown-item">
        <div class="breakdown-label">声调</div>
        <el-progress :percentage="breakdown.tone_score" :stroke-width="6" :show-text="false" color="#10B981" />
        <span class="breakdown-value">{{ breakdown.tone_score }}</span>
      </div>
      <div class="breakdown-item">
        <div class="breakdown-label">词汇</div>
        <el-progress :percentage="breakdown.word_score" :stroke-width="6" :show-text="false" color="#F59E0B" />
        <span class="breakdown-value">{{ breakdown.word_score }}</span>
      </div>
    </div>

    <div v-if="toneAnalysis && toneAnalysis.errors.length > 0" class="tone-errors">
      <div class="section-title">声调问题</div>
      <div class="tone-error-list">
        <div v-for="(err, idx) in toneAnalysis.errors" :key="idx" class="tone-error-item">
          <span class="tone-char">{{ err.char }}</span>
          <span class="tone-expected">{{ err.expected_tone }}</span>
          <span class="tone-arrow">→</span>
          <span class="tone-recognized">{{ err.recognized_tone }}</span>
        </div>
      </div>
      <div class="tone-summary">{{ toneAnalysis.summary }}</div>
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
import { ref, computed, onUnmounted } from 'vue'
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
const toneAnalysis = ref<PronunciationScore['tone_analysis']>(undefined)
const breakdown = ref<PronunciationScore['breakdown']>(undefined)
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
      toneAnalysis.value = res.data.tone_analysis
      breakdown.value = res.data.breakdown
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
  toneAnalysis.value = undefined
  breakdown.value = undefined
  recordingTime.value = 0
}

// Release the microphone MediaStream and stop the recording timer if the
// component is unmounted mid-recording (e.g. user navigates away). Without
// this the media stream stays open and the interval keeps firing on a
// detached component.
onUnmounted(() => {
  stopRecording()
})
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
.score-breakdown {
  display: flex;
  gap: 16px;
  margin-bottom: 12px;
  background: white;
  padding: 12px;
  border-radius: 8px;
}
.breakdown-item {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.breakdown-label {
  font-size: 11px;
  color: var(--color-text-secondary);
}
.breakdown-value {
  font-size: 12px;
  font-weight: 600;
  text-align: right;
}
.tone-errors {
  background: #FEF3C7;
  border: 1px solid #FDE68A;
  border-radius: 8px;
  padding: 12px;
  margin-bottom: 12px;
}
.section-title {
  font-size: 12px;
  font-weight: 600;
  color: #92400E;
  margin-bottom: 8px;
}
.tone-error-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.tone-error-item {
  display: flex;
  align-items: center;
  gap: 4px;
  background: white;
  padding: 4px 8px;
  border-radius: 6px;
  font-size: 13px;
}
.tone-char {
  font-weight: 600;
}
.tone-expected {
  color: #10B981;
}
.tone-arrow {
  color: #9CA3AF;
}
.tone-recognized {
  color: #EF4444;
}
.tone-summary {
  font-size: 12px;
  color: #92400E;
  margin-top: 8px;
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
