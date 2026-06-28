<template>
  <div class="vocabulary-page">
    <AppHeader />
    <div class="vocabulary-content">
      <h1>生词本</h1>
      <div v-if="loading" v-loading="true" element-loading-text="加载中..." class="loading-container"></div>
      <div v-else-if="items.length === 0" class="empty">
        <p>还没有收藏的生词</p>
        <p class="empty-hint">在对话中点击 ⭐ 收藏按钮添加生词</p>
      </div>
      <div v-else class="vocabulary-list">
        <div v-for="item in items" :key="item.id" class="vocab-card">
          <div class="vocab-card__vietnamese">{{ item.vietnamese }}</div>
          <div class="vocab-card__chinese">{{ item.chinese_text }}</div>
          <div class="vocab-card__pronunciation" v-if="item.pronunciation">
            {{ item.pronunciation }}
          </div>
          <el-button size="small" @click="playAudio(item.vietnamese)">
            🔊 播放
          </el-button>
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
  background: var(--color-bg);
}
.vocabulary-content {
  max-width: 900px;
  margin: 0 auto;
  padding: 40px 24px;
}
.vocabulary-content h1 {
  font-size: 28px;
  margin-bottom: 32px;
}
.empty {
  text-align: center;
  padding: 60px 0;
  color: var(--color-text-secondary);
}
.empty-hint {
  font-size: 14px;
  margin-top: 8px;
}
.vocabulary-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 16px;
}
.vocab-card {
  background: white;
  border-radius: 12px;
  padding: 20px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.08);
}
.vocab-card__vietnamese {
  font-size: 22px;
  font-weight: 600;
  color: var(--color-primary);
  margin-bottom: 8px;
}
.vocab-card__chinese {
  font-size: 16px;
  margin-bottom: 8px;
}
.vocab-card__pronunciation {
  color: var(--color-text-secondary);
  font-size: 14px;
  margin-bottom: 12px;
}

@media (max-width: 768px) {
  .vocabulary-content {
    padding: 24px 16px;
  }
  .vocabulary-content h1 {
    font-size: 22px;
  }
  .vocabulary-list {
    grid-template-columns: 1fr;
  }
}
</style>