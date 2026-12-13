<template>
  <div class="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8 py-8 sm:py-10">
    <!-- Belum Login -->
    <div
      v-if="!authStore.isAuthenticated"
      class="bg-white border border-[#E5DDD0] rounded-3xl p-10 sm:p-12 text-center space-y-4 shadow-sm"
    >
      <span class="inline-block bg-[#F4EFE6] text-[#78716C] text-[11px] font-bold uppercase tracking-widest px-3 py-1 rounded-full">
        Chat Penjual B2B
      </span>
      <h1 class="font-editorial text-2xl sm:text-3xl font-bold text-[#1C1917]">Masuk untuk Membuka Inbox Penjual</h1>
      <p class="text-[#57534E] text-sm max-w-md mx-auto">
        Fitur chat real-time antar penjual hanya tersedia untuk akun yang sudah terdaftar dan memiliki toko di HaluMart.
      </p>
      <div class="pt-2">
        <NuxtLink
          to="/login"
          class="inline-block bg-[#1C1917] hover:bg-[#332E2A] text-white px-6 py-3 rounded-full font-medium text-sm transition-colors"
        >
          Masuk ke Akun
        </NuxtLink>
      </div>
    </div>

    <!-- Belum Punya Toko -->
    <div
      v-else-if="!storeLoading && !myStore"
      class="bg-white border border-[#E5DDD0] rounded-3xl p-10 sm:p-12 text-center space-y-4 shadow-sm max-w-xl mx-auto"
    >
      <span class="inline-block bg-[#F4EFE6] text-[#6B4423] text-[11px] font-bold uppercase tracking-widest px-3 py-1 rounded-full">
        Khusus Mitra Penjual
      </span>
      <h1 class="font-editorial text-2xl sm:text-3xl font-bold text-[#1C1917]">Buka Toko Terlebih Dahulu</h1>
      <p class="text-[#57534E] text-sm leading-relaxed">
        Chat real-time di HaluMart dirancang untuk komunikasi grosir antar toko (Seller-to-Seller). Buat toko Anda dulu untuk mulai menghubungi penjual lain.
      </p>
      <div class="pt-2">
        <NuxtLink
          to="/seller"
          class="inline-block bg-[#1C1917] hover:bg-[#332E2A] text-white px-6 py-3 rounded-full font-medium text-sm transition-colors"
        >
          Buka Toko Sekarang
        </NuxtLink>
      </div>
    </div>

    <!-- Antarmuka Chat 2 Kolom -->
    <div v-else class="space-y-4">
      <!-- Bar Atas -->
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div>
          <p class="text-[11px] font-bold uppercase tracking-widest text-[#78716C]">Komunikasi Grosir B2B</p>
          <h1 class="font-editorial text-2xl sm:text-3xl font-bold text-[#1C1917]">Chat Antar Penjual</h1>
        </div>
        <div class="flex items-center gap-3">
          <span
            class="inline-flex items-center gap-1.5 text-xs font-medium px-3 py-1.5 rounded-full border"
            :class="
              chatWs.connected.value
                ? 'bg-emerald-50 text-emerald-800 border-emerald-200'
                : 'bg-[#FAF8F5] text-[#78716C] border-[#DCD3C2]'
            "
          >
            <span
              class="w-2 h-2 rounded-full"
              :class="chatWs.connected.value ? 'bg-emerald-500' : 'bg-[#A8A29E]'"
            ></span>
            {{ chatWs.connected.value ? 'Real-Time Aktif' : 'Menghubungkan...' }}
          </span>
          <NuxtLink
            to="/seller"
            class="text-xs font-semibold px-4 py-2 rounded-full bg-white border border-[#DCD3C2] text-[#1C1917] hover:border-[#1C1917] transition-colors"
          >
            ← Dashboard Toko
          </NuxtLink>
        </div>
      </div>

      <!-- Container 2 Kolom -->
      <div class="bg-white border border-[#E5DDD0] rounded-3xl shadow-sm overflow-hidden grid grid-cols-1 md:grid-cols-12 h-[68vh] min-h-[480px] max-h-[680px]">
        <!-- Kolom Kiri: Daftar Room -->
        <aside
          class="md:col-span-4 h-full min-h-0 border-b md:border-b-0 md:border-r border-[#E5DDD0] flex flex-col bg-[#FAF8F5]/60 overflow-hidden"
          :class="activeRoomId ? 'hidden md:flex' : 'flex'"
        >
          <div class="px-5 py-4 border-b border-[#E5DDD0] bg-white flex items-center justify-between">
            <h2 class="text-xs font-bold uppercase tracking-widest text-[#57534E]">
              Percakapan ({{ chatWs.rooms.value.length }})
            </h2>
            <button
              type="button"
              @click="chatWs.refreshRooms()"
              class="text-[11px] font-semibold text-[#6B4423] hover:underline"
            >
              Segarkan
            </button>
          </div>

          <div v-if="roomsLoading" class="p-6 text-xs text-[#78716C]">Memuat percakapan...</div>

          <div v-else-if="!chatWs.rooms.value.length" class="p-8 text-center space-y-2 my-auto">
            <p class="font-editorial font-bold text-base text-[#1C1917]">Belum Ada Percakapan</p>
            <p class="text-xs text-[#78716C] leading-relaxed">
              Kunjungi halaman produk mitra lain dan klik <strong>Chat Penjual</strong> untuk mulai berdiskusi grosir.
            </p>
            <NuxtLink
              to="/products"
              class="inline-block mt-2 text-xs font-semibold text-[#6B4423] underline underline-offset-4"
            >
              Jelajahi Katalog →
            </NuxtLink>
          </div>

          <div v-else class="overflow-y-auto divide-y divide-[#EFE8DC] flex-1">
            <button
              v-for="rm in chatWs.rooms.value"
              :key="rm.id"
              type="button"
              @click="selectRoom(rm.id)"
              class="w-full text-left px-4 py-3.5 flex items-center gap-3 transition-colors"
              :class="activeRoomId === rm.id ? 'bg-white border-l-4 border-l-[#1C1917]' : 'hover:bg-white/80'"
            >
              <img
                v-if="rm.partner_store_logo"
                :src="rm.partner_store_logo"
                :alt="rm.partner_store_name"
                class="w-11 h-11 rounded-2xl object-cover border border-[#E5DDD0] shrink-0"
              />
              <div
                v-else
                class="w-11 h-11 rounded-2xl bg-[#1C1917] text-[#F4EFE6] font-editorial italic font-bold flex items-center justify-center text-base shrink-0"
              >
                {{ rm.partner_store_name.charAt(0).toUpperCase() }}
              </div>

              <div class="min-w-0 flex-1">
                <div class="flex items-center justify-between gap-2">
                  <p class="text-sm font-bold text-[#1C1917] truncate">{{ rm.partner_store_name }}</p>
                  <span class="text-[10px] text-[#78716C] shrink-0">{{ formatTimeShort(rm.last_message_at) }}</span>
                </div>
                <div class="flex items-center justify-between gap-2 mt-0.5">
                  <p class="text-xs text-[#57534E] truncate">
                    {{ rm.last_message || 'Mulai percakapan...' }}
                  </p>
                  <span
                    v-if="rm.unread_count > 0"
                    class="inline-flex items-center justify-center min-w-[20px] h-5 px-1.5 rounded-full bg-[#6B4423] text-white text-[10px] font-bold shrink-0"
                  >
                    {{ rm.unread_count }}
                  </span>
                </div>
              </div>
            </button>
          </div>
        </aside>

        <!-- Kolom Kanan: Jendela Obrolan Aktif -->
        <section
          class="md:col-span-8 h-full min-h-0 flex flex-col bg-white overflow-hidden"
          :class="activeRoomId ? 'flex' : 'hidden md:flex'"
        >
          <div v-if="!activeRoom" class="m-auto p-10 text-center space-y-2 max-w-sm">
            <p class="font-editorial text-xl font-bold text-[#1C1917]">Pilih Percakapan</p>
            <p class="text-xs text-[#78716C] leading-relaxed">
              Pilih toko mitra di sebelah kiri untuk melihat riwayat obrolan dan mengirim pesan secara real-time.
            </p>
          </div>

          <template v-else>
            <!-- Header Toko Lawan -->
            <header class="shrink-0 px-5 py-4 border-b border-[#E5DDD0] bg-[#FAF8F5]/80 flex items-center justify-between gap-3">
              <div class="flex items-center gap-3 min-w-0">
                <button
                  type="button"
                  @click="activeRoomId = ''"
                  class="md:hidden text-xs font-bold px-2.5 py-1.5 rounded-full border border-[#DCD3C2] bg-white text-[#1C1917]"
                >
                  ←
                </button>
                <img
                  v-if="activeRoom.partner_store_logo"
                  :src="activeRoom.partner_store_logo"
                  :alt="activeRoom.partner_store_name"
                  class="w-10 h-10 rounded-xl object-cover border border-[#E5DDD0] shrink-0"
                />
                <div
                  v-else
                  class="w-10 h-10 rounded-xl bg-[#1C1917] text-[#F4EFE6] font-editorial italic font-bold flex items-center justify-center text-sm shrink-0"
                >
                  {{ activeRoom.partner_store_name.charAt(0).toUpperCase() }}
                </div>
                <div class="min-w-0">
                  <h2 class="font-editorial font-bold text-base text-[#1C1917] truncate">
                    {{ activeRoom.partner_store_name }}
                  </h2>
                  <p class="text-[11px] text-[#78716C] truncate">{{ activeRoom.partner_store_city }}</p>
                </div>
              </div>
            </header>

            <!-- Daftar Pesan -->
            <div ref="messagesBoxRef" class="flex-1 min-h-0 overflow-y-auto p-5 space-y-3.5 bg-[#FAF8F5]/40">
              <div v-if="messagesLoading" class="text-xs text-[#78716C] text-center py-6">
                Memuat pesan...
              </div>
              <div v-else-if="!messages.length" class="text-xs text-[#78716C] text-center py-8">
                Belum ada pesan di ruang obrolan ini. Sapa mitra toko terlebih dahulu!
              </div>

              <div
                v-for="msg in messages"
                :key="msg.id"
                class="flex flex-col"
                :class="msg.sender_store_id === myStore?.id ? 'items-end' : 'items-start'"
              >
                <div
                  class="max-w-[82%] sm:max-w-[72%] rounded-2xl px-4 py-3 text-sm leading-relaxed shadow-2xs space-y-2"
                  :class="
                    msg.sender_store_id === myStore?.id
                      ? 'bg-[#1C1917] text-[#FAF8F5] rounded-br-sm'
                      : 'bg-white border border-[#E5DDD0] text-[#1C1917] rounded-bl-sm'
                  "
                >
                  <!-- Kartu Produk Terlampir -->
                  <NuxtLink
                    v-if="msg.product"
                    :to="`/products/${msg.product.slug}`"
                    class="flex items-center gap-3 p-2.5 rounded-xl border transition-colors"
                    :class="
                      msg.sender_store_id === myStore?.id
                        ? 'bg-white/10 border-white/15 hover:bg-white/15'
                        : 'bg-[#FAF8F5] border-[#E5DDD0] hover:border-[#1C1917]'
                    "
                  >
                    <img
                      v-if="msg.product.thumbnail"
                      :src="msg.product.thumbnail"
                      :alt="msg.product.title"
                      class="w-11 h-11 rounded-lg object-cover shrink-0"
                    />
                    <div
                      v-else
                      class="w-11 h-11 rounded-lg bg-[#EAE2D3] text-[#78716C] text-[10px] font-editorial italic flex items-center justify-center shrink-0"
                    >
                      Produk
                    </div>
                    <div class="min-w-0 flex-1">
                      <p class="text-xs font-semibold line-clamp-1">{{ msg.product.title }}</p>
                      <p
                        class="text-[11px] font-bold mt-0.5"
                        :class="msg.sender_store_id === myStore?.id ? 'text-[#D6B48A]' : 'text-[#6B4423]'"
                      >
                        Mulai {{ formatHalu(msg.product.price) }}
                      </p>
                    </div>
                  </NuxtLink>

                  <p class="whitespace-pre-wrap break-words">{{ msg.content }}</p>
                </div>

                <div class="flex items-center gap-2 mt-1 px-1 text-[10px]">
                  <span class="text-[#78716C]">{{ formatTimeShort(msg.created_at) }}</span>
                  <span
                    v-if="msg.sender_store_id === myStore?.id"
                    class="font-semibold"
                    :class="msg.read_at ? 'text-sky-600' : 'text-[#A8A29E]'"
                  >
                    {{ msg.read_at ? '✓✓ Dibaca' : '✓ Terkirim' }}
                  </span>
                </div>
              </div>
            </div>

            <!-- Banner Produk yang Akan Dilampirkan -->
            <div
              v-if="attachedProduct"
              class="shrink-0 px-5 py-2.5 bg-[#FAF8F5] border-t border-[#E5DDD0] flex items-center justify-between gap-3"
            >
              <div class="flex items-center gap-2.5 min-w-0 text-xs">
                <span class="text-[10px] font-bold uppercase tracking-wider px-2 py-0.5 rounded-full bg-[#F4EFE6] text-[#6B4423] shrink-0">
                  Lampiran Produk
                </span>
                <span class="font-semibold text-[#1C1917] truncate">{{ attachedProduct.title }}</span>
              </div>
              <button
                type="button"
                @click="attachedProduct = null"
                class="text-xs text-[#78716C] hover:text-[#1C1917] font-bold shrink-0"
              >
                ✕
              </button>
            </div>

            <!-- Form Kirim Pesan -->
            <form @submit.prevent="handleSend" class="shrink-0 p-4 bg-white border-t border-[#E5DDD0] flex items-center gap-2.5">
              <input
                v-model="draft"
                type="text"
                maxlength="2000"
                placeholder="Tulis pesan untuk mitra penjual..."
                class="flex-1 px-4 py-2.5 rounded-full border border-[#DCD3C2] bg-[#FAF8F5] text-sm text-[#1C1917] placeholder-[#A8A29E] outline-none focus:border-[#1C1917] transition-colors"
              />
              <button
                type="submit"
                :disabled="sending || !draft.trim()"
                class="bg-[#1C1917] hover:bg-[#332E2A] text-white px-5 py-2.5 rounded-full text-xs font-semibold transition-colors disabled:opacity-50 shrink-0"
              >
                {{ sending ? 'Mengirim...' : 'Kirim →' }}
              </button>
            </form>
            <p v-if="sendError" class="px-5 pb-3 text-xs text-red-700 font-medium">{{ sendError }}</p>
          </template>
        </section>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { ApiEnvelope, ProductDetail, SellerChatMessage, SellerChatReadPayload, Store } from '~/types/api'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const { request } = useApi()
