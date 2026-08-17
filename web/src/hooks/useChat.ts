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
import { playAudio } from '@/utils/audio'

// Minimum interval between scroll-to-bottom calls during streaming. Tokens
// arrive many times per second; throttling avoids queuing hundreds of
// nextTick callbacks and layout reads while the user is watching the text
// appear. Non-streaming scrolls (message loaded, send complete) are exempt.
const SCROLL_THROTTLE_MS = 200

export function useChat() {
  const route = useRoute()
  const router = useRouter()
  const userStore = useUserStore()

  const messages = ref<Array<{ role: 'user' | 'assistant'; content: string | AIMessage; streaming?: boolean; _key: number }>>([])
  const loading = ref(false)
  const error = ref<string | null>(null)
  const currentConversationId = ref<number | null>(null)
  const conversations = ref<Conversation[]>([])
  const streamingText = ref('')
  // Per-conversation log of voice transcripts, cleared whenever the active
  // conversation changes so transcripts don't bleed across conversations.
  const voiceHistory = ref<Array<{ role: 'user' | 'assistant'; text: string }>>([])
  // Monotonic key generator so each message has a stable identity independent
  // of its array index — required for correct transition-group behaviour.
  let nextKey = 0
  const mk = () => ++nextKey

  let socket: Socket | null = null

  // Throttle state for scrollToBottom during streaming token arrival.
  let lastScrollTime = 0
  let scrollPending = false

  // AbortController for in-flight loadMessages requests so navigation away
  // from the chat page cancels the pending fetch instead of mutating state
  // on an unmounted component.
  let loadAbort: AbortController | null = null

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
      // Throttle scroll during streaming: only request a scroll if enough
      // time has passed since the last one, avoiding hundreds of microtasks
      // and layout reads while tokens arrive rapidly.
      const now = Date.now()
      if (now - lastScrollTime >= SCROLL_THROTTLE_MS) {
        lastScrollTime = now
        nextTick(() => scrollToBottom())
      } else if (!scrollPending) {
        scrollPending = true
        setTimeout(() => {
          scrollPending = false
          lastScrollTime = Date.now()
          nextTick(() => scrollToBottom())
        }, SCROLL_THROTTLE_MS)
      }
    })

    socket.on('chat:done', (data: AIMessage) => {
      streamingText.value = ''
      // Replace the streaming placeholder with the final message, preserving
      // its key so the DOM element is updated in place rather than recreated.
      const lastIdx = messages.value.length - 1
      if (lastIdx >= 0 && messages.value[lastIdx].streaming) {
        const key = messages.value[lastIdx]._key
        messages.value[lastIdx] = { role: 'assistant' as const, content: data, streaming: false, _key: key }
      }
      // Streaming finished — reset throttle so the final scroll happens
      // immediately rather than being delayed by the token-throttle window.
      lastScrollTime = 0
      scrollPending = false
      nextTick(() => scrollToBottom())
    })

    socket.on('chat:error', (data: { message: string }) => {
      streamingText.value = ''
      // Remove the streaming placeholder
      const lastIdx = messages.value.length - 1
      if (lastIdx >= 0 && messages.value[lastIdx].streaming) {
        messages.value.pop()
      }
      // Set error.value and let the centralized watcher display the toast —
      // calling ElMessage here as well would produce a duplicate notification.
      if (data.message?.includes('limit') || data.message?.includes('上限')) {
        error.value = 'LIMIT:' + '今日消息已达上限，升级 Pro 解锁无限对话'
      } else {
        error.value = data.message || 'AI 回复失败'
      }
    })

    socket.on('connect_error', () => {
      console.warn('Socket.IO connection failed, falling back to HTTP')
    })
  }

  async function loadMessages(id: number) {
    // Cancel any in-flight loadMessages request from a previous conversation
    // so its response doesn't clobber state after we've already moved on.
    if (loadAbort) loadAbort.abort()
    loadAbort = new AbortController()
    const signal = loadAbort.signal

    loading.value = true
    error.value = null
    try {
      const res = await getConversation(id, { signal })
      if (res.code === 0 && !signal.aborted) {
        currentConversationId.value = res.data.id
        messages.value = res.data.messages.map(m => {
          if (m.role === 'assistant') {
            try {
              return { role: 'assistant' as const, content: JSON.parse(m.content) as AIMessage, streaming: false, _key: mk() }
            } catch {
              return { role: 'assistant' as const, content: m.content as unknown as AIMessage, streaming: false, _key: mk() }
            }
          }
          return { role: m.role as 'user', content: m.content, streaming: false, _key: mk() }
        })
        nextTick(() => scrollToBottom())
      }
    } catch (e: any) {
      if (e.name === 'AbortError') return // navigation cancelled the request — no-op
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
        voiceHistory.value = []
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

    messages.value.push({ role: 'user', content: text, streaming: false, _key: mk() })
    loading.value = true

    // Try Socket.IO first
    if (socket?.connected) {
      streamingText.value = ''
      messages.value.push({ role: 'assistant' as const, content: '' as unknown as AIMessage, streaming: true, _key: mk() })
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
        messages.value.push({ role: 'assistant' as const, content: res.data, streaming: false, _key: mk() })
        nextTick(() => scrollToBottom())
      }
    } catch (e: any) {
      if (e.response?.status === 403) {
        error.value = 'LIMIT:' + '今日消息已达上限，升级 Pro 解锁无限对话'
      } else {
        error.value = e.response?.data?.message || '发送消息失败'
      }
      // Keep the user's own message visible on send failure — consistent with
      // the Socket.IO path, which only removes the streaming placeholder, not
      // the user message, when an error arrives.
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
    playAudio(text, 'vi')
  }

  const messagesContainer = ref<HTMLElement | null>(null)

  function scrollToBottom() {
    const el = messagesContainer.value
    if (!el) return
    // requestAnimationFrame defers past the current paint cycle so the DOM
    // has finished laying out the newly appended message before we scroll.
    requestAnimationFrame(() => {
      el.scrollTop = el.scrollHeight
    })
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
        voiceHistory.value = []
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
    // Cancel any in-flight conversation fetch so it doesn't resolve on an
    // unmounted component.
    if (loadAbort) loadAbort.abort()
  })

  return {
    messages,
    loading,
    error,
    currentConversationId,
    conversations,
    streamingText,
    voiceHistory,
    messagesContainer,
    startConversation,
    sendMessage,
    handleSaveVocabulary,
    handlePlayAudio,
    loadConversations,
    selectConversation,
    loadMessages,
  }
}
