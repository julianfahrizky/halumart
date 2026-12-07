<template>
  <div class="max-w-5xl mx-auto px-4 sm:px-6 lg:px-8 py-10 sm:py-12">
    <div class="mb-6 flex items-center justify-between gap-3">
      <NuxtLink
        to="/orders"
        class="inline-flex items-center gap-1.5 text-xs font-semibold text-[#6B4423] hover:text-[#1C1917] transition-colors"
      >
        <span>←</span> Kembali ke Pesanan Saya
      </NuxtLink>
    </div>

    <div v-if="loading" class="text-center py-16 text-[#57534E] text-sm">
      Memuat detail pesanan...
    </div>

    <div
      v-else-if="!detail"
      class="bg-white border border-[#E5DDD0] rounded-3xl p-10 sm:p-12 text-center space-y-4 shadow-sm"
    >
      <p class="font-editorial text-xl font-bold text-[#1C1917]">Pesanan tidak ditemukan.</p>
      <NuxtLink
        to="/orders"
        class="inline-block bg-[#1C1917] text-white text-xs font-medium px-5 py-2.5 rounded-full hover:bg-[#332E2A] transition-colors"
      >
        Kembali ke Daftar Pesanan
      </NuxtLink>
    </div>

    <template v-else>
      <!-- Header Pesanan -->
      <div class="bg-white border border-[#E5DDD0] rounded-3xl p-6 sm:p-8 mb-6 shadow-sm">
        <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
          <div>
            <span class="inline-block bg-[#F4EFE6] text-[#78716C] text-[10px] font-bold uppercase tracking-widest px-3 py-1 rounded-full mb-2">
              Detail Transaksi Grosir
            </span>
            <h1 class="font-editorial text-2xl sm:text-3xl font-bold text-[#1C1917]">
              {{ detail.order.order_no }}
            </h1>
            <p class="text-xs text-[#57534E] mt-1.5">
              Dibuat {{ formatDateWIB(detail.order.created_at) }} · Toko:
              <span class="font-semibold text-[#1C1917]">{{ detail.order.store_name }}</span>
            </p>
          </div>
          <div class="flex flex-col sm:items-end gap-2">
            <span
              class="text-xs px-3.5 py-1.5 rounded-full font-bold"
              :class="statusClass(detail.order.status)"
            >
              {{ statusLabel(detail.order.status) }}
            </span>
            <p class="text-[11px] text-[#78716C]">
              Diperbarui: {{ formatDateWIB(detail.order.updated_at) }}
            </p>
          </div>
        </div>

        <div
          v-if="detail.order.cancelled_reason"
          class="mt-5 bg-red-50 border border-red-200 rounded-2xl p-4 text-xs text-red-800"
        >
          <span class="font-bold">Alasan Pembatalan / Penolakan:</span> {{ detail.order.cancelled_reason }}
        </div>
      </div>

      <!-- Visualisasi Jalur Kurir Merpati Turbo -->
      <div
        v-if="!['cancelled', 'refunded'].includes(detail.order.status)"
        class="bg-[#1C1917] text-[#F4EFE6] border border-[#332E2A] rounded-3xl p-6 sm:p-8 mb-6 shadow-sm relative overflow-hidden"
      >
        <div class="pointer-events-none absolute -right-16 -top-16 w-56 h-56 rounded-full bg-[#6B4423]/20 blur-2xl"></div>

        <div class="relative z-10 flex flex-col sm:flex-row sm:items-center justify-between gap-4 mb-6">
          <div>
            <span class="inline-flex items-center gap-2 bg-white/10 text-[#E7D8C5] text-[10px] font-bold uppercase tracking-widest px-3 py-1 rounded-full">
              <span
                class="w-1.5 h-1.5 rounded-full"
                :class="detail.order.status === 'completed' ? 'bg-emerald-400' : 'bg-amber-400 animate-ping'"
              ></span>
              Radar Logistik Simulasi
            </span>
            <h2 class="font-editorial text-xl sm:text-2xl font-bold text-white mt-2">
              {{ detail.order.shipping_method_snapshot?.name || 'Kurir Merpati Turbo' }}
            </h2>
            <p class="text-xs text-[#D6CEC0] mt-0.5">
              Estimasi tiba: {{ detail.order.shipping_method_snapshot?.eta || 'Instan Imajinasi' }} ·
              Tujuan: {{ detail.order.address_snapshot?.city || 'Alamat Pembeli' }}
            </p>
          </div>

          <button
            type="button"
            @click="pingCourierRadar"
            class="self-start sm:self-auto bg-[#F4EFE6] hover:bg-white text-[#1C1917] text-xs font-semibold px-4 py-2.5 rounded-full transition-colors shadow-xs shrink-0"
          >
            Ping Lokasi Kurir
          </button>
        </div>

        <!-- Jalur Rute Visual 4 Tahap -->
        <div class="relative z-10 pt-2 pb-1">
          <!-- Garis Latar & Garis Progres -->
          <div class="relative h-2 bg-[#332E2A] rounded-full overflow-hidden mb-5">
            <div
              class="h-full bg-gradient-to-r from-[#8C5A32] via-[#D6A874] to-[#F4EFE6] rounded-full transition-all duration-700"
              :style="{ width: `${routeProgressPercent}%` }"
            ></div>
          </div>

          <!-- 4 Titik Milestone -->
          <div class="grid grid-cols-4 gap-2 text-center">
            <div
              v-for="(step, idx) in routeSteps"
              :key="step.key"
              class="flex flex-col items-center space-y-1.5"
            >
              <div
                class="w-8 h-8 rounded-full flex items-center justify-center text-xs font-bold border transition-all duration-300"
                :class="
                  idx <= activeStepIndex
                    ? 'bg-[#F4EFE6] text-[#1C1917] border-[#F4EFE6] scale-105'
                    : 'bg-[#292524] text-[#78716C] border-[#44403C]'
                "
              >
                <span v-if="idx < activeStepIndex">✓</span>
                <span v-else>{{ idx + 1 }}</span>
              </div>
              <p
                class="text-[11px] sm:text-xs font-semibold leading-tight"
                :class="idx <= activeStepIndex ? 'text-white' : 'text-[#78716C]'"
              >
                {{ step.label }}
              </p>
              <p class="text-[10px] text-[#A8A29E] hidden sm:block">
                {{ step.sub }}
              </p>
            </div>
          </div>
        </div>

        <!-- Telemetri Ping Langsung -->
        <div
          v-if="radarPingText"
          class="relative z-10 mt-5 pt-4 border-t border-white/10 flex items-center justify-between gap-3 text-xs"
        >
          <p class="text-[#E7D8C5]">
            <strong class="text-white">Sinyal Merpati Turbo:</strong> {{ radarPingText }}
          </p>
          <span class="text-[10px] font-mono text-[#A8A29E] shrink-0">LIVE GPS</span>
        </div>
      </div>

      <div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
        <!-- Kiri: Item Pesanan + Riwayat Tracking -->
        <div class="lg:col-span-7 space-y-6">
          <!-- Item Pesanan -->
          <div class="bg-white border border-[#E5DDD0] rounded-3xl overflow-hidden shadow-sm">
            <div class="px-6 py-4 border-b border-[#F4EFE6] bg-[#FAF8F5]">
              <h2 class="font-editorial text-base font-bold text-[#1C1917]">Item Pesanan</h2>
            </div>
            <div class="divide-y divide-[#F4EFE6]">
              <div v-for="item in detail.items" :key="item.id" class="p-6 flex items-start justify-between gap-4">
                <div class="flex-1 min-w-0">
                  <NuxtLink
                    v-if="item.product_slug"
                    :to="`/products/${item.product_slug}`"
                    class="font-editorial font-bold text-base text-[#1C1917] hover:text-[#6B4423] transition-colors"
                  >
                    {{ item.title_snapshot }}
                  </NuxtLink>
                  <p v-else class="font-editorial font-bold text-base text-[#1C1917]">
                    {{ item.title_snapshot }}
                  </p>
                  <p class="text-xs text-[#78716C] mt-1">Varian: {{ item.variant_name_snapshot }}</p>
                  <p class="text-xs text-[#57534E] mt-0.5">
                    {{ item.qty }} pcs × {{ formatHalu(item.unit_price) }}
                  </p>
                </div>
                <div class="text-right shrink-0">
                  <p class="font-bold text-[#1C1917] text-sm">{{ formatHalu(item.subtotal) }}</p>
                  <!-- Tombol Ulasan -->
                  <button
                    v-if="detail.order.status === 'completed' && !item.has_reviewed"
                    @click="openReview(item)"
                    class="mt-2.5 text-xs bg-[#F4EFE6] text-[#6B4423] border border-[#DCD3C2] px-3.5 py-1.5 rounded-full font-semibold hover:bg-[#1C1917] hover:text-white hover:border-[#1C1917] transition-colors"
                  >
                    Beri Ulasan
                  </button>
                  <span
                    v-else-if="item.has_reviewed"
                    class="mt-2.5 inline-block text-xs text-emerald-700 font-semibold"
                  >
                    ✓ Sudah Diulas
                  </span>
                </div>
              </div>
            </div>
          </div>

          <!-- Log Tracking Simulasi -->
          <div class="bg-white border border-[#E5DDD0] rounded-3xl p-6 sm:p-7 shadow-sm">
            <h2 class="font-editorial text-lg font-bold text-[#1C1917] mb-5">
              Riwayat Perjalanan Paket
            </h2>
            <div v-if="detail.tracking.length" class="relative pl-6">
              <div class="absolute left-2 top-2 bottom-2 w-0.5 bg-[#E5DDD0]"></div>
              <div v-for="(tk, idx) in detail.tracking" :key="tk.id" class="relative mb-5 last:mb-0">
                <div
                  class="absolute -left-[21px] top-1 w-3.5 h-3.5 rounded-full border-2"
                  :class="
                    idx === detail.tracking.length - 1
                      ? 'border-[#1C1917] bg-[#6B4423]'
                      : 'border-[#DCD3C2] bg-white'
                  "
                ></div>
                <p class="text-xs font-bold uppercase tracking-wider text-[#1C1917]">
                  {{ statusLabel(tk.status) }}
                </p>
                <p class="text-xs text-[#57534E] mt-0.5 leading-relaxed">{{ tk.message }}</p>
                <p class="text-[11px] text-[#78716C] mt-1">{{ formatDateWIB(tk.occurred_at) }}</p>
              </div>
            </div>
            <p v-else class="text-sm text-[#78716C]">Belum ada update tracking untuk pesanan ini.</p>
          </div>
        </div>

        <!-- Kanan: Ringkasan + Alamat + Aksi -->
        <div class="lg:col-span-5 space-y-5">
          <!-- Ringkasan Biaya -->
          <div class="bg-white border border-[#E5DDD0] rounded-3xl p-6 space-y-3.5 shadow-sm">
            <h2 class="font-editorial text-lg font-bold text-[#1C1917]">Ringkasan Biaya</h2>
            <div class="space-y-2 text-sm">
              <div class="flex justify-between">
                <span class="text-[#57534E]">Subtotal</span>
                <span class="font-medium text-[#1C1917]">{{ formatHalu(detail.order.subtotal) }}</span>
              </div>
              <div class="flex justify-between">
                <span class="text-[#57534E]">Diskon</span>
                <span class="text-emerald-700 font-semibold">-{{ formatHalu(detail.order.discount) }}</span>
              </div>
              <div class="flex justify-between">
                <span class="text-[#57534E]">Ongkos Kirim</span>
                <span class="font-medium text-[#1C1917]">{{ formatHalu(detail.order.shipping_cost) }}</span>
              </div>
              <div class="flex justify-between font-bold text-base border-t border-[#F4EFE6] pt-3">
                <span class="text-[#1C1917]">Total Bayar</span>
                <span class="text-[#6B4423]">{{ formatHalu(detail.order.total) }}</span>
              </div>
            </div>
          </div>

          <!-- Alamat Pengiriman -->
          <div class="bg-white border border-[#E5DDD0] rounded-3xl p-6 shadow-sm">
            <h2 class="font-editorial text-base font-bold text-[#1C1917] mb-3">Alamat Pengiriman</h2>
            <div class="text-xs text-[#57534E] space-y-1 leading-relaxed">
              <p class="font-bold text-[#1C1917]">{{ detail.order.address_snapshot?.recipient }}</p>
              <p>{{ detail.order.address_snapshot?.address_text }}</p>
              <p>{{ detail.order.address_snapshot?.city }}</p>
              <p>{{ detail.order.address_snapshot?.phone }}</p>
            </div>
          </div>

          <!-- Info Kurir -->
          <div class="bg-white border border-[#E5DDD0] rounded-3xl p-6 shadow-sm">
            <h2 class="font-editorial text-base font-bold text-[#1C1917] mb-3">Kurir Simulasi</h2>
            <div class="text-xs text-[#57534E] space-y-1">
              <p class="font-bold text-[#1C1917]">{{ detail.order.shipping_method_snapshot?.name }}</p>
              <p>Estimasi: {{ detail.order.shipping_method_snapshot?.eta }}</p>
              <p>Biaya: {{ formatHalu(Number(detail.order.shipping_method_snapshot?.cost || 0)) }}</p>
            </div>
          </div>

          <!-- Aksi Buyer -->
          <div class="bg-white border border-[#E5DDD0] rounded-3xl p-6 space-y-3 shadow-sm">
            <h2 class="font-editorial text-base font-bold text-[#1C1917]">Aksi Pesanan</h2>

            <!-- Selesaikan pesanan (shipped / in_transit → completed) -->
            <button
              v-if="['shipped', 'in_transit'].includes(detail.order.status)"
              @click="completeOrder"
              :disabled="actionLoading"
              class="w-full bg-[#1C1917] hover:bg-[#332E2A] text-white py-3 rounded-full font-medium text-sm transition-colors shadow-xs disabled:opacity-50"
            >
              ✓ Konfirmasi Pesanan Diterima
            </button>

            <!-- Batalkan pesanan (hanya saat pending_confirmation) -->
            <template v-if="detail.order.status === 'pending_confirmation'">
              <div>
                <label class="block text-xs font-semibold text-[#57534E] mb-1.5">Alasan Pembatalan</label>
                <input
                  v-model="cancelReason"
                  type="text"
                  placeholder="Contoh: Salah pilih varian..."
                  class="w-full px-4 py-2.5 text-sm border border-[#DCD3C2] bg-[#FAF8F5] rounded-full outline-none focus:border-[#1C1917]"
                />
              </div>
              <button
                @click="cancelOrder"
                :disabled="actionLoading || !cancelReason"
                class="w-full bg-red-50 hover:bg-red-100 text-red-800 border border-red-200 py-2.5 rounded-full font-semibold text-xs transition-colors disabled:opacity-50"
              >
                Batalkan Pesanan
              </button>
            </template>

            <!-- Invoice -->
            <button
              type="button"
              @click="openInvoice"
              :disabled="actionLoading"
              class="w-full block text-center text-xs text-[#1C1917] hover:text-[#6B4423] font-semibold border border-[#DCD3C2] bg-[#FAF8F5] rounded-full py-2.5 hover:border-[#1C1917] transition-colors disabled:opacity-50"
            >
              Buka Invoice (Simulasi)
            </button>
          </div>

          <p
            v-if="actionMsg"
            class="text-xs rounded-2xl p-3.5 font-semibold"
            :class="
              actionErr
                ? 'bg-red-50 text-red-800 border border-red-200'
                : 'bg-white text-[#1C1917] border border-[#DCD3C2] shadow-sm'
            "
          >
            {{ actionMsg }}
          </p>
        </div>
      </div>
    </template>

    <!-- Modal Ulasan -->
    <div
      v-if="reviewItem"
      class="fixed inset-0 bg-black/50 backdrop-blur-xs flex items-center justify-center z-50 p-4"
    >
      <div class="bg-white border border-[#E5DDD0] rounded-3xl p-6 sm:p-7 max-w-md w-full space-y-4 shadow-xl">
        <div class="flex items-center justify-between border-b border-[#F4EFE6] pb-3">
          <h3 class="font-editorial text-lg font-bold text-[#1C1917]">Beri Ulasan Produk</h3>
          <button @click="reviewItem = null" class="text-[#78716C] hover:text-[#1C1917] text-sm font-bold">✕</button>
        </div>
        <p class="text-sm text-[#1C1917] font-semibold">{{ reviewItem.title_snapshot }}</p>
        <div>
          <label class="block text-xs font-semibold text-[#57534E] mb-2">Rating</label>
          <div class="flex gap-2">
            <button
              v-for="n in 5"
              :key="n"
              type="button"
              @click="reviewRating = n"
              class="text-2xl transition-transform hover:scale-110"
              :class="n <= reviewRating ? 'text-[#6B4423]' : 'text-[#DCD3C2]'"
            >
              ★
            </button>
          </div>
        </div>
        <div>
          <label class="block text-xs font-semibold text-[#57534E] mb-1.5">Ulasan Anda</label>
          <textarea
            v-model="reviewBody"
            rows="3"
            placeholder="Bagikan pengalaman belanja grosir Anda..."
            class="w-full px-4 py-2.5 text-sm border border-[#DCD3C2] bg-[#FAF8F5] rounded-2xl resize-none outline-none focus:border-[#1C1917]"
          />
        </div>
        <button
          @click="submitReview"
          :disabled="actionLoading || !reviewBody || reviewRating === 0"
          class="w-full bg-[#1C1917] hover:bg-[#332E2A] text-white py-3 rounded-full font-medium text-sm transition-colors disabled:opacity-50"
        >
          {{ actionLoading ? 'Mengirim...' : 'Kirim Ulasan' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { ApiEnvelope, OrderDetail, OrderItem } from '~/types/api'

const route = useRoute()
const config = useRuntimeConfig()
const authStore = useAuthStore()
const { request } = useApi()
const { formatHalu, formatDateWIB } = useFormat()

const orderId = String(route.params.id)
const loading = ref(true)
const detail = ref<OrderDetail | null>(null)
const actionLoading = ref(false)
const actionMsg = ref('')
const actionErr = ref(false)
const cancelReason = ref('')
const reviewItem = ref<OrderItem | null>(null)
const reviewRating = ref(5)
const reviewBody = ref('')

// Visualisasi Jalur Kurir Merpati Turbo
const routeSteps = [
  { key: 'pending_confirmation', label: 'Konfirmasi', sub: 'Menunggu toko' },
  { key: 'processing', label: 'Kemas Kardus', sub: 'Siap angkut' },
  { key: 'shipped', label: 'Merpati Turbo', sub: 'Dalam perjalanan' },
  { key: 'completed', label: 'Tiba', sub: 'Paket diterima' },
]

const activeStepIndex = computed(() => {
  const st = detail.value?.order.status || ''
  if (st === 'pending_confirmation') return 0
  if (st === 'processing') return 1
  if (st === 'shipped' || st === 'in_transit') return 2
  if (st === 'completed') return 3
  return -1
})

const routeProgressPercent = computed(() => {
  const st = detail.value?.order.status || ''
  if (st === 'pending_confirmation') return 14
  if (st === 'processing') return 42
  if (st === 'shipped') return 72
  if (st === 'in_transit') return 86
  if (st === 'completed') return 100
  return 0
})

const radarPingIndex = ref(0)
const radarPingText = ref('')

function pingCourierRadar() {
  const st = detail.value?.order.status || ''
  const city = detail.value?.order.address_snapshot?.city || 'Kota Tujuan'
  const storeName = detail.value?.order.store_name || 'Gudang Mitra'

  const messagesByStatus: Record<string, string[]> = {
    pending_confirmation: [
      `Admin gudang ${storeName} sedang menyeruput kopi sebelum mencetak resi.`,
      `Antrean dokumen manifest pesanan Anda berada di urutan teratas meja juragan.`,
    ],
    processing: [
      `Tim packing ${storeName} sedang melilitkan 7 lapis bubble wrap imajinasi.`,
      `Armada Kurir Merpati Turbo sedang memanaskan sayap di landasan gudang.`,
    ],
    shipped: [
      `Merpati Turbo melesat di ketinggian 1.200 meter menuju hub transit ${city}.`,
      `Paket terpantau melewati pos pemeriksaan awan kumulonimbus dengan aman.`,
    ],
    in_transit: [
      `Kurir lokal sedang menyusuri jalanan ${city} mencari pagar rumah Anda.`,
      `Estimasi jarak tinggal 3 tikungan dari alamat penerima.`,
    ],
    completed: [
      `Paket telah mendarat mulus dan ditandatangani di ${city}.`,
    ],
  }

  const pool = messagesByStatus[st] || ['Sinyal pelacakan aktif dan terpantau aman.']
  radarPingText.value = pool[radarPingIndex.value % pool.length]
  radarPingIndex.value += 1
}

onMounted(async () => {
  await loadOrder()
})

async function loadOrder() {
  loading.value = true
  try {
    const res = await request<OrderDetail>(`/orders/${orderId}`)
    detail.value = res.data
  } catch {
    detail.value = null
  } finally {
    loading.value = false
  }
}

async function completeOrder() {
  actionLoading.value = true
  actionMsg.value = ''
  try {
    await request(`/orders/${orderId}/complete`, { method: 'POST' })
    actionMsg.value = 'Pesanan berhasil dikonfirmasi selesai!'
    actionErr.value = false
    await loadOrder()
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    actionMsg.value = err.error?.message || 'Gagal mengkonfirmasi pesanan.'
    actionErr.value = true
  } finally {
    actionLoading.value = false
  }
}

async function openInvoice() {
  actionMsg.value = ''
  actionErr.value = false
  try {
    const htmlText = await $fetch<string>(`${config.public.apiBase}/orders/${orderId}/invoice?format=html`, {
      headers: authStore.accessToken ? { Authorization: `Bearer ${authStore.accessToken}` } : {},
      responseType: 'text',
    }).catch(async (err: { statusCode?: number }) => {
      if (err?.statusCode === 401 && (await authStore.refreshSession())) {
        return await $fetch<string>(`${config.public.apiBase}/orders/${orderId}/invoice?format=html`, {
          headers: authStore.accessToken ? { Authorization: `Bearer ${authStore.accessToken}` } : {},
          responseType: 'text',
        })
      }
      throw err
    })
    const blob = new Blob([htmlText], { type: 'text/html;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    window.open(url, '_blank', 'noopener')
    setTimeout(() => URL.revokeObjectURL(url), 60_000)
  } catch {
    actionMsg.value = 'Gagal membuka invoice.'
    actionErr.value = true
  }
}

async function cancelOrder() {
  if (!cancelReason.value) return
  actionLoading.value = true
  actionMsg.value = ''
  try {
    await request(`/orders/${orderId}/cancel`, {
      method: 'POST',
      body: { reason: cancelReason.value },
    })
    actionMsg.value = 'Pesanan berhasil dibatalkan.'
    actionErr.value = false
    await loadOrder()
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    actionMsg.value = err.error?.message || 'Gagal membatalkan pesanan.'
    actionErr.value = true
  } finally {
    actionLoading.value = false
  }
}

function openReview(item: OrderItem) {
  reviewItem.value = item
  reviewRating.value = 5
  reviewBody.value = ''
}

async function submitReview() {
  if (!reviewItem.value) return
  actionLoading.value = true
  try {
    await request('/reviews', {
      method: 'POST',
      body: {
        order_item_id: reviewItem.value.id,
        rating: reviewRating.value,
        body: reviewBody.value,
      },
    })
    reviewItem.value = null
    actionMsg.value = 'Ulasan berhasil dikirim!'
    actionErr.value = false
    await loadOrder()
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    actionMsg.value = err.error?.message || 'Gagal mengirim ulasan.'
    actionErr.value = true
  } finally {
    actionLoading.value = false
  }
}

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