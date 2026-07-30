<template>
  <div class="home-page">
    <AppHeader />

    <!-- Hero Section -->
    <section class="hero">
      <div class="hero__bg-mesh"></div>
      <div class="hero__particles">
        <span v-for="i in 12" :key="i" class="particle" :style="particleStyle(i)">✨</span>
      </div>
      <div class="hero__content">
        <div class="hero__badge">
          <span class="badge-dot"></span>
          <span>AI 驱动的智能越南语学习平台</span>
        </div>
        <h1 class="hero__title">
          <span class="title-line">像聊天一样</span>
          <span class="title-highlight">自然学越南语</span>
        </h1>
        <p class="hero__subtitle">
          🇻🇳 24 小时 AI 导师随时随地陪你练发音、纠语法、沉浸式场景实战
        </p>
        <div class="hero__actions">
          <el-button type="primary" size="large" class="cta-btn" @click="startLearning">
            <span class="cta-icon">🚀</span>
            立即开始免费体验
          </el-button>
          <el-button size="large" class="secondary-btn" @click="$router.push('/scenes')">
            💬 浏览练习场景
          </el-button>
        </div>
        <div class="hero__stats glass-card">
          <div class="stat-item">
            <span class="stat-number">6+</span>
            <span class="stat-label">真实生活场景</span>
          </div>
          <div class="stat-divider"></div>
          <div class="stat-item">
            <span class="stat-number">24/7</span>
            <span class="stat-label">AI 实时陪练</span>
          </div>
          <div class="stat-divider"></div>
          <div class="stat-item">
            <span class="stat-number">Whisper</span>
            <span class="stat-label">高精准发音评分</span>
          </div>
        </div>
      </div>
    </section>

    <!-- Features Section -->
    <section class="features">
      <div class="section-header">
        <span class="section-badge">WHY CHOOSE US</span>
        <h2 class="section-title">
          智能核心功能
        </h2>
        <p class="section-subtitle">专为越南语学习者量身打磨的全套 AI 工具</p>
      </div>
      <div class="features__grid">
        <div
          class="feature-card"
          v-for="(f, idx) in features"
          :key="f.title"
          :style="{ animationDelay: `${idx * 0.1}s` }"
        >
          <div class="feature-card__icon-wrap" :class="`icon-${f.color}`">
            <span class="feature-card__icon">{{ f.icon }}</span>
          </div>
          <h3>{{ f.title }}</h3>
          <p>{{ f.desc }}</p>
        </div>
      </div>
    </section>

    <!-- Scenes Section -->
    <section class="scenes">
      <div class="section-header">
        <span class="section-badge">PRACTICE SCENARIOS</span>
        <h2 class="section-title">
          热门高频场景
        </h2>
        <p class="section-subtitle">选择感兴趣的角色与情境，快速融入真实对话</p>
      </div>
      <div class="scenes__grid">
        <div
          class="scene-card"
          v-for="(s, idx) in scenes"
          :key="s.name"
          :style="{ animationDelay: `${idx * 0.08}s` }"
          @click="goScene(s.key)"
        >
          <div class="scene-card__bg" :style="{ background: `linear-gradient(135deg, ${s.color}, ${s.color}dd)` }"></div>
          <div class="scene-card__content">
            <span class="scene-card__icon">{{ s.icon }}</span>
            <h3>{{ s.name }}</h3>
            <p>{{ s.desc }}</p>
          </div>
        </div>
      </div>
    </section>

    <!-- CTA Section -->
    <section class="cta-section">
      <div class="cta-card glass-card">
        <div class="cta-emoji">🎓</div>
        <h2>准备好开启越南语之旅了吗？</h2>
        <p>新用户注册即享免费体验额度，无门槛与 AI 畅聊</p>
        <el-button type="primary" size="large" class="cta-btn" @click="startLearning">
          🚀 免费开始学习
        </el-button>
      </div>
    </section>

    <footer class="footer">
      <p>🇻🇳 XinChao — 让越南语学习更高效、更有趣</p>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useUserStore } from '@/stores/user'
