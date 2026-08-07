<template>
  <div class="settings-page">
    <AppHeader />
    <div class="settings-content">
      <h1>模型设置</h1>

      <div v-if="loading" v-loading="true" element-loading-text="加载中..." class="loading-container"></div>

      <template v-else>
        <section class="settings-section">
          <el-card shadow="never" class="settings-card">
            <template #header>
              <div class="card-header">
                <span>大模型配置</span>
                <div class="card-tags">
                  <el-tag v-if="hasApiKeyStored" type="warning" size="small">API Key 已设置</el-tag>
                  <el-tag v-if="hasCustomConfig" type="success" size="small">自定义配置</el-tag>
                  <el-tag v-if="!hasCustomConfig" type="info" size="small">使用默认配置</el-tag>
                </div>
              </div>
            </template>

            <el-alert
              type="info"
              :closable="false"
              show-icon
              class="settings-alert"
            >
              <template #title>
                支持所有 OpenAI 兼容协议的大模型服务，留空则使用系统默认配置。
              </template>
            </el-alert>

            <el-form :model="form" label-width="100px" class="settings-form">
              <el-form-item label="API Key">
                <el-input
                  v-model="form.api_key"
                  :type="showKey ? 'text' : 'password'"
                  :placeholder="hasApiKeyStored ? `已设置 (${apiKeyMasked}) · 留空不修改` : 'sk-xxx'"
                  clearable
                >
                  <template #suffix>
                    <el-icon
                      class="key-toggle"
                      @click="showKey = !showKey"
                    >
                      <View v-if="showKey" />
                      <Hide v-else />
                    </el-icon>
                  </template>
                </el-input>
                <div v-if="hasApiKeyStored" style="margin-top: 6px; font-size: 12px; color: #909399;">
                  已有密钥 {{ apiKeyMasked }}，留空则不修改。输入新值将替换。
                </div>
              </el-form-item>

              <el-form-item label="Base URL">
                <el-input
                  v-model="form.base_url"
                  placeholder="https://api.openai.com/v1"
                  clearable
                />
              </el-form-item>

              <el-form-item label="模型名称">
                <el-input
                  v-model="form.model"
                  placeholder="gpt-4o-mini"
                  clearable
                />
              </el-form-item>

              <el-form-item>
                <el-button
                  type="primary"
                  :loading="saving"
                  @click="handleSave"
                >
                  保存配置
                </el-button>
                <el-button @click="handleReset">
                  恢复默认
                </el-button>
              </el-form-item>
            </el-form>
          </el-card>
        </section>

        <section class="settings-section">
          <el-card shadow="never" class="settings-card">
            <template #header>
              <div class="card-header">
                <span>🔊 语音合成 (TTS)</span>
                <el-tag :type="ttsMode === 'server' ? 'success' : 'info'" size="small">
                  {{ ttsMode === 'server' ? 'AI 语音' : '浏览器语音' }}
                </el-tag>
              </div>
            </template>

            <el-form label-width="110px" class="settings-form">
              <el-form-item label="语音引擎">
                <el-radio-group v-model="ttsMode" @change="saveTtsSettings">
                  <el-radio value="server">服务端 AI（高质量，推荐）</el-radio>
                  <el-radio value="local">本地浏览器（免费，离线可用）</el-radio>
                </el-radio-group>
                <div class="form-tip">
                  AI 语音使用 gpt-4o-mini-tts，音质自然；本地语音质量因设备和浏览器而异
                </div>
              </el-form-item>

              <el-form-item label="试听语言">
                <el-radio-group v-model="ttsLang" @change="refreshBrowserVoices">
                  <el-radio value="vi">越南语</el-radio>
                  <el-radio value="ja">日语</el-radio>
                  <el-radio value="en">英语</el-radio>
                </el-radio-group>
              </el-form-item>

              <!-- AI Voice selector (server mode) -->
              <el-form-item v-if="ttsMode === 'server'" label="AI 声音">
                <el-select
                  :model-value="getSelectedServerVoice()"
                  placeholder="选择 AI 声音"
                  style="width: 220px"
                  @change="onServerVoiceChange"
                >
                  <el-option
                    v-for="v in SERVER_VOICE_OPTIONS"
                    :key="v"
                    :label="v.charAt(0).toUpperCase() + v.slice(1)"
                    :value="v"
                  />
                </el-select>
              </el-form-item>

              <!-- Browser voice selector (local mode) -->
              <el-form-item v-else label="浏览器声音">
                <el-select
                  :model-value="getPreferredVoice(ttsLang) || (browserVoices[0]?.name ?? '')"
                  placeholder="选择浏览器声音"
                  style="width: 280px"
                  @change="onBrowserVoiceChange"
                >
                  <el-option
                    v-for="v in browserVoices"
                    :key="v.name"
                    :label="v.name"
                    :value="v.name"
                  >
                    <span style="float: left">{{ v.name }}</span>
                    <span style="float: right; color: #8492a6; font-size: 12px; margin-left: 8px">
                      {{ v.local ? '本地' : '远程' }}
                    </span>
                  </el-option>
                </el-select>
                <div v-if="browserVoices.length === 0" class="form-tip">
                  未检测到 {{ ttsLang }} 语音，请等待加载或切换引擎
                </div>
              </el-form-item>

              <el-form-item label="语速">
                <div class="rate-row">
                  <el-slider
                    v-model="ttsRate"
                    :min="0.5"
                    :max="1.5"
                    :step="0.05"
                    :format-tooltip="(v: number) => v.toFixed(2) + 'x'"
                    @change="saveTtsSettings"
                  />
                  <el-button
                    type="primary"
                    size="small"
                    :loading="previewing"
                    :icon="VideoPlay"
                    @click="handlePreview"
                    style="margin-left: 12px; flex-shrink: 0"
                  >
                    试听
                  </el-button>
                </div>
                <div class="form-tip">
                  单词推荐 0.90，短句 0.95，长文 1.00；过低会让声音拖沓机械
                </div>
              </el-form-item>
            </el-form>
          </el-card>
        </section>

        <section class="settings-section">
          <el-card shadow="never" class="settings-card">
            <template #header>
              <span>常用服务示例</span>
            </template>

            <div class="preset-list">
              <div
                v-for="preset in presets"
                :key="preset.name"
                class="preset-item"
                @click="applyPreset(preset)"
              >
                <div class="preset-name">{{ preset.icon }} {{ preset.name }}</div>
                <div class="preset-desc">{{ preset.model }}</div>
              </div>
            </div>
          </el-card>
        </section>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { View, Hide, VideoPlay } from '@element-plus/icons-vue'
