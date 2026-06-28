<template>
  <div class="home-page">
    <AppHeader />

    <!-- Hero Section -->
    <section class="hero">
      <div class="hero__particles">
        <span v-for="i in 12" :key="i" class="particle" :style="particleStyle(i)">✨</span>
      </div>
      <div class="hero__content">
        <div class="hero__badge">
          <span class="badge-dot"></span>
          AI 驱动的越南语学习
        </div>
        <h1 class="hero__title">
          <span class="title-line">像聊天一样</span>
          <span class="title-highlight">学越南语</span>
        </h1>
        <p class="hero__subtitle">
          🇻🇳 AI 老师 24 小时陪你练发音、纠语法、学场景对话
        </p>
        <div class="hero__actions">
          <el-button type="primary" size="large" class="cta-btn" @click="startLearning">
            <span class="cta-icon">🚀</span>
            立即开始学习
          </el-button>
          <el-button size="large" class="secondary-btn" @click="$router.push('/scenes')">
            浏览学习场景
          </el-button>
        </div>
        <div class="hero__stats">
          <div class="stat-item">
            <span class="stat-number">6</span>
            <span class="stat-label">学习场景</span>
          </div>
          <div class="stat-divider"></div>
          <div class="stat-item">
            <span class="stat-number">24/7</span>
            <span class="stat-label">AI 陪练</span>
          </div>
          <div class="stat-divider"></div>
          <div class="stat-item">
            <span class="stat-number">∞</span>
            <span class="stat-label">对话练习</span>
          </div>
        </div>
      </div>
    </section>

    <!-- Features Section -->
    <section class="features">
      <h2 class="section-title">
        <span class="title-emoji">✨</span>
        为什么选择我们
      </h2>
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
      <h2 class="section-title">
        <span class="title-emoji">🎯</span>
        选择学习场景
      </h2>
      <div class="scenes__grid">
        <div
          class="scene-card"
          v-for="(s, idx) in scenes"
          :key="s.name"
          :style="{ animationDelay: `${idx * 0.08}s` }"
          @click="goScene(s.key)"
        >
          <div class="scene-card__bg" :class="`bg-${s.color}`"></div>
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
      <div class="cta-card">
        <div class="cta-emoji">🎓</div>
        <h2>准备好开始学习了吗？</h2>
        <p>注册即可免费体验，每天 20 条 AI 对话</p>
        <el-button type="primary" size="large" class="cta-btn" @click="startLearning">
          免费开始
        </el-button>
      </div>
    </section>

    <footer class="footer">
      <p>🇻🇳 XinChao — AI 让越南语学习更简单</p>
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
  { icon: '🤖', title: 'AI 实时陪练', desc: '24小时随时对话练习，流式输出，像真人聊天', color: 'green' },
  { icon: '📚', title: '知识库增强', desc: '导入教材和词库，AI 基于你的资料精准回答', color: 'blue' },
  { icon: '🎤', title: '发音评分', desc: 'Whisper 转录 + 声调检测，逐字纠正发音', color: 'purple' },
  { icon: '🎓', title: 'AI 课程生成', desc: '输入主题自动创建课程，含语法例句练习', color: 'orange' },
  { icon: '🏆', title: '每日任务', desc: '完成任务得积分，解锁成就徽章，坚持学习', color: 'yellow' },
  { icon: '🔊', title: '语音跟读', desc: '听 AI 示范，录音对比，实时评分反馈', color: 'pink' },
]

