<template>
  <div class="vocabulary-page">
    <AppHeader />
    <div class="vocabulary-content">
      <div class="page-header">
        <h1>{{ t('vocab.title') }}</h1>
        <p class="page-desc" v-if="items.length > 0">{{ t('vocab.count', { count: items.length }) }}</p>
      </div>
      <div v-if="loading" v-loading="true" element-loading-text="加载中..." class="loading-container"></div>
      <div v-else-if="items.length === 0" class="empty">
        <h3>{{ t('vocab.empty') }}</h3>
        <p>{{ t('vocab.emptyDesc') }}</p>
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
            <div class="vocab-text-wrap">
              <span class="vocab-text vocab-vi">{{ item.vietnamese }}</span>
              <span v-if="item.pronunciation" class="vocab-ipa">[{{ item.pronunciation }}]</span>
            </div>
            <button class="vocab-play" @click="play(item.vietnamese, 'vi')">▶</button>
          </div>
          <!-- Japanese -->
          <div class="vocab-row" v-if="item.japanese">
            <span class="vocab-flag">🇯🇵</span>
            <div class="vocab-text-wrap">
              <span class="vocab-text vocab-ja" v-html="item.furiganaHtml"></span>
              <span v-if="item.pronunciation_ja" class="vocab-ipa">[{{ item.pronunciation_ja }}]</span>
            </div>
            <button class="vocab-play" @click="play(item.japanese!, 'ja')">▶</button>
          </div>
          <!-- English -->
          <div class="vocab-row" v-if="item.english">
            <span class="vocab-flag">🇬🇧</span>
            <div class="vocab-text-wrap">
              <span class="vocab-text vocab-en">{{ item.english }}</span>
              <span v-if="item.pronunciation_en" class="vocab-ipa">[{{ item.pronunciation_en }}]</span>
            </div>
            <button class="vocab-play" @click="play(item.english!, 'en')">▶</button>
          </div>
          <!-- Chinese -->
          <div class="vocab-row vocab-row--zh" v-if="item.chinese_text">
            <span class="vocab-flag">🇨🇳</span>
            <div class="vocab-text-wrap">
              <span class="vocab-text vocab-zh">{{ item.chinese_text }}</span>
              <span v-if="item.pinyin" class="vocab-pinyin">{{ item.pinyin }}</span>
            </div>
            <button class="vocab-play" @click="play(item.chinese_text, 'zh')">▶</button>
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
import { furiganaHTML } from '@/utils/furigana'
import { t } from '@/i18n/ui'

// Local type that carries the pre-rendered furigana HTML so the template
// never has to call furiganaHTML() during render (that would re-parse every
// item's Japanese text on each re-render of the v-for list).
type VocabRow = VocabularyItem & { furiganaHtml?: string }

const items = ref<VocabRow[]>([])
const loading = ref(false)

async function loadVocabulary() {
  loading.value = true
  try {
    const res = await listVocabulary()
    if (res.code === 0) {
      items.value = res.data.map(item => ({
        ...item,
        furiganaHtml: item.japanese ? furiganaHTML(item.japanese) : undefined,
      }))
    }
  } catch {
    ElMessage.error('加载生词本失败')
  } finally {
    loading.value = false
  }
}

function play(text: string, lang: 'vi' | 'ja' | 'en' | 'zh') {
  playAudio(text, lang as 'vi' | 'ja' | 'en' | 'zh').catch(() => {})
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
  max-width: 800px;
  margin: 0 auto;
  padding: 36px 24px;
}
.page-header {
  margin-bottom: 24px;
  text-align: center;
}
.page-header h1 {
  font-size: 26px;
  font-weight: 700;
  color: #1F2937;
  margin-bottom: 4px;
}
.page-desc {
  color: #9CA3AF;
  font-size: 13px;
}
.empty {
  text-align: center;
  padding: 64px 0;
}
.empty h3 {
  font-size: 16px;
  color: #6B7280;
  margin-bottom: 6px;
}
.empty p {
  color: #9CA3AF;
  font-size: 13px;
}
.vocabulary-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 12px;
}
.vocab-card {
  background: white;
  border-radius: 10px;
  padding: 16px 18px;
  box-shadow: var(--shadow-xs);
  border: 1px solid var(--color-border);
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}
.vocab-card:hover {
  border-color: #CBD5E1;
  box-shadow: var(--shadow-sm);
}

/* Language rows */
.vocab-row {
  display: flex;
  align-items: baseline;
  gap: 8px;
  padding: 3px 0;
}
.vocab-row--zh {
  border-top: 1px dashed #E5E7EB;
  padding-top: 6px;
  margin-top: 4px;
}
.vocab-flag {
  font-size: 16px;
  flex-shrink: 0;
  width: 22px;
  text-align: center;
}
.vocab-text-wrap {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.vocab-text {
  flex: 1;
  font-size: 15px;
  font-weight: 600;
}
.vocab-vi { color: #DC2626; }
.vocab-ja { color: #7C3AED; }
.vocab-en { color: #2563EB; }
.vocab-zh { color: #1F2937; }
.vocab-ipa {
  font-size: 11px;
  color: #9CA3AF;
  font-family: 'Lucida Sans Unicode', 'Arial Unicode MS', monospace;
  letter-spacing: 0.5px;
}
.vocab-pinyin {
  font-size: 11px;
  color: #DC2626;
  font-weight: 500;
  letter-spacing: 0.5px;
}
ruby { ruby-position: over; }
.vocab-play {
  width: 26px;
  height: 26px;
  border-radius: 50%;
  border: 1px solid #E5E7EB;
  background: #F9FAFB;
  cursor: pointer;
  font-size: 9px;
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

@media (max-width: 768px) {
  .vocabulary-content {
    padding: 24px 16px;
  }
  .page-header h1 {
    font-size: 22px;
  }
  .vocabulary-list {
    grid-template-columns: 1fr;
  }
}
</style>
