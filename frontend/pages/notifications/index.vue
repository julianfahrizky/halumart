<template>
  <div class="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-8 space-y-6">
    <div v-if="!authStore.isAuthenticated" class="bg-white border border-slate-200 rounded-2xl p-10 text-center space-y-4">
      <h1 class="text-2xl font-extrabold text-slate-900">Notifikasi Saya</h1>
      <p class="text-slate-600 text-sm">Silakan masuk terlebih dahulu untuk melihat notifikasi Anda.</p>
      <NuxtLink to="/login" class="inline-block bg-orange-600 text-white px-5 py-2.5 rounded-lg font-semibold text-sm">
        Masuk ke Akun
      </NuxtLink>
    </div>

    <template v-else>
      <div class="flex items-center justify-between gap-4">
        <div>
          <h1 class="text-2xl font-extrabold text-slate-900">Notifikasi</h1>
          <p class="text-xs text-slate-500 mt-1">{{ unreadCount }} belum dibaca</p>
        </div>
        <button
          v-if="unreadCount > 0"
          type="button"
          @click="markAllRead"
          :disabled="actionLoading"
          class="text-xs px-3 py-2 rounded-lg bg-slate-900 hover:bg-slate-800 text-white font-semibold disabled:opacity-50"
        >
          Tandai Semua Dibaca
        </button>
      </div>

      <div v-if="loading" class="text-center py-12 text-slate-500 text-sm">Memuat notifikasi...</div>

      <div v-else-if="items.length" class="space-y-3">
        <div
          v-for="n in items"
          :key="n.id"
          class="bg-white border rounded-2xl p-4 flex items-start justify-between gap-4"
          :class="n.read_at ? 'border-slate-200' : 'border-orange-300 bg-orange-50/40'"
        >
          <div class="space-y-1">
            <div class="flex items-center gap-2">
              <span v-if="!n.read_at" class="w-2 h-2 rounded-full bg-orange-600 shrink-0" />
              <p class="font-bold text-sm text-slate-900">{{ n.title }}</p>
            </div>
            <p class="text-xs text-slate-600">{{ n.body }}</p>
            <p class="text-[11px] text-slate-400">{{ formatDateWIB(n.created_at) }}</p>
          </div>
          <div class="flex items-center gap-2 shrink-0">
            <NuxtLink
              v-if="targetLink(n)"
              :to="targetLink(n)!"
              class="text-xs text-orange-600 hover:underline font-semibold"
            >
              Lihat →
            </NuxtLink>
            <button
              v-if="!n.read_at"
              type="button"
              @click="markRead(n)"
              :disabled="actionLoading"
              class="text-xs px-2.5 py-1 rounded-lg border border-slate-300 text-slate-600 hover:bg-slate-50 font-semibold"
            >
              Tandai Dibaca
            </button>
          </div>
        </div>

        <div v-if="totalPages > 1" class="flex justify-center gap-2 pt-3">
          <button
            v-for="p in totalPages"
            :key="p"
            @click="page = p; fetchNotifications()"
            class="w-8 h-8 rounded-lg text-sm font-semibold border transition"
            :class="page === p ? 'bg-orange-600 text-white border-orange-600' : 'border-slate-300 text-slate-600 hover:bg-slate-50'"
          >
            {{ p }}
          </button>
        </div>
      </div>

      <div v-else class="bg-white border border-slate-200 rounded-2xl p-10 text-center text-slate-500 text-sm">
        Belum ada notifikasi.
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import type { NotificationItem } from '~/types/api'

interface NotificationListPayload {
  items: NotificationItem[]
  unread_count: number
}

const authStore = useAuthStore()
const { request } = useApi()
const { formatDateWIB } = useFormat()

const items = ref<NotificationItem[]>([])
const unreadCount = ref(0)
const loading = ref(true)
const actionLoading = ref(false)
const page = ref(1)
const totalPages = ref(1)

onMounted(async () => {
  if (!authStore.isAuthenticated) {
    loading.value = false
    return
  }
  await fetchNotifications()
})

async function fetchNotifications() {
  loading.value = true
  try {
    const res = await request<NotificationListPayload>('/notifications/', {
      query: { page: page.value, per_page: 20 },
    })
    items.value = res.data?.items || []
    unreadCount.value = res.data?.unread_count || 0
    if (res.meta) {
      totalPages.value = Math.max(1, Math.ceil(res.meta.total / res.meta.per_page))
    }
  } catch {
    items.value = []
  } finally {
    loading.value = false
  }
}

async function markRead(n: NotificationItem) {
  actionLoading.value = true
  try {
    await request(`/notifications/${n.id}/read`, { method: 'PATCH' })
    n.read_at = new Date().toISOString()
    unreadCount.value = Math.max(0, unreadCount.value - 1)
  } finally {
    actionLoading.value = false
  }
}

async function markAllRead() {
  actionLoading.value = true
  try {
    await request('/notifications/read-all', { method: 'POST' })
    const now = new Date().toISOString()
    for (const item of items.value) {
      if (!item.read_at) item.read_at = now
    }
    unreadCount.value = 0
  } finally {
    actionLoading.value = false
  }
}

function targetLink(n: NotificationItem): string | null {
  if (n.ref_type === 'order' && n.ref_id) return `/orders/${n.ref_id}`
  if (n.ref_type === 'seller_order') return '/seller'
  if (n.ref_type === 'wallet') return '/wallet'
  return null
}
</script>
