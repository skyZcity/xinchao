<script setup lang="ts">
import { ref, onMounted } from 'vue'
import AppHeader from '@/components/AppHeader.vue'
import { listChallenges, createChallenge, claimChallenge, type WeeklyChallenge } from '@/api/social'
import { ElMessage } from 'element-plus'

const challenges = ref<WeeklyChallenge[]>([])
const loading = ref(true)

// Create form
const showCreate = ref(false)
const formType = ref('send_messages')
const formTarget = ref(20)
const formReward = ref(80)
const formError = ref('')
const submitLoading = ref(false)

const CHALLENGE_LABELS: Record<string, string> = {
  send_messages: '发送消息',
  learn_vocab: '学习生词',
  start_conversation: '开启对话',
}

const CHALLENGE_ICONS: Record<string, string> = {
  send_messages: '💬',
  learn_vocab: '📖',
  start_conversation: '🗣️',
}

onMounted(async () => {
  try {
    const res = await listChallenges()
    challenges.value = res.challenges
  } catch {
    // empty
  } finally {
    loading.value = false
  }
})

function weekLabel(ws: string, we: string) {
  return `${(ws || '').slice(0, 10)} ~ ${(we || '').slice(0, 10)}`
}

function progressPct(c: WeeklyChallenge) {
  if (!c.target) return 0
  return Math.min(100, Math.round((c.progress / c.target) * 100))
}

async function handleSubmit() {
  formError.value = ''
  if (formTarget.value <= 0 || formReward.value <= 0) {
    formError.value = '目标和奖励必须大于 0'
    return
  }
  submitLoading.value = true
  try {
    await createChallenge(formType.value, formTarget.value, formReward.value)
    ElMessage.success('周挑战已设置')
    showCreate.value = false
    const res = await listChallenges()
    challenges.value = res.challenges
  } catch (e: any) {
    formError.value = e?.response?.data?.message || e?.message || '设置失败'
  } finally {
    submitLoading.value = false
  }
}

async function handleClaim(c: WeeklyChallenge) {
  try {
    await claimChallenge(c.id)
    ElMessage.success('🎉 挑战奖励已领取！')
    const res = await listChallenges()
    challenges.value = res.challenges
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.message || e?.message || '领取失败')
  }
}
</script>

