<script setup lang="ts">
import { ref, onMounted } from 'vue'
import AppHeader from '@/components/AppHeader.vue'
import { getStatsSummary } from '@/api/stats'
import { getUserPoints } from '@/api/gamification'
import { ElMessage } from 'element-plus'

interface Summary {
  total_messages: number
  total_conversations: number
  total_vocabulary: number
  streak_days: number
  level: number
  points: number
}

const summary = ref<Summary>({
  total_messages: 0,
  total_conversations: 0,
  total_vocabulary: 0,
  streak_days: 0,
  level: 1,
  points: 0,
})
const loading = ref(true)
const generating = ref(false)

onMounted(async () => {
  try {
    const [statsRes, pointsRes] = await Promise.all([
      getStatsSummary().catch(() => null),
      getUserPoints().catch(() => null),
    ])
    if (statsRes) {
      summary.value.total_messages = statsRes.data.total.messages
      summary.value.total_conversations = statsRes.data.total.conversations
      summary.value.total_vocabulary = statsRes.data.total.vocabulary
      summary.value.streak_days = statsRes.data.total.streak
    }
    if (pointsRes) {
      summary.value.points = pointsRes.data.total_points
      summary.value.level = pointsRes.data.level
    }
  } catch {
    // empty
  } finally {
    loading.value = false
  }
})

