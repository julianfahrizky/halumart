<template>
  <div class="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8 py-8 space-y-6">
    <div v-if="!authStore.isAuthenticated" class="bg-white border border-slate-200 rounded-2xl p-10 text-center space-y-4">
      <h1 class="text-2xl font-extrabold text-slate-900">Wishlist Saya</h1>
      <p class="text-slate-600 text-sm">Silakan masuk terlebih dahulu untuk melihat daftar produk favorit Anda.</p>
      <NuxtLink to="/login" class="inline-block bg-orange-600 text-white px-5 py-2.5 rounded-lg font-semibold text-sm">
        Masuk ke Akun
      </NuxtLink>
    </div>

    <template v-else>
      <div class="flex items-center justify-between">
        <h1 class="text-2xl font-extrabold text-slate-900">Wishlist Grosir</h1>
        <NuxtLink to="/products" class="text-xs font-semibold text-orange-600 hover:underline">Jelajahi Katalog →</NuxtLink>
      </div>

      <div v-if="loading" class="text-center py-12 text-slate-500 text-sm">Memuat wishlist...</div>

      <div v-else-if="items.length" class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-5">
        <div
          v-for="item in items"
          :key="item.id"
          class="bg-white border border-slate-200 rounded-xl overflow-hidden flex flex-col justify-between"
        >
          <NuxtLink :to="`/products/${item.slug}`" class="block">
            <div class="h-44 bg-slate-100 flex items-center justify-center text-slate-400 text-xs font-semibold">
              <img v-if="item.thumbnail" :src="item.thumbnail" :alt="item.title" class="w-full h-full object-cover" />
              <span v-else class="px-4 text-center">{{ item.category_name }}</span>
            </div>
            <div class="p-4 space-y-2">
              <span class="inline-block text-[11px] font-semibold bg-orange-50 text-orange-700 px-2 py-0.5 rounded">
                MOQ {{ item.moq }} pcs
              </span>
              <h2 class="font-bold text-slate-900 line-clamp-2 text-sm">{{ item.title }}</h2>
              <p class="text-orange-600 font-extrabold text-sm">{{ formatHalu(item.min_price) }}</p>
              <p class="text-xs text-slate-500">{{ item.store_name }} · {{ item.store_city }}</p>
            </div>
          </NuxtLink>
          <div class="px-4 pb-4 flex gap-2">
            <NuxtLink
              :to="`/products/${item.slug}`"
              class="flex-1 text-center text-xs bg-orange-600 hover:bg-orange-700 text-white py-2 rounded-lg font-semibold"
            >
              Lihat Produk
            </NuxtLink>
            <button
              type="button"
              @click="removeItem(item.id)"
              :disabled="removingId === item.id"
              class="text-xs px-3 py-2 rounded-lg border border-red-200 text-red-600 hover:bg-red-50 font-semibold disabled:opacity-50"
            >
              Hapus
            </button>
          </div>
        </div>
      </div>

      <div v-else class="bg-white border border-slate-200 rounded-2xl p-10 text-center space-y-4">
        <p class="text-4xl">♡</p>
        <p class="font-bold text-slate-900">Wishlist masih kosong</p>
        <p class="text-sm text-slate-500">Simpan produk grosir favorit Anda untuk dibeli nanti.</p>
        <NuxtLink to="/products" class="inline-block bg-orange-600 text-white px-5 py-2.5 rounded-lg font-semibold text-sm">
          Cari Produk
        </NuxtLink>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import type { ProductSummary } from '~/types/api'

const authStore = useAuthStore()
const { request } = useApi()
const { formatHalu } = useFormat()

const items = ref<ProductSummary[]>([])
const loading = ref(true)
const removingId = ref<string | null>(null)

onMounted(async () => {
  if (!authStore.isAuthenticated) {
    loading.value = false
    return
  }
  await fetchWishlist()
})

async function fetchWishlist() {
  loading.value = true
  try {
    const res = await request<ProductSummary[]>('/wishlist')
    items.value = res.data || []
  } catch {
    items.value = []
  } finally {
    loading.value = false
  }
}

async function removeItem(productId: string) {
  removingId.value = productId
  try {
    await request(`/wishlist/${productId}`, { method: 'DELETE' })
    items.value = items.value.filter((i) => i.id !== productId)
  } finally {
    removingId.value = null
  }
}
</script>