import AppHeader from '@/components/AppHeader.vue'

const router = useRouter()
const userStore = useUserStore()

const features = [
  { icon: '🤖', title: 'AI 实时陪练', desc: '24小时随时对话练习，流式输出，像真人老师一样应答', color: 'orange' },
  { icon: '📚', title: '知识库增强', desc: '导入专业教材与定制词库，AI 依托知识精准辅导', color: 'amber' },
  { icon: '🎤', title: '发音纠错', desc: 'Whisper 语音识别 + 声调检测，逐字辅导纯正口音', color: 'purple' },
  { icon: '🎓', title: 'AI 课程生成', desc: '根据目标自由生成实用课程，包含丰富例句与语法解析', color: 'coral' },
  { icon: '🏆', title: '每日任务', desc: '轻松打卡赚积分，解锁成就徽章，保持学习动力', color: 'yellow' },
  { icon: '🔊', title: '语音跟读', desc: '清晰示范发音，支持录音对比与实时评测反馈', color: 'pink' },
]

import { scenes as allScenes } from '@/data/scenes'
const scenes = allScenes.slice(0, 8)

function particleStyle(i: number) {
  const left = (i * 8.3) % 100
  const delay = (i * 0.5) % 6
  const duration = 4 + (i % 4)
  const size = 14 + (i % 8) * 2
  return {
    left: `${left}%`,
    animationDelay: `${delay}s`,
    animationDuration: `${duration}s`,
    fontSize: `${size}px`,
  }
}

function startLearning() {
  if (userStore.isLoggedIn()) {
    router.push('/scenes')
  } else {
    router.push('/login')
  }
}

function goScene(_key: string) {
  if (!userStore.isLoggedIn()) {
    router.push('/login')
    return
  }
  router.push('/scenes')
}
</script>

<style scoped>
.home-page {
  min-height: 100vh;
}