const scenes = [
  { key: 'travel', icon: '✈️', name: '旅游', desc: '机场酒店问路', color: 'blue' },
  { key: 'dining', icon: '🍜', name: '点餐', desc: '菜单点单买单', color: 'orange' },
  { key: 'business', icon: '💼', name: '商务', desc: '会议谈判邮件', color: 'gray' },
  { key: 'daily', icon: '🏠', name: '日常', desc: '问候购物天气', color: 'green' },
  { key: 'dating', icon: '❤️', name: '恋爱聊天', desc: '交友约会情感', color: 'pink' },
  { key: 'study', icon: '📖', name: '留学', desc: '课堂论文校园', color: 'purple' },
]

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
/* ── Hero ──────────────────────────────────────────── */
.hero {
  position: relative;
  text-align: center;
  padding: 100px 24px 80px;
  background: linear-gradient(135deg, #ECFDF5 0%, #D1FAE5 30%, #F0F9FF 70%, #F9FAFB 100%);
  overflow: hidden;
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
  opacity: 0.6;
}
@keyframes floatDown {
  0% { transform: translateY(-20px) rotate(0deg); opacity: 0; }
  10% { opacity: 0.6; }
  90% { opacity: 0.6; }
  100% { transform: translateY(100vh) rotate(360deg); opacity: 0; }
}
.hero__content {
  position: relative;
  z-index: 1;
}
.hero__badge {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  background: rgba(255,255,255,0.8);
  backdrop-filter: blur(8px);
  padding: 8px 20px;
  border-radius: 9999px;
  font-size: 13px;
  font-weight: 500;
  color: #059669;
  margin-bottom: 24px;
  border: 1px solid rgba(16,185,129,0.2);
  animation: fadeInDown 0.6s ease;
}
.badge-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #10B981;
  animation: pulse 2s infinite;
}
@keyframes pulse {
  0%, 100% { opacity: 1; transform: scale(1); }
  50% { opacity: 0.5; transform: scale(1.5); }
}
.hero__title {
  font-size: 52px;
  font-weight: 800;
  line-height: 1.2;
  margin-bottom: 20px;
  animation: fadeInUp 0.8s ease;
}
.title-line {
  display: block;
  color: #1F2937;
}
.title-highlight {
  display: block;
  background: linear-gradient(135deg, #10B981, #3B82F6, #8B5CF6);
  background-size: 200% 200%;
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
  animation: gradientShift 4s ease infinite;
}
@keyframes gradientShift {
  0%, 100% { background-position: 0% 50%; }
  50% { background-position: 100% 50%; }
}
.hero__subtitle {
  font-size: 18px;
  color: #6B7280;
  margin-bottom: 36px;
  animation: fadeInUp 0.8s ease 0.2s both;
}
.hero__actions {
  display: flex;
  gap: 16px;
  justify-content: center;
  margin-bottom: 48px;
  animation: fadeInUp 0.8s ease 0.4s both;
}
.cta-btn {
  border-radius: 9999px !important;
  padding: 14px 32px !important;
  font-size: 16px !important;
  font-weight: 600 !important;
  background: linear-gradient(135deg, #10B981, #059669) !important;
  border: none !important;
  box-shadow: 0 4px 14px rgba(16,185,129,0.4) !important;
  transition: all 0.3s !important;
}
.cta-btn:hover {
  transform: translateY(-2px) !important;
  box-shadow: 0 6px 20px rgba(16,185,129,0.5) !important;
}
.cta-icon {
  margin-right: 6px;
}
.secondary-btn {
  border-radius: 9999px !important;
  padding: 14px 32px !important;
  font-size: 16px !important;
}
.hero__stats {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 32px;
  animation: fadeInUp 0.8s ease 0.6s both;
}
.stat-item {
  text-align: center;
}
.stat-number {
  display: block;
  font-size: 28px;
  font-weight: 800;
  color: #10B981;
}
.stat-label {
  font-size: 13px;
  color: #9CA3AF;
}
.stat-divider {
  width: 1px;
  height: 40px;
  background: #E5E7EB;
}

/* ── Features ──────────────────────────────────────── */
.features {
  max-width: 1200px;
  margin: 0 auto;
  padding: 80px 24px;
}
.section-title {
  text-align: center;
  font-size: 32px;
  font-weight: 700;
  margin-bottom: 48px;
  color: #1F2937;
}
.title-emoji {
  margin-right: 8px;
}
.features__grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(260px, 1fr));
  gap: 24px;
}
.feature-card {
  text-align: center;
  padding: 36px 24px;
  border-radius: 20px;
  background: white;
  box-shadow: 0 1px 3px rgba(0,0,0,0.06);
  border: 1px solid #F3F4F6;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  animation: fadeInUp 0.6s ease both;
}
.feature-card:hover {
  transform: translateY(-8px);
  box-shadow: 0 12px 40px rgba(0,0,0,0.1);
  border-color: transparent;
}
.feature-card__icon-wrap {
  width: 64px;
  height: 64px;
  border-radius: 20px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0 auto 16px;
  transition: transform 0.3s;
}
.feature-card:hover .feature-card__icon-wrap {
  transform: scale(1.1) rotate(5deg);
}
.icon-green { background: #ECFDF5; }
.icon-blue { background: #EFF6FF; }
.icon-purple { background: #F5F3FF; }
.icon-orange { background: #FFF7ED; }
.icon-yellow { background: #FEFCE8; }
.icon-pink { background: #FDF2F8; }
.feature-card__icon {
  font-size: 32px;
}
.feature-card h3 {
  font-size: 18px;
  font-weight: 600;
  margin-bottom: 8px;
  color: #1F2937;
}
.feature-card p {
  color: #6B7280;
  font-size: 14px;
  line-height: 1.6;
}

/* ── Scenes ────────────────────────────────────────── */
.scenes {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 24px 80px;
}
.scenes__grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 20px;
}
.scene-card {
  position: relative;
  border-radius: 20px;
  overflow: hidden;
  cursor: pointer;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  animation: fadeInUp 0.6s ease both;
  min-height: 160px;
}
.scene-card:hover {
  transform: translateY(-6px) scale(1.02);
  box-shadow: 0 12px 40px rgba(0,0,0,0.15);
}
.scene-card__bg {
  position: absolute;
  inset: 0;
  opacity: 0.9;
}
.bg-blue { background: linear-gradient(135deg, #3B82F6, #1D4ED8); }
.bg-orange { background: linear-gradient(135deg, #F97316, #EA580C); }
.bg-gray { background: linear-gradient(135deg, #6B7280, #374151); }
.bg-green { background: linear-gradient(135deg, #10B981, #059669); }
.bg-pink { background: linear-gradient(135deg, #EC4899, #DB2777); }
.bg-purple { background: linear-gradient(135deg, #8B5CF6, #7C3AED); }
.scene-card__content {
  position: relative;
  z-index: 1;
  padding: 28px 20px;
  text-align: center;
  color: white;
}
.scene-card__icon {
  font-size: 40px;
  display: block;
  margin-bottom: 12px;
  transition: transform 0.3s;
}
.scene-card:hover .scene-card__icon {
  transform: scale(1.2);
}
.scene-card__content h3 {
  font-size: 18px;
  font-weight: 700;
  margin-bottom: 4px;
}
.scene-card__content p {
  font-size: 12px;
  opacity: 0.85;
}

/* ── CTA Section ───────────────────────────────────── */
.cta-section {
  padding: 0 24px 80px;
}
.cta-card {
  max-width: 600px;
  margin: 0 auto;
  text-align: center;
  background: linear-gradient(135deg, #ECFDF5, #F0F9FF);
  border-radius: 24px;
  padding: 48px 32px;
  border: 1px solid #D1FAE5;
}
.cta-emoji {
  font-size: 48px;
  margin-bottom: 16px;
  animation: bounce 2s infinite;
}
@keyframes bounce {
  0%, 100% { transform: translateY(0); }
  50% { transform: translateY(-10px); }
}
.cta-card h2 {
  font-size: 24px;
  font-weight: 700;
  margin-bottom: 8px;
  color: #1F2937;
}
.cta-card p {
  color: #6B7280;
  margin-bottom: 24px;
}

/* ── Footer ────────────────────────────────────────── */
.footer {
  text-align: center;
  padding: 32px;
  border-top: 1px solid #F3F4F6;
  color: #9CA3AF;
  font-size: 14px;
}

/* ── Animations ────────────────────────────────────── */
@keyframes fadeInUp {
  from { opacity: 0; transform: translateY(24px); }
  to { opacity: 1; transform: translateY(0); }
}
@keyframes fadeInDown {
  from { opacity: 0; transform: translateY(-16px); }
  to { opacity: 1; transform: translateY(0); }
}

/* ── Mobile ────────────────────────────────────────── */
@media (max-width: 768px) {
  .hero {
    padding: 60px 20px 40px;
  }
  .hero__title {
    font-size: 32px;
  }
  .hero__subtitle {
    font-size: 15px;
  }
  .hero__actions {
    flex-direction: column;
    align-items: center;
  }
  .hero__stats {
    gap: 20px;
  }
  .stat-number {
    font-size: 22px;
  }
  .section-title {
    font-size: 24px;
  }
  .features {
    padding: 40px 20px;
  }
  .features__grid {
    grid-template-columns: 1fr;
  }
  .scenes {
    padding: 0 20px 40px;
  }
  .scenes__grid {
    grid-template-columns: repeat(2, 1fr);
    gap: 12px;
  }
  .scene-card {
    min-height: 130px;
  }
  .scene-card__content {
    padding: 20px 12px;
  }
  .scene-card__icon {
    font-size: 32px;
  }
  .cta-card {
    padding: 32px 20px;
  }
}
</style>