<template>
  <div class="wc-page">
    <AppHeader />

    <div class="wc-container">
      <div class="hero">
        <div class="hero-icon">🎯</div>
        <h1 class="hero-title">周挑战</h1>
        <p class="hero-subtitle">设定每周目标，完成后领取积分奖励</p>
      </div>

      <div class="actions">
        <el-button type="primary" @click="showCreate = !showCreate">
          {{ showCreate ? '收起' : '+ 设置新挑战' }}
        </el-button>
        <el-button @click="listChallenges().then(r => challenges = r.challenges).catch(()=>{})">
          刷新
        </el-button>
      </div>

      <!-- Create form -->
      <div v-if="showCreate" class="card create-card">
        <h2 class="card-title">设置本周挑战</h2>
        <div class="form-grid">
          <div class="form-field">
            <label>挑战类型</label>
            <el-select v-model="formType" style="width:100%">
              <el-option
                v-for="(label, key) in CHALLENGE_LABELS"
                :key="key"
                :label="`${CHALLENGE_ICONS[key]} ${label}`"
                :value="key"
              />
            </el-select>
          </div>
          <div class="form-field">
            <label>目标值（本周完成次数）</label>
            <el-input-number v-model="formTarget" :min="1" :max="1000" style="width:100%" />
          </div>
          <div class="form-field">
            <label>完成奖励（积分）</label>
            <el-input-number v-model="formReward" :min="1" :max="500" style="width:100%" />
          </div>
        </div>
        <p v-if="formError" class="error-text">{{ formError }}</p>
        <div class="form-actions">
          <el-button type="primary" :loading="submitLoading" @click="handleSubmit">
            确认设置
          </el-button>
        </div>
      </div>

      <div v-if="loading" class="loading">加载中…</div>

      <div v-else-if="challenges.length === 0" class="empty">
        本周还没有设置挑战，设定一个目标开始吧 🌱
      </div>

      <div v-else class="challenge-list">
        <div v-for="c in challenges" :key="c.id" class="card challenge-card">
          <div class="ch-header">
            <div class="ch-icon">{{ CHALLENGE_ICONS[c.challenge_type] || '🎯' }}</div>
            <div class="ch-info">
              <div class="ch-type">{{ CHALLENGE_LABELS[c.challenge_type] || c.challenge_type }}</div>
              <div class="ch-week text-muted">{{ weekLabel(c.week_start, c.week_end) }}</div>
            </div>
            <div class="ch-reward">🪙 {{ c.reward }} 积分</div>
          </div>

          <div class="progress-bar-wrap">
            <div
              class="progress-bar-fill"
              :style="{ width: progressPct(c) + '%' }"
              :class="{ 'progress-bar-fill--done': c.completed }"
            />
          </div>
          <div class="ch-progress">
            进度：{{ c.progress }} / {{ c.target }}
            <span v-if="c.completed" class="completed-tag">✅ 已完成</span>
            <span v-else-if="c.progress >= c.target" class="completed-tag">🎉 可领取</span>
          </div>

          <div class="ch-actions">
            <el-button
              v-if="!c.claimed && c.progress >= c.target"
              type="success"
              size="small"
              @click="handleClaim(c)"
            >
              领取奖励
            </el-button>
            <el-tag v-if="c.claimed" type="info" size="small">已领取</el-tag>
            <span v-else class="text-muted" style="font-size:12px">
              {{ c.progress >= c.target ? '未完成' : '进行中…' }}
            </span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.wc-page {
  min-height: 100vh;
  background: linear-gradient(135deg, #f5f7fa 0%, #fff3e0 100%);
}
.wc-container {
  max-width: 640px;
  margin: 0 auto;
  padding: 24px 16px 64px;
}
.hero { text-align: center; padding: 24px 0; }
.hero-icon { font-size: 44px; }
.hero-title {
  font-size: 24px; font-weight: 700; color: #1a1a2e;
  margin: 6px 0 4px;
}
.hero-subtitle { font-size: 14px; color: #6b7280; margin: 0; }
.actions { display: flex; gap: 8px; justify-content: center; margin-bottom: 16px; }
.loading, .empty { text-align: center; color: #9ca3af; padding: 40px; font-size: 14px; }
.error-text { color: #ef4444; font-size: 13px; margin-top: 6px; }
.text-muted { color: #9ca3af; font-size: 12px; }

.card {
  background: #fff;
  border-radius: 12px;
  padding: 20px 24px;
  margin-bottom: 14px;
  box-shadow: 0 1px 6px rgba(0,0,0,0.06);
}
.card-title { font-size: 16px; font-weight: 600; color: #1a1a2e; margin: 0 0 14px; }

/* Create form */
.form-grid {
  display: grid;
  grid-template-columns: 1fr 1fr 1fr;
  gap: 12px;
}
.form-field label {
  display: block;
  font-size: 12px;
  color: #6b7280;
  margin-bottom: 4px;
}
.form-actions { margin-top: 14px; }

/* Challenge card */
.ch-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
}
.ch-icon { font-size: 28px; }
.ch-info { flex: 1; }
.ch-type { font-size: 15px; font-weight: 600; }
.ch-reward { font-size: 15px; font-weight: 700; color: #f59e0b; white-space: nowrap; }
.progress-bar-wrap {
  height: 8px;
  background: #e5e7eb;
  border-radius: 4px;
  overflow: hidden;
  margin-bottom: 6px;
}
.progress-bar-fill {
  height: 100%;
  background: #6366f1;
  border-radius: 4px;
  transition: width 0.4s;
}
.progress-bar-fill--done { background: #22c55e; }
.ch-progress {
  font-size: 13px;
  color: #4b5563;
  margin-bottom: 8px;
  display: flex;
  align-items: center;
  gap: 8px;
}
.completed-tag { font-size: 12px; }
.ch-actions { display: flex; align-items: center; gap: 8px; }

@media (max-width: 600px) {
  .form-grid { grid-template-columns: 1fr; }
}
</style>
