<template>
  <div class="scenes-page">
    <AppHeader />
    <div class="scenes-content">
      <h1>你想学习什么场景？</h1>
      <div class="scenes-grid">
        <el-card
          v-for="scene in scenes"
          :key="scene.key"
          class="scene-card"
          shadow="hover"
          @click="selectScene(scene.key)"
        >
          <div class="scene-icon">{{ scene.icon }}</div>
          <h3>{{ scene.name }}</h3>
          <p>{{ scene.desc }}</p>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import AppHeader from '@/components/AppHeader.vue'

const router = useRouter()

const scenes = [
  { key: 'travel', icon: '✈️', name: '旅游', desc: '机场、酒店、问路' },
  { key: 'dining', icon: '🍜', name: '点餐', desc: '餐厅点单、买单' },
  { key: 'business', icon: '💼', name: '商务', desc: '会议、谈判、邮件' },
  { key: 'daily', icon: '🏠', name: '日常', desc: '购物、交通、天气' },
  { key: 'dating', icon: '❤️', name: '恋爱聊天', desc: '交友、约会、表达' },
  { key: 'study', icon: '🎓', name: '留学', desc: '校园、论文、生活' },
]

function selectScene(key: string) {
  router.push({ name: 'Chat', params: { id: 'new' }, query: { scene: key } })
}
</script>

<style scoped>
.scenes-page {
  min-height: 100vh;
  background: var(--color-bg);
}
.scenes-content {
  max-width: 900px;
  margin: 0 auto;
  padding: 60px 24px;
}
.scenes-content h1 {
  text-align: center;
  margin-bottom: 48px;
  font-size: 28px;
}
.scenes-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 24px;
}
.scene-card {
  text-align: center;
  cursor: pointer;
  border-radius: 16px;
  transition: transform 0.2s;
}
.scene-card:hover {
  transform: translateY(-4px);
}
.scene-icon {
  font-size: 48px;
  margin-bottom: 12px;
}
.scene-card h3 {
  margin-bottom: 8px;
}
.scene-card p {
  color: var(--color-text-secondary);
  font-size: 14px;
}

@media (max-width: 768px) {
  .scenes-content {
    padding: 32px 16px;
  }
  .scenes-content h1 {
    font-size: 22px;
    margin-bottom: 32px;
  }
  .scenes-grid {
    grid-template-columns: repeat(2, 1fr);
    gap: 12px;
  }
  .scene-icon {
    font-size: 36px;
  }
}
</style>