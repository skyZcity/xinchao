<template>
  <div class="scenes-page">
    <AppHeader />
    <div class="scenes-content">
      <div class="scenes-header">
        <h1>你想学习什么场景？</h1>
        <p>选择一个场景，AI 老师会用越南语、日语、英语三语对照陪你练习</p>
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
          class="scene-card"
          :style="{ '--card-color': scene.color, animationDelay: `${idx * 0.06}s` }"
          @click="selectScene(scene.key)"
        >
          <div class="scene-card__bg"></div>
          <div class="scene-card__content">
            <span class="scene-card__icon">{{ scene.icon }}</span>
            <h3>{{ scene.name }}</h3>
            <p>{{ scene.desc }}</p>
            <div class="scene-card__meta">
              <span class="scene-card__difficulty">{{ getDifficultyStars(scene.difficulty) }}</span>
              <span class="scene-card__duration">{{ scene.duration }}</span>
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
  background: linear-gradient(180deg, #F0FDF4 0%, #F9FAFB 100%);
}
.scenes-content {
  max-width: 1000px;
  margin: 0 auto;
  padding: 60px 24px;
}
.scenes-header {
  text-align: center;
  margin-bottom: 32px;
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

/* Filter tabs */
.scenes-filters {
  display: flex;
  gap: 8px;
  margin-bottom: 32px;
  flex-wrap: wrap;
  justify-content: center;
}
.filter-tab {
  padding: 8px 18px;
  border-radius: 20px;
  border: 1px solid #E5E7EB;
  background: white;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.2s;
  color: #6B7280;
}
.filter-tab:hover {
  border-color: var(--color-primary);
  color: var(--color-primary);
}
.filter-tab.active {
  background: var(--color-primary);
  color: white;
  border-color: var(--color-primary);
}

/* Scene grid */
.scenes-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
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
  padding: 28px 22px;
  color: white;
}
.scene-card__icon {
  font-size: 40px;
  display: block;
  margin-bottom: 12px;
  transition: transform 0.3s;
}
.scene-card:hover .scene-card__icon {
  transform: scale(1.15) rotate(-5deg);
}
.scene-card__content h3 {
  font-size: 18px;
  font-weight: 700;
  margin-bottom: 4px;
}
.scene-card__content p {
  font-size: 13px;
  opacity: 0.85;
  margin-bottom: 10px;
}
.scene-card__meta {
  display: flex;
  gap: 12px;
  font-size: 12px;
  opacity: 0.8;
  margin-bottom: 10px;
}
.scene-card__arrow {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border-radius: 50%;
  background: rgba(255,255,255,0.2);
  font-size: 14px;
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
    padding: 18px 14px;
  }
  .scene-card__icon {
    font-size: 30px;
    margin-bottom: 8px;
  }
  .scene-card__content h3 {
    font-size: 15px;
  }
  .scene-card__content p {
    font-size: 11px;
  }
  .scenes-filters {
    gap: 6px;
  }
  .filter-tab {
    padding: 6px 12px;
    font-size: 12px;
  }
}
</style>
