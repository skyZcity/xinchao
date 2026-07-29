<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute } from 'vue-router'
import { getAlphabet, getTones, getKana } from '@/api/learn'
import type { Category, Letter, Tone } from '@/api/learn'
import { playAudio } from '@/utils/audio'

const route = useRoute()
const lang = ref((route.query.lang as string) || 'vi')
const categories = ref<Category[]>([])
const loading = ref(true)
const activeTab = ref('')
const kanaScript = ref<'hiragana' | 'katakana'>('hiragana')

const tabs = computed(() => {
  if (lang.value === 'ja') {
    return [
      { key: 'hiragana', label: '平假名' },
      { key: 'katakana', label: '片假名' },
    ]
  }
  return categories.value.map(c => ({ key: c.key, label: c.name }))
})

const currentItems = computed(() => {
  if (lang.value === 'ja') {
    const cat = categories.value.find(c => c.key === kanaScript.value)
    return cat?.items || []
  }
  const cat = categories.value.find(c => c.key === activeTab.value)
  return cat?.items || []
})

function isTone(item: any): item is Tone {
  return 'number' in item
}

function isLetter(item: any): item is Letter {
  return 'char' in item && 'romanization' in item
}

function play(item: Letter | Tone) {
  const text = isLetter(item) ? item.char : item.example_word
  playAudio(text, lang.value)
}

async function loadData() {
  loading.value = true
  categories.value = []
  try {
    if (lang.value === 'ja') {
      const [h, k] = await Promise.all([
        getKana('ja', 'hiragana'),
        getKana('ja', 'katakana'),
      ])
      categories.value = [h, k]
      activeTab.value = 'hiragana'
    } else {
      const alpha = await getAlphabet(lang.value)
      categories.value = [alpha]
      activeTab.value = alpha.key
      if (lang.value === 'vi') {
        try {
          const tones = await getTones('vi')
          categories.value.push(tones)
        } catch { /* no tones */ }
      }
    }
  } catch { /* ignore */ }
  loading.value = false
}

function switchTab(key: string) {
  activeTab.value = key
  if (key === 'hiragana' || key === 'katakana') {
    kanaScript.value = key
  }
}

onMounted(loadData)
</script>

<template>
  <div class="alphabet-page">
    <div class="page-header">
      <h1 class="page-title">
        {{ lang === 'vi' ? '🇻🇳 越南语字母表' : lang === 'ja' ? '🇯🇵 日语五十音' : '🇬🇧 英语音标' }}
      </h1>
      <p class="page-desc">点击任意字符听取发音</p>
    </div>

    <!-- Language switcher -->
    <div class="lang-tabs">
      <button
        v-for="l in [{code:'vi',label:'越南语'},{code:'ja',label:'日语'},{code:'en',label:'英语'}]"
        :key="l.code"
        class="lang-tab"
        :class="{ active: lang === l.code }"
        @click="lang = l.code; loadData()"
      >
        {{ l.label }}
      </button>
    </div>

    <!-- Category tabs -->
    <div v-if="tabs.length > 1" class="category-tabs">
      <button
        v-for="tab in tabs"
        :key="tab.key"
        class="cat-tab"
        :class="{ active: activeTab === tab.key }"
        @click="switchTab(tab.key)"
      >
        {{ tab.label }}
      </button>
    </div>

    <div v-if="loading" class="loading">加载中...</div>

    <template v-else>
      <!-- Letter grid -->
      <div class="letter-grid">
        <div
          v-for="(item, i) in currentItems"
          :key="i"
          class="letter-card"
          @click="play(item)"
        >
          <div class="letter-char">{{ isLetter(item) ? item.char : '' }}</div>
          <div class="letter-roman">{{ isLetter(item) ? item.romanization : '' }}</div>
          <div class="letter-ipa">{{ isLetter(item) ? item.ipa : '' }}</div>
          <div class="letter-play">🔊</div>
        </div>
      </div>

      <!-- Tone section (Vietnamese) -->
      <div v-if="lang === 'vi' && categories.length > 1" class="tones-section">
        <h2 class="section-title">🗣️ 六声调</h2>
        <div class="tone-grid">
          <div
            v-for="tone in (categories[1]?.items || [])"
            :key="(tone as Tone).number"
            class="tone-card"
            @click="play(tone)"
          >
            <div class="tone-num">第{{ (tone as Tone).number }}声</div>
            <div class="tone-name">{{ (tone as Tone).name }}</div>
            <div class="tone-diacritic">{{ (tone as Tone).diacritic }}</div>
            <div class="tone-desc">{{ (tone as Tone).description }}</div>
            <div class="tone-example">
              <span class="tone-word">{{ (tone as Tone).example_word }}</span>
              <span class="tone-ipa">{{ (tone as Tone).example_ipa }}</span>
            </div>
            <div class="tone-play">🔊</div>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<style scoped>
