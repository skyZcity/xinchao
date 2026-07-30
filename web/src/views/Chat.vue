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
          <h3>💬 历史会话</h3>
          <el-button type="primary" size="small" @click="$router.push('/scenes')" class="new-chat-btn">
            + 新建对话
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
            暂无历史会话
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
            <div class="empty-icon-wrap">
              <span class="empty-icon">💬</span>
            </div>
            <h2>选择场景开始对话</h2>
            <p>AI 导师将根据您选择的场景角色，提供沉浸式陪伴练习</p>
          </div>
          <div class="scene-grid">
            <div
              v-for="scene in scenes"
              :key="scene.key"
              class="scene-card hover-lift"
              :style="{ '--scene-color': scene.color }"
              @click="startNewConversation(scene.key)"
            >
              <span class="scene-icon">{{ scene.icon }}</span>
              <span class="scene-name">{{ scene.name }}</span>
            </div>
          </div>
        </div>

        <!-- Message list -->
        <div v-else class="chat-messages" ref="messagesContainer">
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
          <div v-if="loading" class="loading-indicator">
            <div class="loading-dots">
              <span></span><span></span><span></span>
            </div>
            <span>AI 导师正在思考与生成表达...</span>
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
              round
              @click="showVoiceMode = !showVoiceMode"
              :type="showVoiceMode ? 'primary' : 'default'"
              class="voice-toggle-btn"
            >
              🎤 {{ showVoiceMode ? '关闭实时语音' : '开启实时语音模式' }}
            </el-button>
          </div>
        </div>
      </main>
    </div>

    <!-- Voice mode dialog -->
    <el-dialog
      v-model="showVoiceMode"
      title="🎙️ 实时语音连麦"
      width="440px"
      :close-on-click-modal="false"
      class="voice-dialog"
    >
      <VoiceChat
        ref="voiceChatRef"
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
const voiceChatRef = ref<InstanceType<typeof VoiceChat> | null>(null)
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
  background: #FAF8F5;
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
  border: 1px solid #EFE7E1;
  border-radius: 10px;
  padding: 8px 14px;
  cursor: pointer;
  font-size: 18px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.08);
}
.chat-sidebar {
  width: 290px;
  background: white;
  border-right: 1px solid #EFE7E1;
  display: flex;
  flex-direction: column;
  flex-shrink: 0;
}
.chat-sidebar__header {
  padding: 20px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  border-bottom: 1px solid #F7F2EC;
}
.chat-sidebar__header h3 {
  font-size: 15px;
  font-weight: 700;
  color: #1E1915;
}
.new-chat-btn {
  border-radius: 9999px !important;
}
.conversation-list {
  flex: 1;
  overflow-y: auto;
  padding: 12px 8px;
}
.conversation-item {
  padding: 12px 16px;
  margin-bottom: 6px;
  display: flex;
  align-items: center;
  gap: 12px;
  border-radius: 14px;
  cursor: pointer;
  transition: all 0.2s ease;
  color: #574F4A;
}
.conversation-item:hover {
  background: #FFF5F0;
  color: #1E1915;
}
.conversation-item.active {
  background: rgba(255, 107, 0, 0.1);
  color: #E65B00;
  font-weight: 600;
}
.conv-scene {
  font-size: 20px;
}
.conv-title {
  font-size: 14px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  flex: 1;
}
.conv-empty {
  padding: 32px 16px;
  text-align: center;
  color: #9E948D;
  font-size: 14px;
}
.sidebar-overlay {
  display: none;
}
.chat-main {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background: #FAF8F5;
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
  margin-bottom: 44px;
}
.empty-icon-wrap {
  width: 80px;
  height: 80px;
  border-radius: 24px;
  background: linear-gradient(135deg, rgba(255, 107, 0, 0.15), rgba(245, 158, 11, 0.15));
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0 auto 20px;
}
.empty-icon {
  font-size: 40px;
}
.empty-hero h2 {
  margin-bottom: 10px;
  font-size: 26px;
  font-weight: 800;
  color: #1E1915;
}
.empty-hero p {
  color: #574F4A;
  font-size: 15px;
}
.scene-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 16px;
  max-width: 580px;
  width: 100%;
}
.scene-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 24px 16px;
  background: white;
  border-radius: 18px;
  cursor: pointer;
  transition: all 0.25s ease;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.04);
  border: 1px solid #EFE7E1;
}
.scene-card:hover {
  transform: translateY(-6px);
  box-shadow: 0 12px 28px rgba(255, 107, 0, 0.12);
  border-color: var(--scene-color, #FF6B00);
}
.scene-icon {
  font-size: 38px;
  margin-bottom: 10px;
  transition: transform 0.3s;
}
.scene-card:hover .scene-icon {
  transform: scale(1.15) rotate(4deg);
}
.scene-name {
  font-size: 14px;
  font-weight: 700;
  color: #1E1915;
}
.chat-messages {
  flex: 1;
  overflow-y: auto;
  padding: 32px 10% 24px;
  scroll-behavior: smooth;
}
.loading-indicator {
  display: flex;
  align-items: center;
  gap: 12px;
  color: #574F4A;
  padding: 16px 20px;
  font-size: 14px;
  background: white;
  border-radius: 16px;
  display: inline-flex;
  margin-top: 12px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
}
.loading-dots {
  display: flex;
  gap: 4px;
}
.loading-dots span {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #FF6B00;
  animation: dot-bounce 1.4s infinite ease-in-out both;
}
.loading-dots span:nth-child(1) { animation-delay: -0.32s; }
.loading-dots span:nth-child(2) { animation-delay: -0.16s; }
@keyframes dot-bounce {
  0%, 80%, 100% { transform: scale(0); }
  40% { transform: scale(1); }
}
.chat-input-area {
  border-top: 1px solid #EFE7E1;
  background: white;
}
.input-hints {
  display: flex;
  justify-content: center;
  padding: 6px 0 12px;
  background: rgba(255, 255, 255, 0.85);
}
.voice-toggle-btn {
  font-weight: 600 !important;
}
.voice-history {
  max-height: 220px;
  overflow-y: auto;
  margin-top: 16px;
  padding: 16px;
  background: #FAF8F5;
  border-radius: 14px;
  border: 1px solid #EFE7E1;
}
.voice-msg {
  margin-bottom: 10px;
  font-size: 14px;
  line-height: 1.5;
}
.voice-msg.user {
  color: #E65B00;
}
.voice-msg.assistant {
  color: #FF3D00;
}
.voice-role {
  font-weight: 700;
}

@media (max-width: 768px) {
  .sidebar-toggle {
    display: block;
  }
  .chat-sidebar {
    position: absolute;
    left: -290px;
    top: 0;
    bottom: 0;
    z-index: 30;
    transition: left 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  }
  .chat-sidebar.sidebar-open {
    left: 0;
    box-shadow: 10px 0 30px rgba(0,0,0,0.15);
  }
  .sidebar-overlay {
    display: block;
    position: absolute;
    inset: 0;
    background: rgba(30, 25, 21, 0.4);
    backdrop-filter: blur(4px);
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
