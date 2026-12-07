<template>
  <div class="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8 py-10 sm:py-12">
    <div v-if="productRes?.data" class="grid grid-cols-1 lg:grid-cols-12 gap-8">
      <!-- Galeri & Info Produk -->
      <div class="lg:col-span-7 space-y-6">
        <div class="bg-[#EAE2D3] border border-[#E5DDD0] rounded-3xl h-80 sm:h-96 flex items-center justify-center text-[#78716C] overflow-hidden shadow-sm">
          <img
            v-if="product.images.length"
            :src="product.images[0].url"
            :alt="product.title"
            class="w-full h-full object-cover"
          />
          <span v-else class="font-editorial italic text-base px-6 text-center">
            Gambar Produk Simulasi ({{ product.category.name }})
          </span>
        </div>

        <div class="bg-white border border-[#E5DDD0] rounded-3xl p-6 sm:p-8 space-y-3 shadow-sm">
          <h2 class="font-editorial text-xl font-bold text-[#1C1917]">Deskripsi Produk</h2>
          <p class="text-[#57534E] text-sm leading-relaxed whitespace-pre-line">{{ product.description }}</p>
        </div>

        <!-- Ulasan -->
        <div class="bg-white border border-[#E5DDD0] rounded-3xl p-6 sm:p-8 space-y-4 shadow-sm">
          <h2 class="font-editorial text-xl font-bold text-[#1C1917]">Ulasan Pembeli ({{ product.rating_count }})</h2>
          <div v-if="reviewsRes?.data?.length" class="space-y-4">
            <div v-for="rv in reviewsRes.data" :key="rv.id" class="border-b border-[#F4EFE6] pb-4 last:border-none last:pb-0">
              <div class="flex items-center justify-between text-xs text-[#78716C]">
                <span class="font-semibold text-[#1C1917]">{{ rv.user_name }}</span>
                <span class="font-medium text-[#6B4423]">★ {{ rv.rating }}/5</span>
              </div>
              <p class="text-sm text-[#44403C] mt-1.5 leading-relaxed">{{ rv.body }}</p>
            </div>
          </div>
          <p v-else class="text-sm text-[#78716C]">Belum ada ulasan untuk produk ini.</p>
        </div>
      </div>

      <!-- Panel Harga Bertingkat & Pilih Varian -->
      <div class="lg:col-span-5 space-y-5">
        <div class="bg-white border border-[#E5DDD0] rounded-3xl p-6 sm:p-8 space-y-6 sticky top-24 shadow-sm">
          <div>
            <span class="inline-block bg-[#F4EFE6] text-[#78716C] text-[10px] font-bold uppercase tracking-widest px-3 py-1 rounded-full">
              {{ product.category.name }}
            </span>
            <h1 class="font-editorial text-2xl sm:text-3xl font-bold text-[#1C1917] mt-3 leading-snug">
              {{ product.title }}
            </h1>
            <p class="text-xs text-[#57534E] mt-2.5">
              Toko: <span class="font-semibold text-[#1C1917]">{{ product.store.name }}</span> ({{ product.store.city }})
            </p>
          </div>

          <!-- Harga Bertingkat (B2B Wholesale Tiers) -->
          <div class="pt-4 border-t border-[#F4EFE6]">
            <h3 class="text-[11px] font-bold uppercase tracking-widest text-[#78716C] mb-3">
              Harga Grosir Bertingkat (MOQ: {{ product.moq }} pcs)
            </h3>
            <div class="grid grid-cols-3 gap-2.5">
              <div
                v-for="tier in product.price_tiers"
                :key="tier.id"
                class="border rounded-2xl p-3 text-center transition-colors"
                :class="
                  activeTier?.id === tier.id
                    ? 'border-[#1C1917] bg-[#F4EFE6]'
                    : 'border-[#E5DDD0] bg-[#FAF8F5]'
                "
              >
                <p class="text-[11px] text-[#57534E]">
                  {{ tier.max_qty ? `${tier.min_qty}–${tier.max_qty} pcs` : `${tier.min_qty}+ pcs` }}
                </p>
                <p class="text-sm font-bold text-[#1C1917] mt-1">{{ formatHalu(tier.price) }}</p>
              </div>
            </div>
          </div>

          <!-- Pilih Varian -->
          <div>
            <h3 class="text-[11px] font-bold uppercase tracking-widest text-[#78716C] mb-2.5">Pilih Varian</h3>
            <div class="flex flex-wrap gap-2">
              <button
                v-for="v in product.variants"
                :key="v.id"
                @click="selectedVariantId = v.id"
                class="px-4 py-2 rounded-full text-xs border font-medium transition-colors"
                :class="
                  selectedVariantId === v.id
                    ? 'border-[#1C1917] bg-[#1C1917] text-white'
                    : 'border-[#DCD3C2] bg-[#FAF8F5] text-[#44403C] hover:border-[#1C1917]'
                "
              >
                {{ v.name }} (Stok: {{ v.stock }})
              </button>
            </div>
          </div>

          <!-- Kalkulator Kuantitas -->
          <div>
            <label class="text-[11px] font-bold uppercase tracking-widest text-[#78716C] block mb-2.5">
              Kuantitas Pembelian
            </label>
            <div class="flex items-center gap-4">
              <input
                v-model.number="qty"
                type="number"
                :min="product.moq"
                class="w-28 px-4 py-2.5 border border-[#DCD3C2] bg-[#FAF8F5] rounded-full text-sm font-semibold text-[#1C1917] outline-none focus:border-[#1C1917]"
              />
              <div class="text-sm">
                <p class="text-xs text-[#78716C]">Estimasi Subtotal:</p>
                <p class="text-lg font-bold text-[#1C1917]">{{ formatHalu(estimatedSubtotal) }}</p>
              </div>
            </div>
            <p v-if="qty < product.moq" class="text-xs text-red-700 mt-2">
              Minimal pemesanan (MOQ) untuk produk ini adalah {{ product.moq }} pcs.
            </p>
          </div>

          <!-- Badge Hasil Nego Jika Sudah Deal -->
          <div
            v-if="agreedDeal"
            class="rounded-2xl bg-[#FAF8F5] border border-[#6B4423]/40 p-3.5 text-xs space-y-1"
          >
            <div class="flex items-center justify-between">
              <span class="font-bold text-[#6B4423] uppercase tracking-wider text-[10px]">
                ✓ Deal Partai Besar Aktif
              </span>
              <button
                type="button"
                @click="openNegoModal"
                class="text-[11px] underline text-[#57534E] hover:text-[#1C1917]"
              >
                Nego Ulang
              </button>
            </div>
            <p class="text-[#1C1917] font-medium">
              Target borongan <strong>{{ agreedDeal.qty }} pcs</strong> pada kesepakatan <strong>{{ formatHalu(agreedDeal.unitPrice) }}/pcs</strong>.
            </p>
            <p class="text-[11px] text-[#78716C]">
              Gunakan kode voucher <span class="font-mono font-bold text-[#1C1917]">HALU10</span> saat checkout untuk klaim potongan grosir!
            </p>
          </div>

          <!-- Tombol Aksi -->
          <div class="space-y-2.5 pt-2">
            <button
              @click="handleAddToCart"
              :disabled="cartStore.loading || qty < product.moq || !selectedVariantId"
              class="w-full bg-[#1C1917] hover:bg-[#332E2A] text-white py-3.5 rounded-full font-medium text-sm transition-colors shadow-sm disabled:opacity-50"
            >
              {{ cartStore.loading ? 'Menambahkan...' : '+ Tambah ke Keranjang Halu' }}
            </button>

            <div class="grid grid-cols-2 gap-2.5">
              <button
                @click="openNegoModal"
                type="button"
                class="bg-[#FAF8F5] hover:bg-[#F4EFE6] text-[#6B4423] border border-[#6B4423]/40 hover:border-[#6B4423] py-3 px-3 rounded-full font-semibold text-xs transition-colors"
              >
                Nego Partai Besar
              </button>
              <button
                @click="handleWishlist"
                type="button"
                class="bg-[#F4EFE6] hover:bg-[#EAE2D3] text-[#1C1917] border border-[#DCD3C2] py-3 px-3 rounded-full font-medium text-xs transition-colors"
              >
                {{ wishlisted ? '♥ Di Wishlist' : '♡ Wishlist' }}
              </button>
            </div>
          </div>

          <div
            v-if="actionMsg"
            class="rounded-2xl p-3.5 text-xs font-medium flex items-center justify-between gap-2"
            :class="
              actionErr
                ? 'bg-red-50 text-red-800 border border-red-200'
                : 'bg-[#F4EFE6] text-[#1C1917] border border-[#DCD3C2]'
            "
          >
            <span>{{ actionMsg }}</span>
            <NuxtLink v-if="!actionErr" to="/cart" class="font-bold underline text-[#6B4423] shrink-0">
              Lihat Keranjang
            </NuxtLink>
          </div>
        </div>
      </div>
    </div>

    <div v-else class="bg-white border border-[#E5DDD0] rounded-3xl p-12 text-center space-y-3 shadow-sm">
      <p class="font-editorial text-lg text-[#1C1917] font-bold">Produk tidak ditemukan.</p>
      <NuxtLink to="/products" class="inline-block text-sm font-medium text-[#6B4423] underline underline-offset-4">
        Kembali ke Katalog
      </NuxtLink>
    </div>

    <!-- Modal Interaktif Nego Partai Besar -->
    <div
      v-if="negoOpen && productRes?.data"
      class="fixed inset-0 bg-black/50 backdrop-blur-xs flex items-center justify-center z-50 p-4"
    >
      <div class="bg-white border border-[#E5DDD0] rounded-3xl max-w-lg w-full overflow-hidden shadow-xl flex flex-col max-h-[90vh]">
        <!-- Header Modal -->
        <div class="px-6 py-4 bg-[#FAF8F5] border-b border-[#E5DDD0] flex items-center justify-between">
          <div class="flex items-center gap-3">
            <div class="w-10 h-10 rounded-2xl bg-[#1C1917] text-[#F4EFE6] font-editorial italic font-bold flex items-center justify-center text-lg">
              {{ product.store.name.charAt(0).toUpperCase() }}
            </div>
            <div>
              <span class="inline-block text-[10px] font-bold uppercase tracking-wider text-[#6B4423]">
                Meja Negosiasi B2B
              </span>
              <h3 class="font-editorial text-base font-bold text-[#1C1917] leading-tight">
                Juragan {{ product.store.name }}
              </h3>
            </div>
          </div>
          <button
            type="button"
            @click="negoOpen = false"
            class="w-8 h-8 rounded-full bg-white border border-[#DCD3C2] text-[#57534E] hover:text-[#1C1917] text-xs font-bold"
          >
            ✕
          </button>
        </div>

        <!-- Area Chat Negosiasi -->
        <div ref="chatContainerRef" class="p-5 space-y-3.5 overflow-y-auto flex-1 bg-[#FAF8F5]/60 min-h-[220px] max-h-[320px]">
          <div
            v-for="(msg, index) in negoMessages"
            :key="index"
            class="flex flex-col"
            :class="msg.sender === 'buyer' ? 'items-end' : 'items-start'"
          >
            <div
              class="max-w-[85%] rounded-2xl px-4 py-3 text-xs leading-relaxed shadow-2xs"
              :class="
                msg.sender === 'buyer'
                  ? 'bg-[#1C1917] text-white rounded-br-sm'
                  : 'bg-white border border-[#E5DDD0] text-[#1C1917] rounded-bl-sm'
              "
            >
              <p>{{ msg.text }}</p>

              <!-- Kartu Tawaran Balik / Deal dari Juragan -->
              <div
                v-if="msg.offer"
                class="mt-2.5 pt-2.5 border-t border-[#F4EFE6] flex items-center justify-between gap-3"
              >
                <div>
                  <span class="block text-[10px] text-[#78716C]">{{ msg.offer.label }}</span>
                  <span class="font-bold text-sm text-[#6B4423]">
                    {{ msg.offer.qty }} pcs × {{ formatHalu(msg.offer.unitPrice) }}
                  </span>
                </div>
                <button
                  type="button"
                  @click="acceptNegoOffer(msg.offer.qty, msg.offer.unitPrice)"
                  class="bg-[#1C1917] hover:bg-[#6B4423] text-white text-[11px] font-semibold px-3.5 py-1.5 rounded-full transition-colors shrink-0"
                >
                  Ambil Deal
                </button>
              </div>
            </div>
            <span class="text-[10px] text-[#A8A29E] mt-1 px-1">
              {{ msg.sender === 'buyer' ? 'Anda' : 'Juragan Gudang' }}
            </span>
          </div>

          <!-- Indikator Mengetik -->
          <div v-if="juraganTyping" class="flex items-start">
            <div class="bg-white border border-[#E5DDD0] rounded-2xl rounded-bl-sm px-4 py-2.5 text-xs text-[#78716C] italic">
              Juragan sedang menghitung pakai sempoa emas...
            </div>
          </div>
        </div>

        <!-- Form Input Tawaran -->
        <form @submit.prevent="submitNegoOffer" class="p-5 bg-white border-t border-[#E5DDD0] space-y-3">
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-[11px] font-semibold text-[#57534E] mb-1">
                Jumlah Borongan (min. {{ minBulkQty }} pcs)
              </label>
              <input
                v-model.number="negoQty"
                type="number"
                :min="minBulkQty"
                required
                class="w-full px-3.5 py-2 border border-[#DCD3C2] bg-[#FAF8F5] rounded-full text-xs font-semibold text-[#1C1917] outline-none focus:border-[#1C1917]"
              />
            </div>
            <div>
              <label class="block text-[11px] font-semibold text-[#57534E] mb-1">
                Tawar Harga / pcs (Rp Halu)
              </label>
              <input
                v-model.number="negoPrice"
                type="number"
                min="1"
                required
                class="w-full px-3.5 py-2 border border-[#DCD3C2] bg-[#FAF8F5] rounded-full text-xs font-semibold text-[#1C1917] outline-none focus:border-[#1C1917]"
              />
            </div>
          </div>

          <div class="flex items-center justify-between gap-3 pt-1">
            <p class="text-[11px] text-[#78716C]">
              Total tawaran: <strong class="text-[#1C1917]">{{ formatHalu(Math.max(negoQty, 0) * Math.max(negoPrice, 0)) }}</strong>
            </p>
            <button
              type="submit"
              :disabled="juraganTyping"
              class="bg-[#1C1917] hover:bg-[#332E2A] text-white px-5 py-2.5 rounded-full text-xs font-semibold transition-colors disabled:opacity-50"
            >
              Kirim Tawaran →
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { ApiEnvelope, ProductDetail, ProductSummary, Review } from '~/types/api'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const cartStore = useCartStore()
const { request } = useApi()
const { formatHalu } = useFormat()

const slug = String(route.params.slug)

const { data: productRes } = await useAsyncData(`product-${slug}`, () =>
  request<ProductDetail>(`/products/${slug}`)
)

const product = computed(() => productRes.value!.data)

const { data: reviewsRes } = await useAsyncData(`reviews-${slug}`, () =>
  productRes.value?.data
    ? request<Review[]>(`/products/${productRes.value.data.id}/reviews`)
    : Promise.resolve({ success: true, data: [], meta: null, error: null })
)

const selectedVariantId = ref(productRes.value?.data?.variants[0]?.id ?? '')
const qty = ref(productRes.value?.data?.moq ?? 1)
const actionMsg = ref('')
const actionErr = ref(false)
const wishlisted = ref(false)

onMounted(async () => {
  if (authStore.isAuthenticated && productRes.value?.data?.id) {
    try {
      const wl = await request<ProductSummary[]>('/wishlist')
      wishlisted.value = (wl.data || []).some((p) => p.id === productRes.value!.data.id)
    } catch {
      // ignore
    }
  }
})

const activeTier = computed(() => {
  const tiers = product.value?.price_tiers || []
  return tiers.find((t) => qty.value >= t.min_qty && (t.max_qty === null || qty.value <= t.max_qty)) ?? tiers[0]
})

const lowestTierPrice = computed(() => {
  const tiers = product.value?.price_tiers || []
  if (!tiers.length) return 0
  return Math.min(...tiers.map((t) => t.price))
})

const estimatedSubtotal = computed(() => {
  const unitPrice = activeTier.value?.price ?? 0
  return unitPrice * Math.max(qty.value, 0)
})

// --- Fitur Interaktif Nego Partai Besar ---
interface NegoMessage {
  sender: 'buyer' | 'juragan'
  text: string
  offer?: {
    label: string
    qty: number
    unitPrice: number
  }
}

const negoOpen = ref(false)
const juraganTyping = ref(false)
const chatContainerRef = ref<HTMLElement | null>(null)
const negoMessages = ref<NegoMessage[]>([])
const agreedDeal = ref<{ qty: number; unitPrice: number } | null>(null)

const minBulkQty = computed(() => Math.max((product.value?.moq || 1) * 2, 10))
const negoQty = ref(50)
const negoPrice = ref(0)

function scrollChatToBottom() {
  nextTick(() => {
    if (chatContainerRef.value) {
      chatContainerRef.value.scrollTop = chatContainerRef.value.scrollHeight
    }
  })
}

function openNegoModal() {
  const baseQty = Math.max(qty.value, minBulkQty.value)
  const basePrice = lowestTierPrice.value || 10000
  negoQty.value = baseQty
  negoPrice.value = Math.max(Math.round(basePrice * 0.85), 1)

  if (negoMessages.value.length === 0) {
    negoMessages.value = [
      {
        sender: 'juragan',
        text: `Halo Bos! Selamat datang di meja nego ${product.value.store.name}. Harga tier terendah kami saat ini ${formatHalu(basePrice)}/pcs. Mau borong berapa banyak nih?`,
      },
    ]
  }
  negoOpen.value = true
  scrollChatToBottom()
}

function submitNegoOffer() {
  if (juraganTyping.value) return
  const offerQty = Math.max(negoQty.value, 1)
  const offerPrice = Math.max(negoPrice.value, 1)
  const floorPrice = lowestTierPrice.value || 10000

  negoMessages.value.push({
    sender: 'buyer',
    text: `Juragan, saya mau angkut partai besar ${offerQty} pcs di harga ${formatHalu(offerPrice)}/pcs. Bisa jalan?`,
  })
  scrollChatToBottom()

  juraganTyping.value = true
  setTimeout(() => {
    juraganTyping.value = false

    if (offerQty < minBulkQty.value) {
      negoMessages.value.push({
        sender: 'juragan',
        text: `Waduh Bos, ${offerQty} pcs mah masih hitungan eceran gudang. Minimal borong ${minBulkQty.value} pcs baru bisa kita nego harga khusus!`,
      })
    } else if (offerPrice >= floorPrice) {
      negoMessages.value.push({
        sender: 'juragan',
        text: `Haha Bos ini dermawan sekali! Harga ${formatHalu(offerPrice)}/pcs mah sudah masuk tier grosir normal kami tanpa perlu nego. Langsung sikat aja!`,
        offer: {
          label: 'Harga Grosir Langsung',
          qty: offerQty,
          unitPrice: floorPrice,
        },
      })
    } else if (offerPrice < floorPrice * 0.65) {
      const counterPrice = Math.max(Math.round(floorPrice * 0.82), 1)
      negoMessages.value.push({
        sender: 'juragan',
        text: `Ampun Bos, kalau ${formatHalu(offerPrice)}/pcs tukang kardus saya bisa mogok kerja! Mentok paling manis saya kasih di ${formatHalu(counterPrice)}/pcs untuk ${offerQty} pcs. Gimana?`,
        offer: {
          label: 'Penawaran Balik Juragan',
          qty: offerQty,
          unitPrice: counterPrice,
        },
      })
    } else {
      negoMessages.value.push({
        sender: 'juragan',
        text: `Cocok Bos! Karena ngambil partai besar ${offerQty} pcs, deal di angka ${formatHalu(offerPrice)}/pcs! Silakan klik Ambil Deal untuk mengisi kuantitas pesanan.`,
        offer: {
          label: 'Kesepakatan Partai Besar',
          qty: offerQty,
          unitPrice: offerPrice,
        },
      })
    }
    scrollChatToBottom()
  }, 650)
}

function acceptNegoOffer(dealQty: number, dealPrice: number) {
  qty.value = dealQty
  agreedDeal.value = { qty: dealQty, unitPrice: dealPrice }
  negoOpen.value = false
  actionErr.value = false
  actionMsg.value = `Kuantitas borongan ${dealQty} pcs diterapkan! Klik Tambah ke Keranjang Halu.`
}

async function handleAddToCart() {
  if (!authStore.isAuthenticated) {
    router.push('/login')
    return
  }
  actionMsg.value = ''
  actionErr.value = false
  try {
    await cartStore.addItem(selectedVariantId.value, qty.value)
    actionMsg.value = 'Produk berhasil ditambahkan ke Keranjang Halu!'
  } catch (e: unknown) {
    const apiErr = e as ApiEnvelope<null>
    actionErr.value = true
    actionMsg.value = apiErr.error?.message || 'Gagal menambahkan ke keranjang.'
  }
}

async function handleWishlist() {
  if (!authStore.isAuthenticated) {
    router.push('/login')
    return
  }
  try {
    if (wishlisted.value) {
      await request(`/wishlist/${product.value.id}`, { method: 'DELETE' })
      wishlisted.value = false
    } else {
      await request(`/wishlist/${product.value.id}`, { method: 'POST' })
      wishlisted.value = true
    }
  } catch (e: unknown) {
    const apiErr = e as ApiEnvelope<null>
    actionErr.value = true
    actionMsg.value = apiErr.error?.message || 'Gagal memperbarui wishlist.'
  }
}
</script>