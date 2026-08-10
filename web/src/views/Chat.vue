<template>
  <div class="chat-page">
    <AppHeader />
    <div class="chat-layout">
      <!-- Mobile sidebar toggle -->
      <button class="sidebar-toggle" @click="showSidebar = !showSidebar" v-if="currentConversationId">
        <span>☰</span>
      </button>

      <!-- Sidebar -->
      <aside class="chat-sidebar" :class="{ 'sidebar-open': showSidebar }">
        <div class="chat-sidebar__header">
          <h3>{{ t('chat.historyTitle') }}</h3>
          <el-button type="primary" size="small" @click="$router.push('/scenes')" class="new-chat-btn">
            {{ t('chat.newChat') }}
          </el-button>
        </div>
        <div class="conversation-list">
          <div
            v-for="conv in conversations"
            :key="conv.id"
            class="conversation-item"
            :class="{ active: conv.id === currentConversationId }"
            @click="selectConversation(conv.id); showSidebar = false"
          >
            <span class="conv-scene">{{ sceneIcon(conv.scene) }}</span>
            <span class="conv-title">{{ conv.title || '新对话' }}</span>
          </div>
          <div v-if="conversations.length === 0" class="conv-empty">
            {{ t('chat.noHistory') }}
          </div>
        </div>
      </aside>

      <!-- Sidebar overlay for mobile -->
      <div
        v-if="showSidebar"
        class="sidebar-overlay"
        @click="showSidebar = false"
      ></div>

      <!-- Main chat area -->
      <main class="chat-main">
        <!-- New conversation prompt -->
        <div v-if="!currentConversationId" class="chat-empty">
          <div class="empty-hero">
            <h2>{{ t('chat.emptyTitle') }}</h2>
            <p>{{ t('chat.emptyDesc') }}</p>
          </div>
          <div class="scene-grid">
            <div
              v-for="scene in scenes"
              :key="scene.key"
              class="scene-card hover-card"
              @click="startNewConversation(scene.key)"
            >
              <span class="scene-icon">{{ scene.icon }}</span>
              <span class="scene-name">{{ scene.name }}</span>
            </div>
          </div>
        </div>

        <!-- Message list — new messages fade in -->
        <div v-else class="chat-messages" ref="messagesContainer">
          <transition-group name="list-stagger">
          <MessageCard
            v-for="(msg, idx) in messages"
            :key="idx"
            :role="msg.role"
            :content="msg.content"
            :streaming="msg.streaming"
            :streaming-text="msg.streaming ? streamingText : ''"
            @play="handlePlayAudio"
            @save="handleSaveVocabulary"
          />
          </transition-group>
          <div v-if="loading" class="loading-indicator">
            <div class="loading-dots">
              <span></span><span></span><span></span>
            </div>
            <span>{{ t('chat.loading') }}</span>
          </div>
        </div>

        <!-- Input area -->
        <div v-if="currentConversationId" class="chat-input-area">
          <ChatInput
            :loading="loading"
            @send="sendMessage"
          />
          <div class="input-hints">
            <el-button
              size="small"
              text
              @click="showVoiceMode = !showVoiceMode"
              :type="showVoiceMode ? 'primary' : 'default'"
            >
              {{ showVoiceMode ? t('chat.voiceModeOn') : t('chat.voiceModeOff') }}
            </el-button>
          </div>
        </div>
      </main>
    </div>

    <!-- Voice mode dialog -->
    <el-dialog
      v-model="showVoiceMode"
      :title="t('chat.newDialog')"
      width="420px"
      :close-on-click-modal="false"
    >
      <VoiceChat
        @transcript="handleVoiceTranscript"
        @speak-end="handleSpeakEnd"
      />
      <div class="voice-history" v-if="voiceHistory.length">
        <div v-for="(item, idx) in voiceHistory" :key="idx" :class="['voice-msg', item.role]">
          <span class="voice-role">{{ item.role === 'user' ? '你' : 'AI' }}：</span>
          <span class="voice-text">{{ item.text }}</span>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, nextTick } from 'vue'
import { ElMessage } from 'element-plus'
import AppHeader from '@/components/AppHeader.vue'
import MessageCard from '@/components/MessageCard.vue'
import ChatInput from '@/components/ChatInput.vue'
import VoiceChat from '@/components/VoiceChat.vue'
import { useChat } from '@/hooks/useChat'
import { t } from '@/i18n/ui'

const {
  messages,
  loading,
  error,
  currentConversationId,
  conversations,
  streamingText,
  startConversation,
  sendMessage,
  handleSaveVocabulary,
  handlePlayAudio,
  selectConversation,
} = useChat()

const showSidebar = ref(false)
const messagesContainer = ref<HTMLElement | null>(null)
const showVoiceMode = ref(false)
const voiceHistory = ref<Array<{ role: 'user' | 'assistant'; text: string }>>([])

import { scenes as allScenes } from '@/data/scenes'
const scenes = allScenes.slice(0, 9)

function sceneIcon(sceneKey?: string): string {
  const found = allScenes.find((s) => s.key === sceneKey)
  return found?.icon || '💬'
}

function startNewConversation(sceneKey: string) {
  startConversation(sceneKey)
}

function scrollToBottom() {
  nextTick(() => {
    if (messagesContainer.value) {
      messagesContainer.value.scrollTop = messagesContainer.value.scrollHeight
    }
  })
}

watch(messages, () => scrollToBottom(), { deep: true })
watch(streamingText, () => scrollToBottom())

function handleVoiceTranscript(text: string) {
  voiceHistory.value.push({ role: 'user', text })
  sendMessage(text)
}

function handleSpeakEnd() {
  // Option to auto restart recording
}

watch(error, (err) => {
  if (err) {
    ElMessage.error(err)
  }
})
</script>

