<template>
  <div class="max-w-5xl mx-auto px-4 sm:px-6 lg:px-8 py-10 sm:py-12">
    <div v-if="!authStore.isAuthenticated" class="bg-white border border-[#E5DDD0] rounded-3xl p-10 sm:p-12 text-center space-y-4 shadow-sm">
      <span class="inline-block bg-[#F4EFE6] text-[#78716C] text-[11px] font-bold uppercase tracking-widest px-3 py-1 rounded-full">
        Riwayat Transaksi
      </span>
      <h1 class="font-editorial text-2xl sm:text-3xl font-bold text-[#1C1917]">Pesanan Saya</h1>
      <p class="text-[#57534E] text-sm max-w-md mx-auto">
        Silakan masuk terlebih dahulu untuk melihat riwayat dan pelacakan pesanan simulasi Anda.
      </p>
      <div class="pt-2">
        <NuxtLink to="/login" class="inline-block bg-[#1C1917] hover:bg-[#332E2A] text-white px-6 py-3 rounded-full font-medium text-sm transition-colors">
          Masuk ke Akun
        </NuxtLink>
      </div>
    </div>

    <template v-else>
      <!-- Notif checkout berhasil -->
      <div
        v-if="route.query.checkout"
        class="mb-8 bg-white border border-[#DCD3C2] rounded-3xl p-5 sm:p-6 text-[#1C1917] text-sm shadow-sm flex items-start sm:items-center gap-4"
      >
        <span class="w-10 h-10 rounded-full bg-[#1C1917] text-[#F4EFE6] flex items-center justify-center font-bold shrink-0">✓</span>
        <div>
          <p class="font-editorial text-base font-bold">Checkout berhasil! Pesanan Anda sedang diproses oleh penjual.</p>
          <p class="text-xs text-[#57534E] mt-1">
            Grup Checkout: <code class="bg-[#F4EFE6] text-[#6B4423] border border-[#E5DDD0] px-2 py-0.5 rounded-full font-semibold">{{ route.query.checkout }}</code>
          </p>
        </div>
      </div>

      <div class="flex flex-col md:flex-row md:items-end justify-between gap-4 mb-8">
        <div>
          <span class="text-[11px] font-bold uppercase tracking-widest text-[#78716C]">Pelacakan Pengiriman</span>
          <h1 class="font-editorial text-2xl sm:text-3xl font-bold text-[#1C1917] mt-1">Pesanan Saya</h1>
        </div>
        <!-- Filter status -->
        <div class="flex gap-2 flex-wrap">
          <button
            v-for="tab in statusTabs"
            :key="tab.value"
            @click="activeStatus = tab.value; currentPage = 1; fetchOrders()"
            class="text-xs px-4 py-2 rounded-full font-medium border transition-colors"
            :class="
              activeStatus === tab.value
                ? 'bg-[#1C1917] text-white border-[#1C1917] shadow-sm'
                : 'bg-white border-[#DCD3C2] text-[#44403C] hover:border-[#1C1917]'
            "
          >
            {{ tab.label }}
          </button>
        </div>
      </div>

      <!-- Loading -->
      <div v-if="loading" class="text-center py-16 text-[#57534E] text-sm">Memuat daftar pesanan...</div>

      <!-- Orders list -->
      <div v-else-if="orders.length" class="space-y-4">
        <NuxtLink
          v-for="order in orders"
          :key="order.id"
          :to="`/orders/${order.id}`"
          class="group block bg-white border border-[#E5DDD0] rounded-3xl hover:border-[#1C1917] hover:shadow-md transition-all duration-200 overflow-hidden shadow-sm"
        >
          <div class="flex flex-wrap items-center justify-between gap-2 px-6 py-3.5 border-b border-[#F4EFE6] bg-[#FAF8F5]">
            <div class="text-xs font-bold tracking-wider uppercase text-[#1C1917]">{{ order.order_no }}</div>
            <span class="text-[11px] px-3 py-1 rounded-full font-semibold" :class="statusClass(order.status)">
              {{ statusLabel(order.status) }}
            </span>
          </div>
          <div class="px-6 py-5 flex items-center justify-between gap-4">
            <div class="text-sm space-y-1">
              <p class="font-editorial text-lg font-bold text-[#1C1917] group-hover:text-[#6B4423] transition-colors">
                {{ order.store_name }}
              </p>
              <p class="text-xs text-[#78716C]">{{ formatDateWIB(order.created_at) }}</p>
              <p v-if="order.cancelled_reason" class="text-xs text-red-700 font-medium pt-0.5">
                Alasan: {{ order.cancelled_reason }}
              </p>
            </div>
            <div class="text-right shrink-0">
              <p class="font-bold text-[#1C1917] text-base">{{ formatHalu(order.total) }}</p>
              <p class="text-xs font-semibold text-[#6B4423] mt-1 group-hover:translate-x-0.5 transition-transform">
                Lihat Detail →
              </p>
            </div>
          </div>
        </NuxtLink>

        <!-- Pagination -->
        <div v-if="totalPages > 1" class="flex justify-center gap-2 pt-6">
          <button
            v-for="p in totalPages"
            :key="p"
            @click="currentPage = p; fetchOrders()"
            class="w-10 h-10 rounded-full text-sm font-semibold border transition-colors"
            :class="
              currentPage === p
                ? 'bg-[#1C1917] text-white border-[#1C1917]'
                : 'bg-white border-[#DCD3C2] text-[#44403C] hover:border-[#1C1917]'
            "
          >
            {{ p }}
          </button>
        </div>
      </div>

      <!-- Empty -->
      <div v-else class="bg-white border border-[#E5DDD0] rounded-3xl p-12 text-center space-y-4 shadow-sm">
        <span class="inline-block bg-[#F4EFE6] text-[#78716C] text-[11px] font-bold uppercase tracking-widest px-3 py-1 rounded-full">
          Kosong
        </span>
        <p class="font-editorial text-2xl font-bold text-[#1C1917]">Belum ada pesanan</p>
        <p class="text-sm text-[#57534E]">
          {{ activeStatus ? `Tidak ada pesanan dengan status "${statusLabel(activeStatus)}".` : 'Mulai belanja grosir simulasi sekarang!' }}
        </p>
        <div class="pt-2">
          <NuxtLink to="/products" class="inline-block bg-[#1C1917] hover:bg-[#332E2A] text-white px-6 py-3 rounded-full font-medium text-sm transition-colors">
            Belanja Grosir Sekarang
          </NuxtLink>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import type { Order } from '~/types/api'

