<template>
  <div class="scenes-page">
    <AppHeader />
    <div class="scenes-container">
      <div class="scenes-header">
        <span class="section-tag">SCENARIOS</span>
        <h1>真实对话练习场景</h1>
        <p>选择感兴趣的角色情境，体验 AI 导师四语对照辅导与发音纠错</p>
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
          {{ g.label }}
        </button>
      </div>

      <!-- Scene grid -->
      <transition name="content-fade" mode="out-in">
        <div :key="activeGroup" class="scenes-grid">
          <div
            v-for="scene in filteredScenes"
            :key="scene.key"
            class="scene-card hover-card"
            @click="selectScene(scene.key)"
          >
          <div class="scene-card__top">
            <span class="scene-icon">{{ scene.icon }}</span>
            <span class="scene-level">L{{ scene.difficulty }} · 级</span>
          </div>
          <h3>{{ scene.name }}</h3>
          <p>{{ scene.desc }}</p>
          <div class="scene-card__bottom">
            <span class="scene-duration">{{ scene.duration }}</span>
            <span class="scene-arrow">
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
                <path d="M5 12h14M12 5l7 7-7 7"/>
              </svg>
            </span>
          </div>
        </div>
      </div>
      </transition>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import AppHeader from '@/components/AppHeader.vue'
import { SCENE_GROUPS, getScenesByGroup } from '@/data/scenes'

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
  background: var(--color-bg);
}
.scenes-container {
  max-width: 1140px;
  margin: 0 auto;
  padding: 50px 24px 80px;
}
.scenes-header {
  text-align: center;
  margin-bottom: 36px;
}
.section-tag {
  display: inline-block;
  font-size: 11px;
  font-weight: 800;
  letter-spacing: 1.5px;
  color: #EA580C;
  margin-bottom: 8px;
}
.scenes-header h1 {
  font-size: 32px;
  font-weight: 800;
  color: #0F172A;
  margin-bottom: 8px;
  letter-spacing: -0.5px;
}
.scenes-header p {
  color: #64748B;
  font-size: 15px;
}

/* Filter tabs */
.scenes-filters {
  display: flex;
  gap: 8px;
  margin-bottom: 36px;
  flex-wrap: wrap;
  justify-content: center;
}
.filter-tab {
  padding: 8px 18px;
  border-radius: 8px;
  border: 1px solid var(--color-border);
  background: white;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.15s ease;
  color: #475569;
}
.filter-tab:hover {
  border-color: #CBD5E1;
  color: #0F172A;
}
.filter-tab.active {
  background: #FFF7ED;
  color: #EA580C;
  border-color: #FFEDD5;
  font-weight: 600;
}

/* Scene grid */
.scenes-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
  gap: 20px;
}
.scene-card {
  padding: 24px;
  background: white;
  border-radius: 14px;
  border: 1px solid var(--color-border);
  cursor: pointer;
  display: flex;
  flex-direction: column;
  animation: cardEntrance 0.35s ease both;
}
/* Staggered entrance: each card fades in slightly after the previous */
.scene-card:nth-child(1) { animation-delay: 0ms; }
.scene-card:nth-child(2) { animation-delay: 60ms; }
.scene-card:nth-child(3) { animation-delay: 120ms; }
.scene-card:nth-child(4) { animation-delay: 180ms; }
.scene-card:nth-child(5) { animation-delay: 240ms; }
.scene-card:nth-child(6) { animation-delay: 300ms; }
.scene-card:nth-child(7) { animation-delay: 360ms; }
.scene-card:nth-child(8) { animation-delay: 420ms; }

@keyframes cardEntrance {
  from { opacity: 0; transform: translateY(12px); }
  to   { opacity: 1; transform: translateY(0); }
}
.scene-card__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 14px;
}
.scene-icon {
  font-size: 32px;
}
.scene-level {
  font-size: 12px;
  font-weight: 600;
  color: #64748B;
  background: #F1F5F9;
  padding: 3px 8px;
  border-radius: 6px;
}
.scene-card h3 {
  font-size: 17px;
  font-weight: 700;
  color: #0F172A;
  margin-bottom: 6px;
}
.scene-card p {
  font-size: 13px;
  color: #64748B;
  line-height: 1.5;
  margin-bottom: 20px;
  flex: 1;
}
.scene-card__bottom {
  display: flex;
  align-items: center;
  justify-content: space-between;
  border-top: 1px solid #F1F5F9;
  padding-top: 12px;
  font-size: 13px;
  color: #94A3B8;
}
.scene-arrow {
  color: #F97316;
  display: flex;
  align-items: center;
  transition: transform 0.15s ease;
}
.scene-card:hover .scene-arrow {
  transform: translateX(4px);
}

@media (max-width: 768px) {
  .scenes-container {
    padding: 30px 16px 60px;
  }
  .scenes-header h1 {
    font-size: 24px;
  }
  .scenes-grid {
    grid-template-columns: repeat(2, 1fr);
    gap: 12px;
  }
}
</style>