.alphabet-page {
  max-width: 900px;
  margin: 0 auto;
  padding: 40px 20px;
  animation: fadeInUp 0.6s ease;
}

@keyframes fadeInUp {
  from { opacity: 0; transform: translateY(20px); }
  to { opacity: 1; transform: translateY(0); }
}

.page-header {
  text-align: center;
  margin-bottom: 24px;
}

.page-title {
  font-size: 28px;
  font-weight: 800;
  color: var(--color-text);
  margin: 0 0 8px;
}

.page-desc {
  font-size: 14px;
  color: var(--color-text-secondary);
  margin: 0;
}

.lang-tabs, .category-tabs {
  display: flex;
  gap: 8px;
  justify-content: center;
  margin-bottom: 24px;
  flex-wrap: wrap;
}

.lang-tab, .cat-tab {
  padding: 8px 20px;
  border: 2px solid var(--color-border);
  border-radius: 10px;
  background: #fff;
  cursor: pointer;
  font-size: 14px;
  transition: all 0.2s;
}

.lang-tab.active, .cat-tab.active {
  border-color: var(--color-primary);
  background: rgba(16, 185, 129, 0.08);
  color: var(--color-primary);
  font-weight: 600;
}

.loading {
  text-align: center;
  padding: 40px;
  color: var(--color-text-secondary);
}

.letter-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(90px, 1fr));
  gap: 12px;
  margin-bottom: 40px;
}

.letter-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 16px 8px;
  background: #fff;
  border-radius: 14px;
  border: 1px solid var(--color-border);
  cursor: pointer;
  transition: all 0.2s;
  position: relative;
}

.letter-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.1);
  border-color: var(--color-primary);
}

.letter-char {
  font-size: 28px;
  font-weight: 800;
  color: #FF6B45;
  line-height: 1.2;
}

.letter-roman {
  font-size: 12px;
  color: var(--color-text-secondary);
  margin-top: 4px;
}

.letter-ipa {
  font-size: 11px;
  color: #9CA3AF;
  font-family: monospace;
}

.letter-play {
  font-size: 14px;
  margin-top: 6px;
  opacity: 0.4;
}

.letter-card:hover .letter-play {
  opacity: 1;
}

.tones-section {
  margin-top: 20px;
}

.section-title {
  font-size: 20px;
  font-weight: 700;
  color: var(--color-text);
  text-align: center;
  margin-bottom: 20px;
}

.tone-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(160px, 1fr));
  gap: 14px;
}

.tone-card {
  padding: 16px;
  background: #fff;
  border-radius: 14px;
  border: 1px solid var(--color-border);
  cursor: pointer;
  transition: all 0.2s;
  text-align: center;
  position: relative;
}

.tone-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.1);
}

.tone-num {
  font-size: 12px;
  color: var(--color-primary);
  font-weight: 600;
}

.tone-name {
  font-size: 14px;
  font-weight: 700;
  color: var(--color-text);
  margin: 4px 0;
}

.tone-diacritic {
  font-size: 24px;
  margin: 4px 0;
}

.tone-desc {
  font-size: 12px;
  color: var(--color-text-secondary);
}

.tone-example {
  margin-top: 8px;
}

.tone-word {
  font-size: 18px;
  font-weight: 700;
  color: #FF6B45;
  margin-right: 6px;
}

.tone-ipa {
  font-size: 12px;
  color: #9CA3AF;
  font-family: monospace;
}

.tone-play {
  font-size: 14px;
  margin-top: 6px;
  opacity: 0.4;
}

.tone-card:hover .tone-play {
  opacity: 1;
}

@media (max-width: 768px) {
  .letter-grid {
    grid-template-columns: repeat(auto-fill, minmax(70px, 1fr));
    gap: 8px;
  }

  .letter-char {
    font-size: 22px;
  }

  .tone-grid {
    grid-template-columns: repeat(auto-fill, minmax(130px, 1fr));
  }
}
</style>
