<template>
  <div class="scenes-page">
    <AppHeader />
    <div class="scenes-container">
      <div class="scenes-header">
        <h1>真实对话练习场景</h1>
        <p>选择感兴趣的角色情境，体验 AI 导师辅导与发音纠错</p>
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
            <span class="scene-icon">{{ scene.icon }}</span>
            <h3>{{ scene.name }}</h3>
            <p>{{ scene.desc }}</p>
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
  max-width: 1024px;
  margin: 0 auto;
  padding: 36px 24px 56px;
}
.scenes-header {
  text-align: center;
  margin-bottom: 28px;
}
.scenes-header h1 {
  font-size: 26px;
  font-weight: 700;
  color: #0F172A;
  margin-bottom: 6px;
  letter-spacing: -0.4px;
}
.scenes-header p {
  color: #64748B;
  font-size: 14px;
}

/* Filter tabs */
.scenes-filters {
  display: flex;
  gap: 6px;
  margin-bottom: 28px;
  flex-wrap: wrap;
  justify-content: center;
}
.filter-tab {
  padding: 6px 14px;
  border-radius: 6px;
  border: 1px solid var(--color-border);
  background: white;
  font-size: 13px;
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
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 14px;
}
.scene-card {
  padding: 18px;
  background: white;
  border-radius: 8px;
  border: 1px solid var(--color-border);
  cursor: pointer;
  display: flex;
  flex-direction: column;
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}
.scene-card:hover {
  border-color: #CBD5E1;
  box-shadow: var(--shadow-sm);
}
.scene-icon {
  font-size: 28px;
  margin-bottom: 10px;
}
.scene-card h3 {
  font-size: 15px;
  font-weight: 700;
  color: #0F172A;
  margin-bottom: 4px;
}
.scene-card p {
  font-size: 13px;
  color: #64748B;
  line-height: 1.5;
  margin: 0;
}

@media (max-width: 768px) {
  .scenes-container {
    padding: 24px 16px 40px;
  }
  .scenes-header h1 {
    font-size: 22px;
  }
  .scenes-grid {
    grid-template-columns: repeat(2, 1fr);
    gap: 10px;
  }
}
</style>