const { formatHalu } = useFormat()
const chatWs = useSellerChatWs()

const myStore = ref<Store | null>(null)
const storeLoading = ref(true)
const roomsLoading = ref(false)
const messagesLoading = ref(false)
const sending = ref(false)
const sendError = ref('')

const activeRoomId = ref('')
const messages = ref<SellerChatMessage[]>([])
const draft = ref('')
const messagesBoxRef = ref<HTMLElement | null>(null)
const attachedProduct = ref<{ id: string; title: string } | null>(null)

const activeRoom = computed(() => chatWs.rooms.value.find((r) => r.id === activeRoomId.value) || null)

function scrollToBottom() {
  nextTick(() => {
    if (messagesBoxRef.value) {
      messagesBoxRef.value.scrollTop = messagesBoxRef.value.scrollHeight
    }
  })
}

function formatTimeShort(iso: string) {
  if (!iso) return ''
  const d = new Date(iso)
  return d.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' })
}

async function loadMessages(roomId: string) {
  messagesLoading.value = true
  try {
    const res = await request<SellerChatMessage[]>(`/seller/chats/${roomId}/messages`)
    messages.value = res.data || []
    scrollToBottom()
    await chatWs.refreshRooms()
  } catch {
    messages.value = []
  } finally {
    messagesLoading.value = false
  }
}

