<template>
  <div class="scenes-page">
    <AppHeader />
    <div class="scenes-content">
      <div class="scenes-header">
        <span class="header-badge">REAL-WORLD SCENARIOS</span>
        <h1>选择场景，开启专业 AI 对话</h1>
        <p>AI 老师将提供越南语、日语、英语三语对照与音标辅助练习</p>
      </div>

      <!-- Group filter tabs -->
      <div class="scenes-filters">
        <button
          v-for="g in SCENE_GROUPS"
          :key="g.key"
          class="filter-tab"
          :class="{ active: activeGroup === g.key }"
          @click="activeGroup = g.key"
        >
          {{ g.icon }} {{ g.label }}
        </button>
      </div>

      <!-- Scene grid -->
      <div class="scenes-grid">
        <div
          v-for="(scene, idx) in filteredScenes"
          :key="scene.key"
          class="scene-card hover-lift"
          :style="{ '--card-color': scene.color, animationDelay: `${idx * 0.05}s` }"
          @click="selectScene(scene.key)"
        >
          <div class="scene-card__bg"></div>
          <div class="scene-card__content">
            <span class="scene-card__icon">{{ scene.icon }}</span>
            <h3>{{ scene.name }}</h3>
            <p>{{ scene.desc }}</p>
            <div class="scene-card__meta">
              <span class="scene-card__difficulty">{{ getDifficultyStars(scene.difficulty) }}</span>
              <span class="scene-card__duration">⏱️ {{ scene.duration }}</span>
            </div>
            <span class="scene-card__arrow">→</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import AppHeader from '@/components/AppHeader.vue'
import { SCENE_GROUPS, getDifficultyStars, getScenesByGroup } from '@/data/scenes'

const router = useRouter()
const activeGroup = ref('all')

const filteredScenes = computed(() => getScenesByGroup(activeGroup.value))

function selectScene(key: string) {
  router.push({ name: 'SceneDetail', params: { key } })
}
</script>

<style scoped>
.scenes-page {
  min-height: 100vh;
  background: radial-gradient(circle at 50% 0%, #ECFDF5 0%, #F8FAFC 60%);
}
.scenes-content {
  max-width: 1100px;
  margin: 0 auto;
  padding: 60px 24px 100px;
}
.scenes-header {
  text-align: center;
  margin-bottom: 40px;
  animation: fadeInUp 0.6s ease;
}
.header-badge {
  display: inline-block;
  font-size: 12px;
  font-weight: 800;
  letter-spacing: 1.5px;
  color: #10B981;
  margin-bottom: 8px;
}
.scenes-header h1 {
  font-size: 36px;
  font-weight: 900;
  color: #0F172A;
  margin-bottom: 10px;
  letter-spacing: -0.5px;
}
.scenes-header p {
  color: #64748B;
  font-size: 16px;
}

/* Filter tabs */
.scenes-filters {
  display: flex;
  gap: 10px;
  margin-bottom: 40px;
  flex-wrap: wrap;
  justify-content: center;
}
.filter-tab {
  padding: 10px 22px;
  border-radius: 9999px;
  border: 1px solid #E2E8F0;
  background: white;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.25s cubic-bezier(0.4, 0, 0.2, 1);
  color: #64748B;
  box-shadow: 0 2px 8px rgba(0,0,0,0.03);
}
.filter-tab:hover {
  border-color: #10B981;
  color: #10B981;
}
.filter-tab.active {
  background: #10B981;
  color: white;
  border-color: #10B981;
  box-shadow: 0 4px 14px rgba(16, 185, 129, 0.35);
}

/* Scene grid */
.scenes-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
  gap: 24px;
}
.scene-card {
  position: relative;
  border-radius: 22px;
  overflow: hidden;
  cursor: pointer;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  animation: fadeInUp 0.6s ease both;
  min-height: 200px;
  box-shadow: 0 4px 16px rgba(0,0,0,0.08);
}
.scene-card:hover {
  transform: translateY(-8px) scale(1.02);
  box-shadow: 0 16px 40px rgba(0,0,0,0.18);
}
.scene-card__bg {
  position: absolute;
  inset: 0;
  background: linear-gradient(135deg, var(--card-color, #10B981), color-mix(in srgb, var(--card-color, #10B981) 75%, #000));
  opacity: 0.92;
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
  margin-bottom: 14px;
  transition: transform 0.3s ease;
}
.scene-card:hover .scene-card__icon {
  transform: scale(1.18) rotate(-4deg);
}
.scene-card__content h3 {
  font-size: 20px;
  font-weight: 800;
  margin-bottom: 6px;
  letter-spacing: -0.3px;
}
.scene-card__content p {
  font-size: 13px;
  opacity: 0.9;
  margin-bottom: 14px;
  line-height: 1.5;
}
.scene-card__meta {
  display: flex;
  gap: 14px;
  font-size: 12px;
  opacity: 0.85;
  margin-bottom: 12px;
  font-weight: 500;
}
.scene-card__arrow {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.25);
  font-size: 14px;
  transition: all 0.3s ease;
  font-weight: 700;
}
.scene-card:hover .scene-card__arrow {
  background: rgba(255, 255, 255, 0.4);
  transform: translateX(6px);
}

@media (max-width: 768px) {
  .scenes-content {
    padding: 36px 16px 60px;
  }
  .scenes-header h1 {
    font-size: 26px;
  }
  .scenes-grid {
    grid-template-columns: repeat(2, 1fr);
    gap: 14px;
  }
}
</style>