import AppHeader from '@/components/AppHeader.vue'
import { getLLMSettings, updateLLMSettings, type LLMSettings } from '@/api/settings'
import {
  getVoicesFor,
  setPreferredVoice,
  getPreferredVoice,
  setPreferredServerVoice,
  getPreferredServerVoice,
  SERVER_VOICE_OPTIONS,
  playAudio,
} from '@/utils/audio'
import type { TTSVoiceInfo } from '@/utils/audio'

const form = ref<LLMSettings>({
  api_key: '',
  base_url: '',
  model: '',
})
const loading = ref(true)
const saving = ref(false)
const showKey = ref(false)
const hasApiKeyStored = ref(false)
const apiKeyMasked = ref('')

// TTS settings
const ttsMode = ref<'local' | 'server'>('server')
const ttsRate = ref(0.92)
const ttsLang = ref<'vi' | 'ja' | 'en'>('en')
const browserVoices = ref<TTSVoiceInfo[]>([])
const previewing = ref(false)
const previewText: Record<string, string> = {
  vi: 'Xin chào, rất vui được gặp bạn',
  ja: 'こんにちは、はじめまして',
  en: 'Hello, nice to meet you',
}

function loadTtsSettings() {
  ttsMode.value = (localStorage.getItem('tts_mode') as 'local' | 'server') || 'server'
  ttsRate.value = parseFloat(localStorage.getItem('tts_rate') || '0.92')
  ttsLang.value = (localStorage.getItem('tts_preview_lang') as 'vi' | 'ja' | 'en') || 'en'
  refreshBrowserVoices()
}

function refreshBrowserVoices() {
  setTimeout(() => {
    browserVoices.value = getVoicesFor(ttsLang.value)
  }, 400)
}

function saveTtsSettings() {
  localStorage.setItem('tts_mode', ttsMode.value)
  localStorage.setItem('tts_rate', String(ttsRate.value))
  localStorage.setItem('tts_preview_lang', ttsLang.value)
  ElMessage.success('语音设置已保存')
}

function onBrowserVoiceChange(voiceName: string) {
  setPreferredVoice(ttsLang.value, voiceName)
  saveTtsSettings()
}

function onServerVoiceChange(voice: string) {
  setPreferredServerVoice(ttsLang.value, voice)
  saveTtsSettings()
}

function getSelectedServerVoice(): string {
  return getPreferredServerVoice(ttsLang.value)
}

