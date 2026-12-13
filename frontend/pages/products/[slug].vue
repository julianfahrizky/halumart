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

          <!-- Tombol Aksi -->
          <div class="space-y-2.5 pt-2">
            <button
              @click="handleAddToCart"
              :disabled="cartStore.loading || qty < product.moq || !selectedVariantId"
              class="w-full bg-[#1C1917] hover:bg-[#332E2A] text-white py-3.5 rounded-full font-medium text-sm transition-colors shadow-sm disabled:opacity-50"
            >
              {{ cartStore.loading ? 'Menambahkan...' : '+ Tambah ke Keranjang Halu' }}
            </button>

            <div class="grid gap-2.5" :class="isOwnStore ? 'grid-cols-1' : 'grid-cols-2'">
              <button
                v-if="!isOwnStore"
                @click="handleChatSeller"
                :disabled="chatLoading"
                type="button"
                class="bg-[#FAF8F5] hover:bg-[#F4EFE6] text-[#6B4423] border border-[#6B4423]/40 hover:border-[#6B4423] py-3 px-3 rounded-full font-semibold text-xs transition-colors disabled:opacity-50"
              >
                {{ chatLoading ? 'Membuka Chat...' : 'Chat Penjual' }}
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

          <!-- Notifikasi jika user belum memiliki toko untuk Chat Penjual -->
          <div
            v-if="needStoreNotice"
            class="rounded-2xl bg-[#FAF8F5] border border-[#6B4423]/40 p-3.5 text-xs space-y-2"
          >
            <p class="text-[#1C1917] font-semibold">Khusus Mitra Penjual (Seller-to-Seller)</p>
            <p class="text-[#57534E] leading-relaxed">
              Anda perlu membuka toko terlebih dahulu untuk dapat menggunakan fitur Chat Penjual secara real-time.
            </p>
            <NuxtLink
              to="/seller"
              class="inline-block bg-[#1C1917] hover:bg-[#332E2A] text-white px-4 py-2 rounded-full text-[11px] font-semibold transition-colors"
            >
              Buka Toko Sekarang →
            </NuxtLink>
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
  </div>
</template>

<script setup lang="ts">
import type { ApiEnvelope, ProductDetail, ProductSummary, Review, Store } from '~/types/api'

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
const myStoreId = ref<string | null>(null)
const chatLoading = ref(false)
const needStoreNotice = ref(false)

const isOwnStore = computed(() => Boolean(myStoreId.value && productRes.value?.data?.store?.id === myStoreId.value))

onMounted(async () => {
  if (authStore.isAuthenticated && productRes.value?.data?.id) {
    try {
      const wl = await request<ProductSummary[]>('/wishlist')
      wishlisted.value = (wl.data || []).some((p) => p.id === productRes.value!.data.id)
    } catch {
      // ignore
    }
    try {
      const st = await request<Store>('/seller/store')
      myStoreId.value = st.data?.id ?? null
    } catch {
      myStoreId.value = null
    }
  }
})

const activeTier = computed(() => {
  const tiers = product.value?.price_tiers || []
  return tiers.find((t) => qty.value >= t.min_qty && (t.max_qty === null || qty.value <= t.max_qty)) ?? tiers[0]
})

const estimatedSubtotal = computed(() => {
  const unitPrice = activeTier.value?.price ?? 0
  return unitPrice * Math.max(qty.value, 0)
})

async function handleChatSeller() {
  if (!authStore.isAuthenticated) {
    router.push('/login')
    return
  }
  needStoreNotice.value = false
  actionMsg.value = ''
  actionErr.value = false
  chatLoading.value = true
  try {
    const res = await request<{ room_id: string }>('/seller/chats', {
      method: 'POST',
      body: { target_store_id: product.value.store.id },
    })
    router.push({
      path: '/seller/chat',
      query: {
        room: res.data.room_id,
        productId: product.value.id,
        productTitle: product.value.title,
        productSlug: product.value.slug,
      },
    })
  } catch (e: unknown) {
    const apiErr = e as ApiEnvelope<null>
    if (apiErr.error?.code === 'STORE_REQUIRED') {
      needStoreNotice.value = true
    } else {
      actionErr.value = true
      actionMsg.value = apiErr.error?.message || 'Gagal membuka chat penjual.'
    }
  } finally {
    chatLoading.value = false
  }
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