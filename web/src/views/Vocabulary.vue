<template>
  <div class="vocabulary-page">
    <AppHeader />
    <div class="vocabulary-content">
      <div class="page-header">
        <h1>📝 {{ t('vocab.title') }}</h1>
        <p class="page-desc" v-if="items.length > 0">{{ t('vocab.count', { count: items.length }) }}</p>
      </div>
      <div v-if="loading" v-loading="true" element-loading-text="加载中..." class="loading-container"></div>
      <div v-else-if="items.length === 0" class="empty">
        <div class="empty-icon">📚</div>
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
              <span class="vocab-text vocab-ja" v-html="furiganaHTML(item.japanese)"></span>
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
import { t } from '@/i18n/ui'

const items = ref<VocabularyItem[]>([])
const loading = ref(false)

/** Convert {kanji}reading furigana notation into <ruby> HTML. */
function furiganaHTML(text: string): string {
  if (!text) return ''
  const esc = (s: string) =>
    s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
  const parts: string[] = []
  let remaining = text
  const re = /^([^{}]*?)\{([^}]+)\}/
  while (remaining) {
    const m = remaining.match(re)
    if (!m) { parts.push(esc(remaining)); break }
    const [, base, reading] = m
    parts.push(`<ruby>${esc(base)}<rt>${esc(reading)}</rt></ruby>`)
    remaining = remaining.slice(m[0].length)
  }
  return parts.join('')
}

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
  align-items: baseline;
  gap: 8px;
  padding: 4px 0;
}
.vocab-row--zh {
  border-top: 1px dashed #E5E7EB;
  padding-top: 8px;
  margin-top: 6px;
}
.vocab-flag {
  font-size: 18px;
  flex-shrink: 0;
  width: 24px;
  text-align: center;
}
.vocab-text-wrap {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.vocab-text {
  flex: 1;
  font-size: 17px;
  font-weight: 600;
}
.vocab-vi { color: #DC2626; }
.vocab-ja { color: #7C3AED; }
.vocab-en { color: #2563EB; }
.vocab-zh { color: #1F2937; }
.vocab-ipa {
  font-size: 12px;
  color: #9CA3AF;
  font-family: 'Lucida Sans Unicode', 'Arial Unicode MS', monospace;
  letter-spacing: 0.5px;
}
.vocab-pinyin {
  font-size: 12px;
  color: #DC2626;
  font-weight: 500;
  letter-spacing: 0.5px;
}
ruby { ruby-position: over; }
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
