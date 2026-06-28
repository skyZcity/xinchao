<template>
  <div class="home-page">
    <AppHeader />
    <section class="hero">
      <div class="hero__content">
        <h1 class="hero__title">AI 越南语陪练</h1>
        <p class="hero__subtitle">像聊天一样学习越南语</p>
        <el-button type="primary" size="large" @click="startLearning">
          立即开始学习
        </el-button>
      </div>
    </section>

    <section class="features">
      <h2 class="section-title">为什么选择我们</h2>
      <div class="features__grid">
        <div class="feature-card" v-for="f in features" :key="f.title">
          <div class="feature-card__icon">{{ f.icon }}</div>
          <h3>{{ f.title }}</h3>
          <p>{{ f.desc }}</p>
        </div>
      </div>
    </section>

    <section class="scenes">
      <h2 class="section-title">学习场景</h2>
      <div class="scenes__grid">
        <div class="scene-card" v-for="s in scenes" :key="s.name" @click="goScene(s.key)">
          <div class="scene-card__icon">{{ s.icon }}</div>
          <h3>{{ s.name }}</h3>
        </div>
      </div>
    </section>

    <footer class="footer">
      <p>&copy; 2026 越南语陪练 — AI 让语言学习更简单</p>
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
  { icon: '🤖', title: 'AI 实时陪练', desc: '24小时随时对话练习，流式输出' },
  { icon: '📖', title: '知识库增强', desc: '导入教材，AI 基于知识库回答' },
  { icon: '🎤', title: '发音评分', desc: 'Whisper 转录 + 智能发音评分' },
  { icon: '🎓', title: 'AI 课程生成', desc: '输入主题，自动生成学习课程' },
  { icon: '🎯', title: '每日任务', desc: '每日任务、成就徽章、积分等级' },
  { icon: '🔊', title: '语音跟读', desc: '听示范、录音对比、实时评分' },
]

const scenes = [
  { key: 'travel', icon: '✈️', name: '旅游' },
  { key: 'dining', icon: '🍜', name: '点餐' },
  { key: 'business', icon: '💼', name: '商务' },
  { key: 'daily', icon: '🏠', name: '日常' },
  { key: 'dating', icon: '❤️', name: '恋爱聊天' },
  { key: 'study', icon: '🎓', name: '留学' },
]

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
.hero {
  text-align: center;
  padding: 120px 24px 80px;
  background: linear-gradient(135deg, #D1FAE5 0%, #F9FAFB 100%);
}
.hero__title {
  font-size: 48px;
  font-weight: 700;
  color: var(--color-text);
  margin-bottom: 16px;
}
.hero__subtitle {
  font-size: 20px;
  color: var(--color-text-secondary);
  margin-bottom: 40px;
}
.section-title {
  text-align: center;
  font-size: 28px;
  font-weight: 600;
  margin-bottom: 48px;
}
.features {
  max-width: 1200px;
  margin: 0 auto;
  padding: 80px 24px;
}
.features__grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
  gap: 32px;
}
.feature-card {
  text-align: center;
  padding: 32px 24px;
  border-radius: 16px;
  background: white;
  box-shadow: 0 1px 3px rgba(0,0,0,0.08);
}
.feature-card__icon { font-size: 40px; margin-bottom: 16px; }
.feature-card h3 { margin-bottom: 8px; }
.feature-card p { color: var(--color-text-secondary); font-size: 14px; }

.scenes {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 24px 80px;
}
.scenes__grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(160px, 1fr));
  gap: 24px;
}
.scene-card {
  text-align: center;
  padding: 32px 16px;
  border-radius: 16px;
  background: white;
  box-shadow: 0 1px 3px rgba(0,0,0,0.08);
  cursor: pointer;
  transition: transform 0.2s, box-shadow 0.2s;
}
.scene-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 4px 12px rgba(0,0,0,0.12);
}
.scene-card__icon { font-size: 36px; margin-bottom: 12px; }

.footer {
  text-align: center;
  padding: 32px;
  border-top: 1px solid var(--color-border);
  color: var(--color-text-secondary);
  font-size: 14px;
}

@media (max-width: 768px) {
  .hero {
    padding: 60px 20px 40px;
  }
  .hero__title {
    font-size: 28px;
  }
  .hero__subtitle {
    font-size: 16px;
    margin-bottom: 24px;
  }
  .section-title {
    font-size: 22px;
    margin-bottom: 32px;
  }
  .features {
    padding: 40px 20px;
  }
  .features__grid {
    grid-template-columns: 1fr;
    gap: 16px;
  }
  .feature-card {
    padding: 20px 16px;
  }
  .scenes {
    padding: 0 20px 40px;
  }
  .scenes__grid {
    grid-template-columns: repeat(2, 1fr);
    gap: 12px;
  }
  .scene-card {
    padding: 20px 12px;
  }
  .scene-card__icon {
    font-size: 28px;
  }
}
</style>