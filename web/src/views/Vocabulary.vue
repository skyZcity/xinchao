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
          <div class="vocab-card__header">
            <span class="vocab-card__vietnamese">{{ item.vietnamese }}</span>
            <el-button
              class="play-btn"
              size="small"
              circle
              @click="playAudio(item.vietnamese)"
            >
              🔊
            </el-button>
          </div>
          <div class="vocab-card__chinese">{{ item.chinese_text }}</div>
          <div class="vocab-card__pronunciation" v-if="item.pronunciation">
            {{ item.pronunciation }}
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
import { playVietnamese } from '@/utils/audio'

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

function playAudio(text: string) {
  playVietnamese(text)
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
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 16px;
}
.vocab-card {
  background: white;
  border-radius: 16px;
  padding: 20px;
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
.vocab-card__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}
.vocab-card__vietnamese {
  font-size: 22px;
  font-weight: 700;
  background: linear-gradient(135deg, #8B5CF6, #6366F1);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}
.play-btn {
  background: #F5F3FF !important;
  border: none !important;
  transition: all 0.3s !important;
}
.play-btn:hover {
  background: #EDE9FE !important;
  transform: scale(1.1) !important;
}
.vocab-card__chinese {
  font-size: 16px;
  color: #374151;
  margin-bottom: 6px;
}
.vocab-card__pronunciation {
  font-size: 13px;
  color: #9CA3AF;
  font-style: italic;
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
