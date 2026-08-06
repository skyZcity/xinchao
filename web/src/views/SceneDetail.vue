<template>
  <div class="scene-detail-page">
    <AppHeader />
    <div class="detail-content" v-if="scene">
      <!-- Back button -->
      <button class="back-btn" @click="$router.push('/scenes')">← 返回场景</button>

      <!-- Scene header -->
      <div class="detail-header" :style="{ '--scene-color': scene.color }">
        <div class="detail-header__bg"></div>
        <div class="detail-header__content">
          <span class="detail-header__icon">{{ scene.icon }}</span>
          <h1>{{ scene.name }}</h1>
          <p>{{ scene.desc }}</p>
        </div>
      </div>

      <!-- Scene info -->
      <div class="detail-info">
        <div class="info-item">
          <span class="info-label">难度等级</span>
          <span class="info-value">{{ getDifficultyStars(scene.difficulty) }}</span>
        </div>
        <div class="info-item">
          <span class="info-label">预计时长</span>
          <span class="info-value">⏱️ {{ scene.duration }}</span>
        </div>
        <div class="info-item">
          <span class="info-label">学习语言</span>
          <span class="info-value">🇻🇳 日本語 🇬🇧 English</span>
        </div>
      </div>

      <!-- Keywords preview -->
      <div class="detail-keywords">
        <h2>常用词汇预览</h2>
        <div class="keywords-grid">
          <div v-for="(kw, idx) in scene.keywords" :key="idx" class="keyword-card">
            <div class="keyword-row">
              <span class="keyword-flag">🇻🇳</span>
              <span class="keyword-text kw-vi">{{ kw.vi }}</span>
              <button class="keyword-play" @click="play(kw.vi, 'vi')">▶</button>
            </div>
            <div class="keyword-row">
              <span class="keyword-flag">🇯🇵</span>
              <span class="keyword-text kw-ja">{{ kw.ja }}</span>
              <button class="keyword-play" @click="play(kw.ja, 'ja')">▶</button>
            </div>
            <div class="keyword-row">
              <span class="keyword-flag">🇬🇧</span>
              <span class="keyword-text kw-en">{{ kw.en }}</span>
              <button class="keyword-play" @click="play(kw.en, 'en')">▶</button>
            </div>
            <div class="keyword-row keyword-zh">
              <span class="keyword-flag">🇨🇳</span>
              <span class="keyword-text kw-zh">{{ kw.zh }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Start button -->
      <div class="detail-actions">
        <el-button type="primary" size="large" class="start-btn" @click="startPractice">
          开始练习 →
        </el-button>
      </div>
    </div>

    <!-- Not found -->
    <div v-else class="detail-not-found">
      <p>场景不存在</p>
      <el-button @click="$router.push('/scenes')">返回场景列表</el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AppHeader from '@/components/AppHeader.vue'
import { getSceneByKey, getDifficultyStars } from '@/data/scenes'
import { playAudio } from '@/utils/audio'

const route = useRoute()
const router = useRouter()

const scene = computed(() => getSceneByKey(route.params.key as string))

function play(text: string, lang: 'vi' | 'ja' | 'en') {
  playAudio(text, lang).catch(() => {})
}

function startPractice() {
  if (scene.value) {
    router.push({ name: 'Chat', params: { id: 'new' }, query: { scene: scene.value.key } })
  }
}
</script>

<style scoped>
.scene-detail-page {
  min-height: 100vh;
  background: #F9FAFB;
}
.detail-content {
  max-width: 720px;
  margin: 0 auto;
  padding: 40px 24px 80px;
}
.back-btn {
  background: none;
  border: none;
  color: #6B7280;
  font-size: 14px;
  cursor: pointer;
  margin-bottom: 24px;
  padding: 4px 0;
}
.back-btn:hover {
  color: var(--color-primary);
}

/* Header card */
.detail-header {
  position: relative;
  border-radius: 24px;
  overflow: hidden;
  margin-bottom: 28px;
  min-height: 180px;
}
.detail-header__bg {
  position: absolute;
  inset: 0;
  background: linear-gradient(135deg, var(--scene-color), color-mix(in srgb, var(--scene-color) 70%, #000));
}
.detail-header__content {
  position: relative;
  z-index: 1;
  padding: 40px 32px;
  color: white;
  text-align: center;
}
.detail-header__icon {
  font-size: 56px;
  display: block;
  margin-bottom: 12px;
}
.detail-header__content h1 {
  font-size: 28px;
  font-weight: 800;
  margin-bottom: 6px;
}
.detail-header__content p {
  font-size: 15px;
  opacity: 0.85;
}

/* Info bar */
.detail-info {
  display: flex;
  gap: 16px;
  margin-bottom: 32px;
}
.info-item {
  flex: 1;
  background: white;
  border-radius: 16px;
  padding: 16px;
  text-align: center;
  box-shadow: 0 1px 3px rgba(0,0,0,0.06);
}
.info-label {
  display: block;
  font-size: 12px;
  color: #9CA3AF;
  margin-bottom: 6px;
}
.info-value {
  font-size: 16px;
  font-weight: 600;
  color: #1F2937;
}

/* Keywords */
.detail-keywords {
  margin-bottom: 36px;
}
.detail-keywords h2 {
  font-size: 20px;
  font-weight: 700;
  color: #1F2937;
  margin-bottom: 16px;
}
.keywords-grid {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.keyword-card {
  background: white;
  border-radius: 16px;
  padding: 16px 20px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.06);
}
.keyword-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 4px 0;
}
.keyword-flag {
  font-size: 18px;
  flex-shrink: 0;
  width: 28px;
  text-align: center;
}
.keyword-text {
  flex: 1;
  font-size: 16px;
  font-weight: 500;
}
.kw-vi { color: #DC2626; }
.kw-ja { color: #7C3AED; }
.kw-en { color: #2563EB; }
.kw-zh { color: #1F2937; font-weight: 700; }
.keyword-row.keyword-zh {
  margin-top: 2px;
  padding-top: 6px;
  border-top: 1px dashed #F3F4F6;
}
.keyword-play {
  width: 28px;
  height: 28px;
  border-radius: 50%;
  border: 1px solid #E5E7EB;
  background: #F9FAFB;
  cursor: pointer;
  font-size: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.2s;
  flex-shrink: 0;
}
.keyword-play:hover {
  background: var(--color-primary);
  color: white;
  border-color: var(--color-primary);
}

/* Actions */
.detail-actions {
  text-align: center;
}
.start-btn {
  padding: 14px 48px;
  font-size: 18px;
  border-radius: 16px;
  font-weight: 600;
}

/* Not found */
.detail-not-found {
  text-align: center;
  padding: 80px 24px;
  color: #9CA3AF;
}
.detail-not-found p {
  font-size: 18px;
  margin-bottom: 16px;
}

@media (max-width: 768px) {
  .detail-content {
    padding: 24px 16px 60px;
  }
  .detail-info {
    flex-direction: column;
    gap: 10px;
  }
  .detail-header__content {
    padding: 28px 20px;
  }
  .detail-header__icon {
    font-size: 44px;
  }
  .detail-header__content h1 {
    font-size: 22px;
  }
}
</style>