async function handlePreview() {
  previewing.value = true
  try {
    await playAudio(previewText[ttsLang.value], ttsLang.value)
  } catch {
    ElMessage.error('试听失败，请检查网络或切换至本地模式')
  } finally {
    previewing.value = false
  }
}

const hasCustomConfig = computed(() =>
  !!(hasApiKeyStored.value || form.value.base_url || form.value.model)
)

const presets = [
  {
    name: 'OpenAI',
    icon: '🟢',
    api_key: '',
    base_url: 'https://api.openai.com/v1',
    model: 'gpt-4o-mini',
  },
  {
    name: 'DeepSeek',
    icon: '🔵',
    api_key: '',
    base_url: 'https://api.deepseek.com/v1',
    model: 'deepseek-chat',
  },
  {
    name: '通义千问',
    icon: '🟠',
    api_key: '',
    base_url: 'https://dashscope.aliyuncs.com/compatible-mode/v1',
    model: 'qwen-plus',
  },
  {
    name: 'Ollama (本地)',
    icon: '🦙',
    api_key: 'ollama',
    base_url: 'http://localhost:11434/v1',
    model: 'qwen2.5',
  },
]

async function loadSettings() {
  loading.value = true
  try {
    const res = await getLLMSettings()
    if (res.code === 0) {
      hasApiKeyStored.value = res.data.has_api_key || false
      apiKeyMasked.value = res.data.api_key_masked || ''
      form.value = {
        api_key: '',
        base_url: res.data.base_url || '',
        model: res.data.model || '',
      }
    }
  } catch (e) {
    ElMessage.error('加载设置失败')
  } finally {
    loading.value = false
  }
}

async function handleSave() {
  saving.value = true
  try {
    const res = await updateLLMSettings(form.value)
    if (res.code === 0) {
      hasApiKeyStored.value = res.data.has_api_key || false
      apiKeyMasked.value = res.data.api_key_masked || ''
      form.value = {
        api_key: '',
        base_url: res.data.base_url || '',
        model: res.data.model || '',
      }
      ElMessage.success('配置已保存')
    }
  } catch (e) {
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

function handleReset() {
  form.value = { api_key: '', base_url: '', model: '' }
  // Note: to fully clear stored API key, user must explicitly type a single space and save,
  // or the backend would need a dedicated "clear key" endpoint.
  ElMessage.info('已清空表单，保存后将清除自定义配置。注意：如需清除已存储的 API Key，请在 API Key 输入框中输入一个空格并保存。')
}

function applyPreset(preset: typeof presets[number]) {
  form.value.base_url = preset.base_url
  form.value.model = preset.model
  if (preset.api_key) {
    form.value.api_key = preset.api_key
  }
  ElMessage.success(`已填入 ${preset.name} 配置，请补充 API Key`)
}

onMounted(() => {
  loadSettings()
  loadTtsSettings()
})
</script>

<style scoped>
.settings-page {
  min-height: 100vh;
  background: var(--color-bg);
}
.settings-content {
  max-width: 600px;
  margin: 0 auto;
  padding: 40px 24px;
}
.settings-content h1 {
  font-size: 28px;
  margin-bottom: 32px;
}
.loading-container {
  min-height: 200px;
  text-align: center;
  padding: 60px 0;
  color: var(--color-text-secondary);
}
.settings-section {
  margin-bottom: 32px;
}
.settings-card {
  border-radius: 12px;
}
.card-header {
  display: flex;
  align-items: center;
  gap: 12px;
}
.settings-alert {
  margin-bottom: 24px;
}
.settings-form {
  margin-top: 8px;
}
.key-toggle {
  cursor: pointer;
}
.preset-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.preset-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
  background: #F9FAFB;
  border-radius: 8px;
  cursor: pointer;
  transition: background 0.2s;
}
.preset-item:hover {
  background: #F3F4F6;
}
.preset-name {
  font-size: 14px;
  font-weight: 500;
}
.preset-desc {
  font-size: 12px;
  color: var(--color-text-secondary);
}
.form-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
  line-height: 1.6;
}
.rate-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
}
.rate-row :deep(.el-slider) {
  flex: 1;
  margin-right: 8px;
}
.voice-list {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.voice-tag {
  font-size: 11px;
}
.voice-empty {
  font-size: 13px;
  color: #909399;
}

@media (max-width: 768px) {
  .settings-content {
    padding: 24px 16px;
  }
  .settings-content h1 {
    font-size: 22px;
    margin-bottom: 24px;
  }
}
</style>
