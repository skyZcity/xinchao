<template>
  <div class="scenes-page">
    <AppHeader />
    <div class="scenes-content">
      <div class="scenes-header">
        <h1>你想学习什么场景？</h1>
        <p>选择一个场景，AI 老师会扮演对应角色陪你练习</p>
      </div>
      <div class="scenes-grid">
        <div
          v-for="(scene, idx) in scenes"
          :key="scene.key"
          class="scene-card"
          :style="{ '--card-color': scene.color, animationDelay: `${idx * 0.08}s` }"
          @click="selectScene(scene.key)"
        >
          <div class="scene-card__bg"></div>
          <div class="scene-card__content">
            <span class="scene-card__icon">{{ scene.icon }}</span>
            <h3>{{ scene.name }}</h3>
            <p>{{ scene.desc }}</p>
            <span class="scene-card__arrow">→</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import AppHeader from '@/components/AppHeader.vue'

const router = useRouter()

const scenes = [
  { key: 'travel', icon: '✈️', name: '旅游', desc: '机场、酒店、问路、购物', color: '#3B82F6' },
  { key: 'dining', icon: '🍜', name: '点餐', desc: '餐厅点单、评价、买单', color: '#F97316' },
  { key: 'business', icon: '💼', name: '商务', desc: '会议、谈判、邮件、社交', color: '#8B5CF6' },
  { key: 'daily', icon: '🏠', name: '日常', desc: '问候、购物、交通、天气', color: '#10B981' },
  { key: 'dating', icon: '❤️', name: '恋爱聊天', desc: '交友、约会、表达情感', color: '#EC4899' },
  { key: 'study', icon: '📖', name: '留学', desc: '课堂、论文、校园生活', color: '#F59E0B' },
]

function selectScene(key: string) {
  router.push({ name: 'Chat', params: { id: 'new' }, query: { scene: key } })
}
</script>

<style scoped>
.scenes-page {
  min-height: 100vh;
  background: linear-gradient(180deg, #F0FDF4 0%, #F9FAFB 100%);
}
.scenes-content {
  max-width: 900px;
  margin: 0 auto;
  padding: 60px 24px;
}
.scenes-header {
  text-align: center;
  margin-bottom: 48px;
  animation: fadeInUp 0.6s ease;
}
.scenes-header h1 {
  font-size: 32px;
  font-weight: 800;
  color: #1F2937;
  margin-bottom: 8px;
}
.scenes-header p {
  color: #6B7280;
  font-size: 15px;
}
@keyframes fadeInUp {
  from { opacity: 0; transform: translateY(20px); }
  to { opacity: 1; transform: translateY(0); }
}
.scenes-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
}
.scene-card {
  position: relative;
  border-radius: 20px;
  overflow: hidden;
  cursor: pointer;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  animation: fadeInUp 0.6s ease both;
  min-height: 180px;
}
.scene-card:hover {
  transform: translateY(-8px) scale(1.02);
  box-shadow: 0 16px 48px rgba(0,0,0,0.15);
}
.scene-card:active {
  transform: translateY(-4px) scale(0.98);
}
.scene-card__bg {
  position: absolute;
  inset: 0;
  background: linear-gradient(135deg, var(--card-color), color-mix(in srgb, var(--card-color) 70%, #000));
  opacity: 0.9;
  transition: opacity 0.3s;
}
.scene-card:hover .scene-card__bg {
  opacity: 1;
}
.scene-card__content {
  position: relative;
  z-index: 1;
  padding: 32px 24px;
  color: white;
}
.scene-card__icon {
  font-size: 44px;
  display: block;
  margin-bottom: 16px;
  transition: transform 0.3s;
}
.scene-card:hover .scene-card__icon {
  transform: scale(1.15) rotate(-5deg);
}
.scene-card__content h3 {
  font-size: 20px;
  font-weight: 700;
  margin-bottom: 6px;
}
.scene-card__content p {
  font-size: 14px;
  opacity: 0.85;
  margin-bottom: 12px;
}
.scene-card__arrow {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border-radius: 50%;
  background: rgba(255,255,255,0.2);
  font-size: 16px;
  transition: all 0.3s;
}
.scene-card:hover .scene-card__arrow {
  background: rgba(255,255,255,0.35);
  transform: translateX(4px);
}

@media (max-width: 768px) {
  .scenes-content {
    padding: 32px 16px;
  }
  .scenes-header h1 {
    font-size: 24px;
  }
  .scenes-grid {
    grid-template-columns: repeat(2, 1fr);
    gap: 12px;
  }
  .scene-card {
    min-height: 150px;
  }
  .scene-card__content {
    padding: 20px 16px;
  }
  .scene-card__icon {
    font-size: 32px;
    margin-bottom: 10px;
  }
  .scene-card__content h3 {
    font-size: 16px;
  }
  .scene-card__content p {
    font-size: 12px;
  }
}
</style>