/* ── Hero Section ──────────────────────────────────── */
.hero {
  position: relative;
  text-align: center;
  padding: 100px 24px 90px;
  background: radial-gradient(circle at 50% 0%, #FFF2E8 0%, #FAF8F5 70%);
  overflow: hidden;
}
.hero__bg-mesh {
  position: absolute;
  top: -20%;
  left: 50%;
  transform: translateX(-50%);
  width: 1000px;
  height: 600px;
  background: radial-gradient(circle, rgba(255, 107, 0, 0.16) 0%, rgba(245, 158, 11, 0.1) 50%, rgba(255, 255, 255, 0) 70%);
  filter: blur(60px);
  pointer-events: none;
}
.hero__particles {
  position: absolute;
  inset: 0;
  pointer-events: none;
}
.particle {
  position: absolute;
  top: -20px;
  animation: floatDown linear infinite;
  opacity: 0.5;
}
@keyframes floatDown {
  0% { transform: translateY(-20px) rotate(0deg); opacity: 0; }
  15% { opacity: 0.6; }
  85% { opacity: 0.6; }
  100% { transform: translateY(100vh) rotate(360deg); opacity: 0; }
}
.hero__content {
  position: relative;
  z-index: 1;
  max-width: 860px;
  margin: 0 auto;
}
.hero__badge {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  background: rgba(255, 255, 255, 0.9);
  backdrop-filter: blur(12px);
  padding: 8px 20px;
  border-radius: 9999px;
  font-size: 13px;
  font-weight: 600;
  color: #E65B00;
  margin-bottom: 28px;
  border: 1px solid rgba(255, 107, 0, 0.25);
  box-shadow: 0 4px 12px rgba(255, 107, 0, 0.1);
  animation: fadeInDown 0.6s ease;
}
.badge-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #FF6B00;
  box-shadow: 0 0 8px #FF6B00;
  animation: pulse 2s infinite;
}
@keyframes pulse {
  0%, 100% { opacity: 1; transform: scale(1); }
  50% { opacity: 0.4; transform: scale(1.4); }
}
.hero__title {
  font-size: 56px;
  font-weight: 900;
  line-height: 1.15;
  margin-bottom: 24px;
  letter-spacing: -1.2px;
  animation: fadeInUp 0.8s ease;
}
.title-line {
  display: block;
  color: #1E1915;
}
.title-highlight {
  display: block;
  background: linear-gradient(135deg, #FF6B00 0%, #FF3D00 50%, #F59E0B 100%);
  background-size: 200% 200%;
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
  animation: gradientShift 5s ease infinite;
}
@keyframes gradientShift {
  0%, 100% { background-position: 0% 50%; }
  50% { background-position: 100% 50%; }
}
.hero__subtitle {
  font-size: 19px;
  color: #574F4A;
  margin-bottom: 40px;
  font-weight: 400;
  line-height: 1.6;
  animation: fadeInUp 0.8s ease 0.15s both;
}
.hero__actions {
  display: flex;
  gap: 16px;
  justify-content: center;
  margin-bottom: 56px;
  animation: fadeInUp 0.8s ease 0.3s both;
}
.cta-btn {
  border-radius: 9999px !important;
  padding: 16px 36px !important;
  font-size: 16px !important;
  font-weight: 700 !important;
  background: linear-gradient(135deg, #FF6B00, #FF3D00) !important;
  box-shadow: 0 4px 16px rgba(255, 107, 0, 0.35) !important;
}
.secondary-btn {
  border-radius: 9999px !important;
  padding: 16px 32px !important;
  font-size: 16px !important;
  font-weight: 600 !important;
  border: 1px solid #EFE7E1 !important;
  background: white !important;
  color: #574F4A !important;
}
.secondary-btn:hover {
  border-color: #FF6B00 !important;
  color: #FF6B00 !important;
}
.hero__stats {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 40px;
  padding: 20px 40px;
  border-radius: 20px;
  animation: fadeInUp 0.8s ease 0.45s both;
}
.stat-item {
  text-align: center;
}
.stat-number {
  display: block;
  font-size: 28px;
  font-weight: 800;
  color: #FF6B00;
  letter-spacing: -0.5px;
}
.stat-label {
  font-size: 13px;
  color: #9E948D;
  font-weight: 500;
}
.stat-divider {
  width: 1px;
  height: 36px;
  background: #EFE7E1;
}

/* ── Section Common Header ─────────────────────────── */
.section-header {
  text-align: center;
  margin-bottom: 52px;
}
.section-badge {
  display: inline-block;
  font-size: 12px;
  font-weight: 800;
  letter-spacing: 1.5px;
  color: #FF6B00;
  margin-bottom: 8px;
  text-transform: uppercase;
}
.section-title {
  font-size: 36px;
  font-weight: 800;
  color: #1E1915;
  margin-bottom: 12px;
  letter-spacing: -0.5px;
}
.section-subtitle {
  font-size: 16px;
  color: #574F4A;
}

/* ── Features ──────────────────────────────────────── */
.features {
  max-width: 1200px;
  margin: 0 auto;
  padding: 90px 24px;
}
.features__grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
  gap: 28px;
}
.feature-card {
  text-align: left;
  padding: 36px 30px;
  border-radius: 20px;
  background: white;
  box-shadow: 0 4px 20px -2px rgba(0, 0, 0, 0.04);
  border: 1px solid #EFE7E1;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  animation: fadeInUp 0.6s ease both;
}
.feature-card:hover {
  transform: translateY(-8px);
  box-shadow: 0 16px 36px -4px rgba(255, 107, 0, 0.18);
  border-color: rgba(255, 107, 0, 0.4);
}
.feature-card__icon-wrap {
  width: 60px;
  height: 60px;
  border-radius: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 20px;
  transition: transform 0.3s ease;
}
.feature-card:hover .feature-card__icon-wrap {
  transform: scale(1.1) rotate(6deg);
}
.icon-orange { background: #FFF2E8; color: #FF6B00; }
.icon-amber { background: #FEF3C7; color: #D97706; }
.icon-purple { background: #F5F3FF; color: #8B5CF6; }
.icon-coral { background: #FFE4E6; color: #E11D48; }
.icon-yellow { background: #FEFCE8; color: #CA8A04; }
.icon-pink { background: #FDF2F8; color: #DB2777; }
.feature-card__icon {
  font-size: 30px;
}
.feature-card h3 {
  font-size: 20px;
  font-weight: 700;
  margin-bottom: 10px;
  color: #1E1915;
}
.feature-card p {
  color: #574F4A;
  font-size: 15px;
  line-height: 1.6;
}

/* ── Scenes ────────────────────────────────────────── */
.scenes {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px 24px 90px;
}
.scenes__grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: 24px;
}
.scene-card {
  position: relative;
  border-radius: 20px;
  overflow: hidden;
  cursor: pointer;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  animation: fadeInUp 0.6s ease both;
  min-height: 180px;
  box-shadow: 0 4px 14px rgba(0, 0, 0, 0.08);
}
.scene-card:hover {
  transform: translateY(-8px) scale(1.03);
  box-shadow: 0 16px 36px rgba(0,0,0,0.18);
}
.scene-card__bg {
  position: absolute;
  inset: 0;
  opacity: 0.95;
  transition: opacity 0.3s ease;
}
.scene-card:hover .scene-card__bg {
  opacity: 1;
}
.scene-card__content {
  position: relative;
  z-index: 1;
  padding: 32px 24px;
  text-align: center;
  color: white;
}
.scene-card__icon {
  font-size: 44px;
  display: block;
  margin-bottom: 12px;
  transition: transform 0.3s ease;
}
.scene-card:hover .scene-card__icon {
  transform: scale(1.2) translateY(-2px);
}
.scene-card__content h3 {
  font-size: 19px;
  font-weight: 800;
  margin-bottom: 6px;
  letter-spacing: -0.3px;
}
.scene-card__content p {
  font-size: 13px;
  opacity: 0.9;
  line-height: 1.4;
}

/* ── CTA Section ───────────────────────────────────── */
.cta-section {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 24px 100px;
}
.cta-card {
  max-width: 720px;
  margin: 0 auto;
  text-align: center;
  padding: 56px 40px;
  background: linear-gradient(135deg, rgba(255, 242, 232, 0.95), rgba(254, 243, 199, 0.9));
  border: 1px solid rgba(255, 107, 0, 0.3);
}
.cta-emoji {
  font-size: 52px;
  margin-bottom: 20px;
  animation: floatSlow 3s ease-in-out infinite;
}
.cta-card h2 {
  font-size: 30px;
  font-weight: 800;
  margin-bottom: 12px;
  color: #1E1915;
  letter-spacing: -0.5px;
}
.cta-card p {
  color: #574F4A;
  font-size: 16px;
  margin-bottom: 32px;
}

/* ── Footer ────────────────────────────────────────── */
.footer {
  text-align: center;
  padding: 40px 24px;
  border-top: 1px solid #EFE7E1;
  background: white;
  color: #9E948D;
  font-size: 14px;
  font-weight: 500;
}

@media (max-width: 768px) {
  .hero {
    padding: 60px 20px 50px;
  }
  .hero__title {
    font-size: 36px;
  }
  .hero__subtitle {
    font-size: 16px;
  }
  .hero__actions {
    flex-direction: column;
    align-items: center;
  }
  .hero__stats {
    flex-direction: column;
    gap: 16px;
    padding: 20px;
  }
  .stat-divider {
    width: 60px;
    height: 1px;
  }
  .section-title {
    font-size: 26px;
  }
  .features__grid {
    grid-template-columns: 1fr;
  }
  .scenes__grid {
    grid-template-columns: repeat(2, 1fr);
    gap: 14px;
  }
}
</style>
