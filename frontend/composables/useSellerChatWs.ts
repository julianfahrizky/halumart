import type {
  SellerChatMessage,
  SellerChatReadPayload,
  SellerChatRoomItem,
  SellerChatWsEvent,
} from '~/types/api'

type MessageListener = (msg: SellerChatMessage) => void
type ReadListener = (payload: SellerChatReadPayload) => void

let socket: WebSocket | null = null
let reconnectTimer: ReturnType<typeof setTimeout> | null = null
let reconnectAttempt = 0
let manuallyClosed = false

const connected = ref(false)
const unreadCount = ref(0)
const rooms = ref<SellerChatRoomItem[]>([])

const messageListeners = new Set<MessageListener>()
const readListeners = new Set<ReadListener>()

function buildWsUrl(apiBase: string, token: string): string {
  if (apiBase.startsWith('http://') || apiBase.startsWith('https://')) {
    const wsBase = apiBase.replace(/^http/, 'ws').replace(/\/$/, '')
    return `${wsBase}/ws?token=${encodeURIComponent(token)}`
  }
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  const normalizedBase = apiBase.startsWith('/') ? apiBase.replace(/\/$/, '') : `/${apiBase.replace(/\/$/, '')}`
  return `${protocol}//${window.location.host}${normalizedBase}/ws?token=${encodeURIComponent(token)}`
}

function recalcUnread() {
  unreadCount.value = rooms.value.reduce((sum, r) => sum + (r.unread_count || 0), 0)
}

export function useSellerChatWs() {
  const config = useRuntimeConfig()
  const authStore = useAuthStore()
  const { request } = useApi()

  async function refreshRooms() {
    if (!authStore.isAuthenticated) {
      rooms.value = []
      unreadCount.value = 0
      return
    }
    try {
      const res = await request<SellerChatRoomItem[]>('/seller/chats')
      rooms.value = res.data || []
      recalcUnread()
    } catch {
      // User mungkin belum memiliki toko
    }
  }

  function scheduleReconnect() {
    if (manuallyClosed || !import.meta.client || !authStore.accessToken) return
    if (reconnectTimer) clearTimeout(reconnectTimer)

    const delayMs = Math.min(1000 * Math.pow(2, reconnectAttempt), 15000)
    reconnectAttempt += 1
    reconnectTimer = setTimeout(() => {
      connect()
    }, delayMs)
  }

  function connect() {
    if (!import.meta.client || !authStore.accessToken) return
    if (socket && (socket.readyState === WebSocket.OPEN || socket.readyState === WebSocket.CONNECTING)) {
      return
    }

    manuallyClosed = false
    const url = buildWsUrl(config.public.apiBase || '/api/v1', authStore.accessToken)

    try {
      socket = new WebSocket(url)
    } catch {
      scheduleReconnect()
      return
    }

    socket.onopen = () => {
      connected.value = true
      reconnectAttempt = 0
    }

    socket.onmessage = (event) => {
      try {
        const parsed = JSON.parse(event.data) as SellerChatWsEvent
        if (parsed.type === 'new_message') {
          for (const fn of messageListeners) {
            fn(parsed.payload)
          }
          refreshRooms()
        } else if (parsed.type === 'messages_read') {
          for (const fn of readListeners) {
            fn(parsed.payload)
          }
          refreshRooms()
        }
      } catch {
        // abaikan payload non-JSON
      }
    }

    socket.onclose = () => {
      connected.value = false
      socket = null
      scheduleReconnect()
    }

    socket.onerror = () => {
      socket?.close()
    }
  }

  function disconnect() {
    manuallyClosed = true
    if (reconnectTimer) {
      clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
    if (socket) {
      socket.close()
      socket = null
    }
    connected.value = false
  }

  function onNewMessage(listener: MessageListener) {
    messageListeners.add(listener)
    return () => {
      messageListeners.delete(listener)
    }
  }

  function onMessagesRead(listener: ReadListener) {
    readListeners.add(listener)
    return () => {
      readListeners.delete(listener)
    }
  }

  return {
    connected: readonly(connected),
    unreadCount: readonly(unreadCount),
    rooms,
    refreshRooms,
    connect,
    disconnect,
    onNewMessage,
    onMessagesRead,
  }
}
