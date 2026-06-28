import { ref, nextTick, onMounted, onUnmounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { io, Socket } from 'socket.io-client'
import {
  createConversation,
  sendMessage as apiSendMessage,
  getConversation,
  listConversations,
  type AIMessage,
  type Conversation,
} from '@/api/chat'
import { saveVocabulary } from '@/api/vocabulary'
import { useUserStore } from '@/stores/user'

export function useChat() {
  const route = useRoute()
  const router = useRouter()
  const userStore = useUserStore()

  const messages = ref<Array<{ role: 'user' | 'assistant'; content: string | AIMessage; streaming?: boolean }>>([])
  const loading = ref(false)
  const error = ref<string | null>(null)
  const currentConversationId = ref<number | null>(null)
  const conversations = ref<Conversation[]>([])
  const streamingText = ref('')

  let socket: Socket | null = null

  function connectSocket() {
    if (socket?.connected) return
    const token = userStore.token
    if (!token) return

    socket = io({
      path: '/ws/chat',
      query: { token },
      transports: ['websocket'],
    })

    socket.on('chat:token', (data: { content: string }) => {
      streamingText.value += data.content
      nextTick(() => scrollToBottom())
    })

    socket.on('chat:done', (data: AIMessage) => {
      streamingText.value = ''
      // Replace the streaming placeholder with the final message
      const lastIdx = messages.value.length - 1
      if (lastIdx >= 0 && messages.value[lastIdx].streaming) {
        messages.value[lastIdx] = { role: 'assistant', content: data, streaming: false }
      }
      nextTick(() => scrollToBottom())
    })

    socket.on('chat:error', (data: { message: string }) => {
      streamingText.value = ''
      // Remove the streaming placeholder
      const lastIdx = messages.value.length - 1
      if (lastIdx >= 0 && messages.value[lastIdx].streaming) {
        messages.value.pop()
      }
      if (data.message?.includes('limit') || data.message?.includes('上限')) {
        error.value = '今日消息已达上限，升级 Pro 解锁无限对话'
        ElMessage.warning('今日消息已达上限，升级 Pro 解锁无限对话')
      } else {
        error.value = data.message || 'AI 回复失败'
      }
    })

    socket.on('connect_error', () => {
      // Will fall back to HTTP
    })
  }

  async function loadMessages(id: number) {
    loading.value = true
    error.value = null
    try {
      const res = await getConversation(id)
      if (res.code === 0) {
        currentConversationId.value = res.data.id
        messages.value = res.data.messages.map(m => {
          if (m.role === 'assistant') {
            try {
              return { role: 'assistant' as const, content: JSON.parse(m.content) as AIMessage, streaming: false }
            } catch {
              return { role: 'assistant' as const, content: m.content as unknown as AIMessage, streaming: false }
            }
          }
          return { role: m.role as 'user', content: m.content, streaming: false }
        })
        nextTick(() => scrollToBottom())
      }
    } catch (e: any) {
      error.value = e.response?.data?.message || '加载消息失败'
    } finally {
      loading.value = false
    }
  }

  async function loadConversations() {
    try {
      const res = await listConversations(20)
      if (res.code === 0) {
        conversations.value = res.data
      }
    } catch {
      // ignore
    }
  }

  async function startConversation(scene: string) {
    loading.value = true
    try {
      const res = await createConversation(scene)
      if (res.code === 0) {
        currentConversationId.value = res.data.id
        messages.value = []
        router.push({ name: 'Chat', params: { id: res.data.id } })
        await loadConversations()
      }
    } catch (e: any) {
      error.value = e.response?.data?.message || '创建会话失败'
    } finally {
      loading.value = false
    }
  }

  async function sendMessage(text: string) {
    if (!currentConversationId.value || !text.trim()) return

    messages.value.push({ role: 'user', content: text, streaming: false })
    loading.value = true

    // Try Socket.IO first
    if (socket?.connected) {
      streamingText.value = ''
      messages.value.push({ role: 'assistant', content: '' as any, streaming: true })
      socket.emit('chat:message', JSON.stringify({
        conversation_id: currentConversationId.value,
        message: text,
      }))
      loading.value = false
      return
    }

    // Fallback to HTTP
    try {
      const res = await apiSendMessage(currentConversationId.value!, text)
      if (res.code === 0) {
        messages.value.push({ role: 'assistant', content: res.data, streaming: false })
        nextTick(() => scrollToBottom())
      }
    } catch (e: any) {
      if (e.response?.status === 403) {
        error.value = '今日消息已达上限，升级 Pro 解锁无限对话'
        ElMessage.warning('今日消息已达上限，升级 Pro 解锁无限对话')
      } else {
        error.value = e.response?.data?.message || '发送消息失败'
      }
      messages.value.pop()
    } finally {
      loading.value = false
    }
  }

  async function handleSaveVocabulary(item: AIMessage) {
    try {
      const res = await saveVocabulary(item)
      if (res.code === 0) {
        ElMessage.success('已收藏到生词本')
      }
    } catch {
      ElMessage.error('收藏失败')
    }
  }

  function handlePlayAudio(text: string) {
    const utterance = new SpeechSynthesisUtterance(text)
    utterance.lang = 'vi-VN'
    utterance.rate = 0.8
    speechSynthesis.speak(utterance)
  }

  function scrollToBottom() {
    const container = document.querySelector('.chat-messages')
    if (container) {
      container.scrollTop = container.scrollHeight
    }
  }

  function selectConversation(id: number) {
    if (id === currentConversationId.value) return
    router.push({ name: 'Chat', params: { id } })
  }

  // React to route param changes (sidebar click, browser back/forward)
  watch(
    () => route.params.id,
    (newId) => {
      if (!newId || newId === 'new') {
        currentConversationId.value = null
        messages.value = []
        return
      }
      const id = parseInt(newId as string, 10)
      if (!isNaN(id) && id !== currentConversationId.value) {
        loadMessages(id)
      }
    },
    { immediate: true }
  )

  onMounted(() => {
    connectSocket()
    loadConversations()
  })

  onUnmounted(() => {
    if (socket) {
      socket.disconnect()
      socket = null
    }
  })

  return {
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
    loadMessages,
  }
}