function formatDate() {
  const d = new Date()
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

// ── Canvas PNG export ────────────────────────────────────────────────────────

const CARD_W = 840   // canvas width  (2× visual for Retina)
const CARD_H = 1080  // canvas height

function solidText(ctx: CanvasRenderingContext2D, text: string, x: number, y: number, size: number, color: string, weight = '400') {
  ctx.font = `${weight} ${size}px "PingFang SC", "Microsoft YaHei", system-ui, sans-serif`
  ctx.textAlign = 'center'
  ctx.textBaseline = 'middle'
  ctx.fillStyle = color
  ctx.fillText(text, x, y)
}

function drawRoundRect(ctx: CanvasRenderingContext2D, x: number, y: number, w: number, h: number, r: number) {
  ctx.beginPath()
  ctx.moveTo(x + r, y)
  ctx.lineTo(x + w - r, y)
  ctx.quadraticCurveTo(x + w, y, x + w, y + r)
  ctx.lineTo(x + w, y + h - r)
  ctx.quadraticCurveTo(x + w, y + h, x + w - r, y + h)
  ctx.lineTo(x + r, y + h)
  ctx.quadraticCurveTo(x, y + h, x, y + h - r)
  ctx.lineTo(x, y + r)
  ctx.quadraticCurveTo(x, y, x + r, y)
  ctx.closePath()
}

function generatePNG() {
  generating.value = true
  try {
    const canvas = document.createElement('canvas')
    canvas.width = CARD_W
    canvas.height = CARD_H
    const ctx = canvas.getContext('2d')!
    const s = summary.value

    // Background gradient (indigo → purple → pink)
    const bg = ctx.createLinearGradient(0, 0, CARD_W, CARD_H)
    bg.addColorStop(0, '#6366f1')
    bg.addColorStop(0.5, '#8b5cf6')
    bg.addColorStop(1, '#ec4899')
    ctx.fillStyle = bg
    drawRoundRect(ctx, 0, 0, CARD_W, CARD_H, 40)
    ctx.fill()

    // Decorative circle
    ctx.fillStyle = 'rgba(255,255,255,0.06)'
    ctx.beginPath()
    ctx.arc(CARD_W - 120, 160, 180, 0, Math.PI * 2)
    ctx.fill()

    const cx = CARD_W / 2
    let cy = 100

    // Brand
    solidText(ctx, '🌏  XinChao', cx, cy, 36, '#ffffff', '700')
    cy += 50
    solidText(ctx, formatDate(), cx, cy, 24, 'rgba(255,255,255,0.7)')
    cy += 80

    // Divider
    ctx.strokeStyle = 'rgba(255,255,255,0.2)'
    ctx.lineWidth = 2
    ctx.beginPath()
    ctx.moveTo(80, cy)
    ctx.lineTo(CARD_W - 80, cy)
    ctx.stroke()
    cy += 60

    // Hero stats (3 columns)
    const colW = (CARD_W - 160) / 3
    const heroVals = [
      { num: s.total_messages.toLocaleString(), label: '条消息' },
      { num: s.total_conversations.toLocaleString(), label: '场对话' },
      { num: s.total_vocabulary.toLocaleString(), label: '个生词' },
    ]
    heroVals.forEach((h, i) => {
      const bx = 80 + i * (colW + 40)
      drawRoundRect(ctx, bx, cy, colW, 180, 24)
      ctx.fillStyle = 'rgba(255,255,255,0.12)'
      ctx.fill()
      solidText(ctx, h.num, bx + colW / 2, cy + 65, 52, '#ffffff', '800')
      solidText(ctx, h.label, bx + colW / 2, cy + 125, 28, 'rgba(255,255,255,0.8)')
    })
    cy += 230

    // Badges (3 columns)
    const badges = [
      { icon: '🔥', val: `${s.streak_days} 天`, label: '连续学习' },
      { icon: '⚡', val: `Lv.${s.level}`, label: '等级' },
      { icon: '🪙', val: s.points.toLocaleString(), label: '积分' },
    ]
    badges.forEach((b, i) => {
      const bx = 80 + i * (colW + 40)
      drawRoundRect(ctx, bx, cy, colW, 130, 20)
      ctx.fillStyle = 'rgba(255,255,255,0.15)'
      ctx.fill()
      solidText(ctx, b.icon, bx + colW / 2 - 30, cy + 50, 40, '#ffffff')
      solidText(ctx, b.val, bx + colW / 2 + 25, cy + 45, 32, '#ffffff', '700')
      solidText(ctx, b.label, bx + colW / 2, cy + 95, 24, 'rgba(255,255,255,0.7)')
    })
    cy += 190

    // Bottom divider
    ctx.strokeStyle = 'rgba(255,255,255,0.2)'
    ctx.lineWidth = 2
    ctx.beginPath()
    ctx.moveTo(80, cy)
    ctx.lineTo(CARD_W - 80, cy)
    ctx.stroke()
    cy += 60

    solidText(ctx, '我在 XinChao 学习语言，一起来吧！', cx, cy, 30, 'rgba(255,255,255,0.85)')

    // Export
    canvas.toBlob((blob) => {
      if (!blob) {
        ElMessage.error('生成图片失败')
        generating.value = false
        return
      }
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `xinchao-${formatDate().replace(/-/g, '')}.png`
      document.body.appendChild(a)
      a.click()
      document.body.removeChild(a)
      URL.revokeObjectURL(url)
      ElMessage.success('卡片已生成并下载 🎴')
      generating.value = false
    }, 'image/png')
  } catch {
    ElMessage.error('生成图片失败')
    generating.value = false
  }
}
</script>

<template>
  <div class="share-page">
    <AppHeader />

    <div class="share-container">
      <div class="hero">
        <div class="hero-icon">🎴</div>
        <h1 class="hero-title">学习成就卡</h1>
        <p class="hero-subtitle">生成你的专属学习统计卡片，一键下载分享</p>
      </div>

      <div v-if="loading" class="loading">加载中…</div>

      <div v-else class="card-wrapper">
        <!-- Preview card -->
        <div class="share-card">
          <div class="card-top">
            <div class="card-brand">🌏 XinChao</div>
            <div class="card-date">{{ formatDate() }}</div>
          </div>

          <div class="card-hero">
            <div class="card-hero-stat">
              <span class="hero-num">{{ summary.total_messages.toLocaleString() }}</span>
              <span class="hero-label">条消息</span>
            </div>
            <div class="card-hero-stat">
              <span class="hero-num">{{ summary.total_conversations }}</span>
              <span class="hero-label">场对话</span>
            </div>
            <div class="card-hero-stat">
              <span class="hero-num">{{ summary.total_vocabulary }}</span>
              <span class="hero-label">个生词</span>
            </div>
          </div>

          <div class="card-badges">
            <div class="badge">
              <span class="badge-icon">🔥</span>
              <div>
                <div class="badge-val">{{ summary.streak_days }} 天</div>
                <div class="badge-label">连续学习</div>
              </div>
            </div>
            <div class="badge">
              <span class="badge-icon">⚡</span>
              <div>
                <div class="badge-val">Lv.{{ summary.level }}</div>
                <div class="badge-label">等级</div>
              </div>
            </div>
            <div class="badge">
              <span class="badge-icon">🪙</span>
              <div>
                <div class="badge-val">{{ summary.points.toLocaleString() }}</div>
                <div class="badge-label">积分</div>
              </div>
            </div>
          </div>

          <div class="card-footer">
            <span>我在 XinChao 学习语言，一起来吧！</span>
          </div>
        </div>

        <div class="card-actions">
          <div style="display:flex;gap:8px;justify-content:center">
            <el-button type="primary" size="large" :loading="generating" @click="generatePNG">
              📥 生成并下载 PNG
            </el-button>
            <el-button size="large" @click="$router.push('/social')">去社交</el-button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.share-page {
  min-height: 100vh;
  background: linear-gradient(135deg, #f0f4ff 0%, #fce4ec 100%);
}
.share-container {
  max-width: 520px;
  margin: 0 auto;
  padding: 24px 16px 64px;
}
.hero { text-align: center; padding: 24px 0 16px; }
.hero-icon { font-size: 44px; }
.hero-title {
  font-size: 24px; font-weight: 700; color: #1a1a2e;
  margin: 6px 0 4px;
}
.hero-subtitle { font-size: 14px; color: #6b7280; margin: 0; }
.loading { text-align: center; color: #9ca3af; padding: 40px; }

.card-wrapper { display: flex; flex-direction: column; align-items: center; gap: 20px; }

.share-card {
  width: 100%;
  max-width: 420px;
  background: linear-gradient(145deg, #6366f1 0%, #8b5cf6 50%, #ec4899 100%);
  border-radius: 20px;
  padding: 28px 24px 20px;
  color: #fff;
  box-shadow: 0 12px 40px rgba(99, 102, 241, 0.35);
  position: relative;
  overflow: hidden;
}
.share-card::before {
  content: '';
  position: absolute;
  top: -50%;
  right: -20%;
  width: 200px;
  height: 200px;
  background: rgba(255,255,255,0.08);
  border-radius: 50%;
}
.card-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  font-size: 12px;
  opacity: 0.85;
}
.card-brand { font-weight: 700; font-size: 14px; }
.card-hero {
  display: grid;
  grid-template-columns: 1fr 1fr 1fr;
  gap: 8px;
  margin-bottom: 22px;
}
.card-hero-stat {
  text-align: center;
  background: rgba(255,255,255,0.12);
  border-radius: 12px;
  padding: 14px 6px 10px;
}
.hero-num { display: block; font-size: 22px; font-weight: 800; margin-bottom: 2px; }
.hero-label { font-size: 11px; opacity: 0.85; }
.card-badges {
  display: grid;
  grid-template-columns: 1fr 1fr 1fr;
  gap: 10px;
  margin-bottom: 18px;
}
.badge {
  display: flex;
  align-items: center;
  gap: 8px;
  background: rgba(255,255,255,0.15);
  border-radius: 10px;
  padding: 10px;
}
.badge-icon { font-size: 22px; }
.badge-val { font-size: 14px; font-weight: 700; }
.badge-label { font-size: 11px; opacity: 0.8; }
.card-footer {
  text-align: center;
  font-size: 13px;
  opacity: 0.9;
  padding-top: 12px;
  border-top: 1px solid rgba(255,255,255,0.2);
}
.card-actions { text-align: center; }
</style>
