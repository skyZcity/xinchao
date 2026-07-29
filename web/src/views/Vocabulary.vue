<template>
  <div class="vocabulary-page">
    <AppHeader />
    <div class="vocabulary-content">
      <div class="page-header">
        <h1>📝 生词本</h1>
        <p class="page-desc" v-if="items.length > 0">已收藏 {{ items.length }} 个生词</p>
      </div>
      <div v-if="loading" v-loading="true" element-loading-text="加载中..." class="loading-container"></div>
      <div v-else-if="items.length === 0" class="empty">
        <div class="empty-icon">📚</div>
        <h3>还没有收藏的生词</h3>
        <p>在对话中点击 ⭐ 收藏按钮添加生词</p>
      </div>
      <div v-else class="vocabulary-list">
        <div
          v-for="(item, idx) in items"
          :key="item.id"
          class="vocab-card"
          :style="{ animationDelay: `${idx * 0.05}s` }"
        >
          <!-- Vietnamese -->
          <div class="vocab-row">
            <span class="vocab-flag">🇻🇳</span>
            <span class="vocab-text vocab-vi">{{ item.vietnamese }}</span>
            <button class="vocab-play" @click="play(item.vietnamese, 'vi')">▶</button>
          </div>
          <!-- Japanese -->
          <div class="vocab-row" v-if="item.japanese">
            <span class="vocab-flag">🇯🇵</span>
            <span class="vocab-text vocab-ja">{{ item.japanese }}</span>
            <button class="vocab-play" @click="play(item.japanese!, 'ja')">▶</button>
          </div>
          <!-- English -->
          <div class="vocab-row" v-if="item.english">
            <span class="vocab-flag">🇬🇧</span>
            <span class="vocab-text vocab-en">{{ item.english }}</span>
            <button class="vocab-play" @click="play(item.english!, 'en')">▶</button>
          </div>
          <!-- Chinese -->
          <div class="vocab-chinese">{{ item.chinese_text }}</div>
          <!-- Pronunciation -->
          <div class="vocab-pronunciation" v-if="item.pronunciation || item.pronunciation_ja || item.pronunciation_en">
            <span v-if="item.pronunciation">🇻🇳 {{ item.pronunciation }}</span>
            <span v-if="item.pronunciation_ja">🇯🇵 {{ item.pronunciation_ja }}</span>
            <span v-if="item.pronunciation_en">🇬🇧 {{ item.pronunciation_en }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import AppHeader from '@/components/AppHeader.vue'
import { listVocabulary, type VocabularyItem } from '@/api/vocabulary'
import { playAudio } from '@/utils/audio'

const items = ref<VocabularyItem[]>([])
const loading = ref(false)

async function loadVocabulary() {
  loading.value = true
  try {
    const res = await listVocabulary()
    if (res.code === 0) {
      items.value = res.data
    }
  } catch {
    ElMessage.error('加载生词本失败')
  } finally {
    loading.value = false
  }
}

function play(text: string, lang: 'vi' | 'ja' | 'en') {
  playAudio(text, lang).catch(() => {})
}

onMounted(() => {
  loadVocabulary()
})
</script>

<style scoped>
.vocabulary-page {
  min-height: 100vh;
  background: linear-gradient(180deg, #F5F3FF 0%, #F9FAFB 100%);
}
.vocabulary-content {
  max-width: 900px;
  margin: 0 auto;
  padding: 40px 24px;
}
.page-header {
  margin-bottom: 32px;
  animation: fadeInUp 0.5s ease;
}
.page-header h1 {
  font-size: 32px;
  font-weight: 800;
  color: #1F2937;
  margin-bottom: 4px;
}
.page-desc {
  color: #9CA3AF;
  font-size: 14px;
}
@keyframes fadeInUp {
  from { opacity: 0; transform: translateY(16px); }
  to { opacity: 1; transform: translateY(0); }
}
.empty {
  text-align: center;
  padding: 80px 0;
  animation: fadeInUp 0.5s ease;
}
.empty-icon {
  font-size: 64px;
  margin-bottom: 16px;
}
.empty h3 {
  font-size: 18px;
  color: #6B7280;
  margin-bottom: 8px;
}
.empty p {
  color: #9CA3AF;
  font-size: 14px;
}
.vocabulary-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 16px;
}
.vocab-card {
  background: white;
  border-radius: 16px;
  padding: 18px 20px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.06);
  border: 1px solid #F3F4F6;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  animation: fadeInUp 0.5s ease both;
}
.vocab-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 8px 24px rgba(0,0,0,0.1);
  border-color: #C4B5FD;
}

/* Language rows */
.vocab-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 4px 0;
}
.vocab-flag {
  font-size: 18px;
  flex-shrink: 0;
  width: 24px;
  text-align: center;
}
.vocab-text {
  flex: 1;
  font-size: 18px;
  font-weight: 600;
}
.vocab-vi { color: #DC2626; }
.vocab-ja { color: #7C3AED; }
.vocab-en { color: #2563EB; }
.vocab-play {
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
.vocab-play:hover {
  background: var(--color-primary);
  color: white;
  border-color: var(--color-primary);
}

.vocab-chinese {
  font-size: 14px;
  color: #6B7280;
  margin-top: 6px;
  padding-left: 32px;
}
.vocab-pronunciation {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 6px;
  padding-left: 32px;
}
.vocab-pronunciation span {
  font-size: 12px;
  color: #9CA3AF;
  background: #F3F4F6;
  padding: 2px 8px;
  border-radius: 10px;
}

@media (max-width: 768px) {
  .vocabulary-content {
    padding: 24px 16px;
  }
  .page-header h1 {
    font-size: 24px;
  }
  .vocabulary-list {
    grid-template-columns: 1fr;
  }
}
</style>