<style scoped>
.chat-page {
  height: 100vh;
  display: flex;
  flex-direction: column;
  background: var(--color-bg);
}
.chat-layout {
  flex: 1;
  display: flex;
  overflow: hidden;
  position: relative;
}
.sidebar-toggle {
  display: none;
  position: absolute;
  top: 14px;
  left: 14px;
  z-index: 20;
  background: white;
  border: 1px solid var(--color-border);
  border-radius: 8px;
  padding: 6px 12px;
  cursor: pointer;
  font-size: 16px;
}
.chat-sidebar {
  width: 270px;
  background: white;
  border-right: 1px solid var(--color-border);
  display: flex;
  flex-direction: column;
  flex-shrink: 0;
}
.chat-sidebar__header {
  padding: 16px 20px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  border-bottom: 1px solid #F1F5F9;
}
.chat-sidebar__header h3 {
  font-size: 14px;
  font-weight: 700;
  color: #0F172A;
}
.new-chat-btn {
  border-radius: 8px !important;
}
.conversation-list {
  flex: 1;
  overflow-y: auto;
  padding: 8px;
}
.conversation-item {
  padding: 10px 14px;
  margin-bottom: 4px;
  display: flex;
  align-items: center;
  gap: 10px;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.15s ease;
  color: #475569;
}
.conversation-item:hover {
  background: #F1F5F9;
  color: #0F172A;
}
.conversation-item.active {
  background: #FFF7ED;
  color: #EA580C;
  font-weight: 600;
}
.conv-scene {
  font-size: 18px;
}
.conv-title {
  font-size: 13px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  flex: 1;
}
.conv-empty {
  padding: 32px 16px;
  text-align: center;
  color: #94A3B8;
  font-size: 13px;
}
.sidebar-overlay {
  display: none;
}
.chat-main {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background: var(--color-bg);
}
.chat-empty {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40px 24px;
}
.empty-hero {
  text-align: center;
  margin-bottom: 36px;
}
.empty-hero h2 {
  margin-bottom: 8px;
  font-size: 24px;
  font-weight: 800;
  color: #0F172A;
}
.empty-hero p {
  color: #64748B;
  font-size: 14px;
}
.scene-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 14px;
  max-width: 560px;
  width: 100%;
}
.scene-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 20px 14px;
  background: white;
  border-radius: 12px;
  cursor: pointer;
  border: 1px solid var(--color-border);
  animation: cardEntrance 0.35s ease both;
}
.scene-card:nth-child(1) { animation-delay: 0ms; }
.scene-card:nth-child(2) { animation-delay: 60ms; }
.scene-card:nth-child(3) { animation-delay: 120ms; }
.scene-card:nth-child(4) { animation-delay: 180ms; }
.scene-card:nth-child(5) { animation-delay: 240ms; }
.scene-card:nth-child(6) { animation-delay: 300ms; }

@keyframes cardEntrance {
  from { opacity: 0; transform: translateY(10px); }
  to   { opacity: 1; transform: translateY(0); }
}
.scene-icon {
  font-size: 32px;
  margin-bottom: 8px;
}
.scene-name {
  font-size: 13px;
  font-weight: 600;
  color: #1E293B;
}
.chat-messages {
  flex: 1;
  overflow-y: auto;
  padding: 32px 12% 24px;
  scroll-behavior: smooth;
}
/* New messages fade in smoothly */
.chat-messages .list-stagger-enter-active {
  animation: msgEntrance 0.3s ease both;
}
@keyframes msgEntrance {
  from { opacity: 0; transform: translateY(10px); }
  to   { opacity: 1; transform: translateY(0); }
}
.loading-indicator {
  display: flex;
  align-items: center;
  gap: 10px;
  color: #64748B;
  padding: 12px 16px;
  font-size: 13px;
  background: white;
  border: 1px solid var(--color-border);
  border-radius: 10px;
  display: inline-flex;
  margin-top: 8px;
}
.loading-dots {
  display: flex;
  gap: 4px;
}
.loading-dots span {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #F97316;
  animation: dot-bounce 1.4s infinite ease-in-out both;
}
.loading-dots span:nth-child(1) { animation-delay: -0.32s; }
.loading-dots span:nth-child(2) { animation-delay: -0.16s; }
@keyframes dot-bounce {
  0%, 80%, 100% { transform: scale(0); }
  40% { transform: scale(1); }
}
.chat-input-area {
  border-top: 1px solid var(--color-border);
  background: white;
}
.input-hints {
  display: flex;
  justify-content: center;
  padding: 4px 0 10px;
}
.voice-history {
  max-height: 200px;
  overflow-y: auto;
  margin-top: 16px;
  padding: 14px;
  background: #F8FAFC;
  border-radius: 10px;
  border: 1px solid var(--color-border);
}
.voice-msg {
  margin-bottom: 8px;
  font-size: 13px;
  line-height: 1.5;
}
.voice-msg.user {
  color: #EA580C;
}
.voice-msg.assistant {
  color: #4F46E5;
}
.voice-role {
  font-weight: 600;
}

@media (max-width: 768px) {
  .sidebar-toggle {
    display: block;
  }
  .chat-sidebar {
    position: absolute;
    left: -270px;
    top: 0;
    bottom: 0;
    z-index: 30;
    transition: left 0.25s ease;
  }
  .chat-sidebar.sidebar-open {
    left: 0;
    box-shadow: 8px 0 24px rgba(0,0,0,0.1);
  }
  .sidebar-overlay {
    display: block;
    position: absolute;
    inset: 0;
    background: rgba(15, 23, 42, 0.4);
    z-index: 25;
  }
  .chat-messages {
    padding: 16px;
    padding-top: 56px;
  }
  .scene-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}
</style>
