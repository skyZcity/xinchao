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
          <h3>历史会话</h3>
          <el-button text @click="$router.push('/scenes')">
            + 新建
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
            <div class="empty-icon">💬</div>
            <h2>选择一个场景开始学习</h2>
            <p>AI 老师会根据场景扮演角色，陪你练习越南语</p>
          </div>
          <div class="scene-grid">
            <div
              v-for="scene in scenes"
              :key="scene.key"
              class="scene-card"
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
            <span>AI 正在思考...</span>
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
              {{ showVoiceMode ? '关闭语音' : '语音模式' }}
            </el-button>
          </div>
        </div>
      </main>
    </div>

    <!-- Voice mode dialog -->
    <el-dialog
      v-model="showVoiceMode"
      title="语音对话"
      width="400px"
      :close-on-click-modal="false"
    >
      <VoiceChat
        ref="voiceChatRef"
        @transcript="handleVoiceTranscript"
        @speak-end="handleSpeakEnd"
      />
      <div class="voice-history">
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
const showVoiceMode = ref(false)
const voiceChatRef = ref<InstanceType<typeof VoiceChat> | null>(null)
const messagesContainer = ref<HTMLElement | null>(null)
const voiceHistory = ref<Array<{ role: string; text: string }>>([])

const scenes = [
  { key: 'travel', icon: '✈️', name: '旅游', color: '#3B82F6' },
  { key: 'dining', icon: '🍜', name: '点餐', color: '#F97316' },
  { key: 'business', icon: '💼', name: '商务', color: '#6B7280' },
  { key: 'daily', icon: '🏠', name: '日常', color: '#10B981' },
  { key: 'dating', icon: '❤️', name: '恋爱聊天' },
  { key: 'study', icon: '🎓', name: '留学' },
]

function sceneIcon(key: string) {
  const scene = scenes.find(s => s.key === key)
  return scene?.icon || '💬'
}

async function startNewConversation(scene: string) {
  await startConversation(scene)
}

function handleVoiceTranscript(text: string) {
  voiceHistory.value.push({ role: 'user', text })
  sendMessage(text)
}

function handleSpeakEnd() {
  if (messages.value.length > 0) {
    const lastMsg = messages.value[messages.value.length - 1]
    if (lastMsg.role === 'assistant') {
      const content = typeof lastMsg.content === 'string'
        ? lastMsg.content
        : (lastMsg.content as any).vietnamese || ''
      if (content && voiceChatRef.value) {
        voiceHistory.value.push({ role: 'assistant', text: content })
        voiceChatRef.value.speak(content)
      }
    }
  }
}

watch(messages, () => {
  nextTick(() => {
    if (messagesContainer.value) {
      messagesContainer.value.scrollTop = messagesContainer.value.scrollHeight
    }
  })
}, { deep: true })

watch(error, (msg) => {
  if (msg) {
    ElMessage.error(msg)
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
  top: 12px;
  left: 12px;
  z-index: 20;
  background: white;
  border: 1px solid var(--color-border);
  border-radius: 8px;
  padding: 8px 12px;
  cursor: pointer;
  font-size: 18px;
}
.chat-sidebar {
  width: 280px;
  background: white;
  border-right: 1px solid var(--color-border);
  display: flex;
  flex-direction: column;
  flex-shrink: 0;
}
.chat-sidebar__header {
  padding: 16px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  border-bottom: 1px solid var(--color-border);
}
.chat-sidebar__header h3 {
  font-size: 14px;
  font-weight: 500;
  color: var(--color-text-secondary);
}
.conversation-list {
  flex: 1;
  overflow-y: auto;
}
.conversation-item {
  padding: 12px 16px;
  display: flex;
  align-items: center;
  gap: 12px;
  cursor: pointer;
  transition: background 0.2s;
}
.conversation-item:hover,
.conversation-item.active {
  background: #F3F4F6;
}
.conversation-item.active {
  border-left: 3px solid var(--color-primary);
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
  padding: 24px;
  text-align: center;
  color: var(--color-text-secondary);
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
}
.chat-empty {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 24px;
}
.empty-hero {
  text-align: center;
  margin-bottom: 40px;
}
.empty-icon {
  font-size: 64px;
  margin-bottom: 16px;
}
.empty-hero h2 {
  margin-bottom: 8px;
  font-size: 24px;
}
.empty-hero p {
  color: var(--color-text-secondary);
  font-size: 14px;
}
.scene-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 16px;
  max-width: 480px;
  width: 100%;
}
.scene-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 24px 16px;
  background: white;
  border-radius: 16px;
  cursor: pointer;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  box-shadow: 0 1px 3px rgba(0,0,0,0.08);
  border: 2px solid transparent;
}
.scene-card:hover {
  transform: translateY(-6px) scale(1.03);
  box-shadow: 0 12px 32px rgba(0,0,0,0.12);
  border-color: var(--scene-color, #10B981);
}
.scene-card:active {
  transform: translateY(-2px) scale(0.98);
}
.scene-icon {
  font-size: 36px;
  margin-bottom: 10px;
  transition: transform 0.3s;
}
.scene-card:hover .scene-icon {
  transform: scale(1.2) rotate(5deg);
}
.scene-name {
  font-size: 14px;
  font-weight: 600;
  color: #374151;
}
.chat-messages {
  flex: 1;
  overflow-y: auto;
  padding: 24px;
  scroll-behavior: smooth;
}
.loading-indicator {
  display: flex;
  align-items: center;
  gap: 12px;
  color: var(--color-text-secondary);
  padding: 16px;
}
.loading-dots {
  display: flex;
  gap: 4px;
}
.loading-dots span {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--color-text-secondary);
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
  padding: 4px 0 8px;
}
.voice-history {
  max-height: 200px;
  overflow-y: auto;
  margin-top: 16px;
  padding: 12px;
  background: #F9FAFB;
  border-radius: 8px;
}
.voice-msg {
  margin-bottom: 8px;
  font-size: 13px;
}
.voice-msg.user {
  color: var(--color-primary);
}
.voice-msg.assistant {
  color: #3B82F6;
}
.voice-role {
  font-weight: 600;
}

/* Mobile responsive */
@media (max-width: 768px) {
  .sidebar-toggle {
    display: block;
  }
  .chat-sidebar {
    position: absolute;
    left: -280px;
    top: 0;
    bottom: 0;
    z-index: 30;
    transition: left 0.3s;
  }
  .chat-sidebar.sidebar-open {
    left: 0;
  }
  .sidebar-overlay {
    display: block;
    position: absolute;
    inset: 0;
    background: rgba(0,0,0,0.3);
    z-index: 25;
  }
  .chat-messages {
    padding: 16px;
    padding-top: 48px;
  }
  .scene-grid {
    grid-template-columns: repeat(2, 1fr);
  }
  .empty-icon {
    font-size: 48px;
  }
  .empty-hero h2 {
    font-size: 20px;
  }
}
</style>
