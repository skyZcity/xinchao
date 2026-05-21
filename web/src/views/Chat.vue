<template>
  <div class="chat-page">
    <AppHeader />
    <div class="chat-layout">
      <!-- Sidebar -->
      <aside class="chat-sidebar">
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
            @click="selectConversation(conv.id)"
          >
            <span class="conv-scene">{{ sceneIcon(conv.scene) }}</span>
            <span class="conv-title">{{ conv.title || '新对话' }}</span>
          </div>
        </div>
      </aside>

      <!-- Main chat area -->
      <main class="chat-main">
        <!-- New conversation prompt -->
        <div v-if="!currentConversationId" class="chat-empty">
          <h2>选择一个场景开始学习</h2>
          <div class="scene-grid">
            <div
              v-for="scene in scenes"
              :key="scene.key"
              class="scene-card"
              @click="startNewConversation(scene.key)"
            >
              <span class="scene-icon">{{ scene.icon }}</span>
              <span class="scene-name">{{ scene.name }}</span>
            </div>
          </div>
        </div>

        <!-- Message list -->
        <div v-else class="chat-messages" ref="messagesRef">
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
            <el-icon class="is-loading"><Loading /></el-icon>
            <span>AI 正在思考...</span>
          </div>
        </div>

        <!-- Input area -->
        <ChatInput
          v-if="currentConversationId"
          :loading="loading"
          @send="sendMessage"
        />
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AppHeader from '@/components/AppHeader.vue'
import MessageCard from '@/components/MessageCard.vue'
import ChatInput from '@/components/ChatInput.vue'
import { useChat } from '@/hooks/useChat'

const route = useRoute()
const router = useRouter()
const conversationId = route.params.id as string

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
  loadConversations,
  selectConversation,
} = useChat(conversationId)

const messagesRef = ref<HTMLElement | null>(null)

const scenes = [
  { key: 'travel', icon: '✈️', name: '旅游' },
  { key: 'dining', icon: '🍜', name: '点餐' },
  { key: 'business', icon: '💼', name: '商务' },
  { key: 'daily', icon: '🏠', name: '日常' },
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

watch(error, (msg) => {
  if (msg) {
    console.error(msg)
  }
})

watch(
  () => route.params.id,
  (newId) => {
    if (newId && newId !== 'new') {
      const id = parseInt(newId as string, 10)
      if (!isNaN(id)) {
        loadConversations()
      }
    }
  }
)

onMounted(() => {
  loadConversations()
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
}
.chat-sidebar {
  width: 280px;
  background: white;
  border-right: 1px solid var(--color-border);
  display: flex;
  flex-direction: column;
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
.chat-empty h2 {
  margin-bottom: 32px;
  font-size: 20px;
  color: var(--color-text-secondary);
}
.scene-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 16px;
  max-width: 400px;
}
.scene-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 20px;
  background: white;
  border-radius: 12px;
  cursor: pointer;
  transition: transform 0.2s, box-shadow 0.2s;
  box-shadow: 0 1px 3px rgba(0,0,0,0.08);
}
.scene-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 4px 12px rgba(0,0,0,0.12);
}
.scene-icon {
  font-size: 32px;
  margin-bottom: 8px;
}
.scene-name {
  font-size: 14px;
}
.chat-messages {
  flex: 1;
  overflow-y: auto;
  padding: 24px;
}
.loading-indicator {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--color-text-secondary);
  padding: 16px;
}

/* Mobile responsive */
@media (max-width: 768px) {
  .chat-sidebar {
    display: none;
  }
  .chat-messages {
    padding: 16px;
  }
  .scene-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}
</style>