async function selectRoom(roomId: string) {
  activeRoomId.value = roomId
  if (route.query.room !== roomId) {
    router.replace({ query: { ...route.query, room: roomId } })
  }
  await loadMessages(roomId)
}

async function handleSend() {
  const text = draft.value.trim()
  if (!text || !activeRoomId.value || sending.value) return

  sending.value = true
  sendError.value = ''
  try {
    const res = await request<SellerChatMessage>(`/seller/chats/${activeRoomId.value}/messages`, {
      method: 'POST',
      body: {
        content: text,
        product_id: attachedProduct.value?.id || null,
      },
    })
    draft.value = ''
    attachedProduct.value = null
    if (res.data && !messages.value.some((m) => m.id === res.data.id)) {
      messages.value.push(res.data)
      scrollToBottom()
    }
    await chatWs.refreshRooms()
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    sendError.value = err.error?.message || 'Gagal mengirim pesan.'
  } finally {
    sending.value = false
  }
}

let offNewMsg: (() => void) | null = null
let offRead: (() => void) | null = null

onMounted(async () => {
  if (!authStore.isAuthenticated) {
    storeLoading.value = false
    return
  }

  try {
    const stRes = await request<Store>('/seller/store')
    myStore.value = stRes.data
  } catch {
    myStore.value = null
  } finally {
    storeLoading.value = false
  }

  if (!myStore.value) return

  roomsLoading.value = true
  await chatWs.refreshRooms()
  roomsLoading.value = false

  chatWs.connect()

  // Listener pesan baru real-time
  offNewMsg = chatWs.onNewMessage(async (incoming: SellerChatMessage) => {
    if (incoming.room_id === activeRoomId.value) {
      if (!messages.value.some((m) => m.id === incoming.id)) {
        messages.value.push(incoming)
        scrollToBottom()
      }
      // Jika pesan dari toko lawan dan room sedang dibuka, tandai terbaca segera
      if (incoming.sender_store_id !== myStore.value?.id) {
        await request(`/seller/chats/${incoming.room_id}/messages`).catch(() => {})
      }
    }
  })

  // Listener status dibaca real-time
  offRead = chatWs.onMessagesRead((payload: SellerChatReadPayload) => {
    if (payload.room_id === activeRoomId.value) {
      for (const m of messages.value) {
        if (m.sender_store_id === myStore.value?.id && !m.read_at) {
          m.read_at = payload.read_at
        }
      }
    }
  })

  // Lampiran produk jika berasal dari halaman detail produk
  const qProductId = typeof route.query.productId === 'string' ? route.query.productId : ''
  const qProductTitle = typeof route.query.productTitle === 'string' ? route.query.productTitle : ''
  const qProductSlug = typeof route.query.productSlug === 'string' ? route.query.productSlug : ''
  if (qProductId) {
    if (qProductTitle) {
      attachedProduct.value = { id: qProductId, title: qProductTitle }
    } else if (qProductSlug) {
      try {
        const pRes = await request<ProductDetail>(`/products/${qProductSlug}`)
        if (pRes.data) {
          attachedProduct.value = { id: pRes.data.id, title: pRes.data.title }
        }
      } catch {
        attachedProduct.value = { id: qProductId, title: 'Produk Terlampir' }
      }
    } else {
      attachedProduct.value = { id: qProductId, title: 'Produk Terlampir' }
    }
  }

  const qRoom = typeof route.query.room === 'string' ? route.query.room : ''
  if (qRoom) {
    await selectRoom(qRoom)
  } else if (chatWs.rooms.value.length > 0) {
    await selectRoom(chatWs.rooms.value[0].id)
  }
})

onUnmounted(() => {
  if (offNewMsg) offNewMsg()
  if (offRead) offRead()
})
</script>
