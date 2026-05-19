import { ref, nextTick, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  createConversation,
  sendMessage as apiSendMessage,
  getConversation,
  listConversations,
  type AIMessage,
  type Conversation,
} from '@/api/chat'
import { saveVocabulary } from '@/api/vocabulary'

export function useChat(initialId: string) {
  const route = useRoute()
  const router = useRouter()

  const messages = ref<Array<{ role: 'user' | 'assistant'; content: string | AIMessage }>>([])
  const loading = ref(false)
  const error = ref<string | null>(null)
  const currentConversationId = ref<number | null>(null)
  const conversations = ref<Conversation[]>([])

  async function init() {
    if (initialId === 'new') {
      return
    }

    const id = parseInt(initialId, 10)
    if (!isNaN(id)) {
      currentConversationId.value = id
      await loadMessages(id)
    }
    await loadConversations()
  }

  async function loadMessages(id: number) {
    loading.value = true
    try {
      const res = await getConversation(id)
      if (res.code === 0) {
        currentConversationId.value = res.data.id
        messages.value = res.data.messages.map(m => {
          if (m.role === 'assistant') {
            try {
              return { role: 'assistant', content: JSON.parse(m.content) as AIMessage }
            } catch {
              return { role: 'assistant', content: m.content as unknown as AIMessage }
            }
          }
          return { role: m.role as 'user', content: m.content }
        })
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

    messages.value.push({ role: 'user', content: text })
    loading.value = true

    try {
      const res = await apiSendMessage(currentConversationId.value!, text)
      if (res.code === 0) {
        messages.value.push({ role: 'assistant', content: res.data })
        nextTick(() => {
          scrollToBottom()
        })
      }
    } catch (e: any) {
      error.value = e.response?.data?.message || '发送消息失败'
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
    router.push({ name: 'Chat', params: { id } })
  }

  onMounted(() => {
    init()
  })

  return {
    messages,
    loading,
    error,
    currentConversationId,
    conversations,
    startConversation,
    sendMessage,
    handleSaveVocabulary,
    handlePlayAudio,
    loadConversations,
    selectConversation,
    loadMessages,
  }
}