const authStore = useAuthStore()
const route = useRoute()
const { request } = useApi()
const { formatHalu, formatDateWIB } = useFormat()

const orders = ref<Order[]>([])
const loading = ref(false)
const currentPage = ref(1)
const totalPages = ref(1)
const activeStatus = ref(String(route.query.status || ''))

const statusTabs = [
  { label: 'Semua', value: '' },
  { label: 'Dikonfirmasi', value: 'pending_confirmation' },
  { label: 'Diproses', value: 'processing' },
  { label: 'Dikirim', value: 'shipped' },
  { label: 'Dalam Perjalanan', value: 'in_transit' },
  { label: 'Selesai', value: 'completed' },
  { label: 'Dibatalkan', value: 'cancelled' },
]

async function fetchOrders() {
  if (!authStore.isAuthenticated) return
  loading.value = true
  try {
    const res = await request<Order[]>('/orders/', {
      query: {
        page: currentPage.value,
        per_page: 10,
        ...(activeStatus.value ? { status: activeStatus.value } : {}),
      },
    })
    orders.value = res.data || []
    if (res.meta) {
      totalPages.value = Math.ceil(res.meta.total / res.meta.per_page)
    }
  } catch {
    orders.value = []
  } finally {
    loading.value = false
  }
}

onMounted(fetchOrders)

function statusLabel(s: string) {
  const map: Record<string, string> = {
    pending_confirmation: 'Menunggu Konfirmasi',
    processing: 'Diproses',
    shipped: 'Dikirim',
    in_transit: 'Dalam Perjalanan',
    completed: 'Selesai',
    cancelled: 'Dibatalkan',
    refunded: 'Dikembalikan',
  }
  return map[s] || s
}

function statusClass(s: string) {
  const map: Record<string, string> = {
    pending_confirmation: 'bg-amber-50 text-amber-800 border border-amber-200',
    processing: 'bg-[#F4EFE6] text-[#6B4423] border border-[#DCD3C2]',
    shipped: 'bg-stone-100 text-stone-800 border border-stone-300',
    in_transit: 'bg-orange-50 text-orange-800 border border-orange-200',
    completed: 'bg-emerald-50 text-emerald-800 border border-emerald-200',
    cancelled: 'bg-red-50 text-red-800 border border-red-200',
    refunded: 'bg-[#F4EFE6] text-[#57534E] border border-[#DCD3C2]',
  }
  return map[s] || 'bg-[#F4EFE6] text-[#57534E] border border-[#DCD3C2]'
}
</script>