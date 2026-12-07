<template>
  <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-10 sm:py-12 space-y-8">
    <!-- Header & Bilah Filter Editorial -->
    <div class="bg-white border border-[#E5DDD0] rounded-3xl p-6 sm:p-8 shadow-sm space-y-6">
      <div>
        <span class="inline-block bg-[#F4EFE6] text-[#78716C] text-[11px] font-bold uppercase tracking-widest px-3 py-1 rounded-full mb-2.5">
          Katalog Grosir
        </span>
        <h1 class="font-editorial text-2xl sm:text-3xl md:text-4xl font-bold text-[#1C1917]">
          Katalog Grosir HaluMart
        </h1>
        <p class="text-sm text-[#57534E] mt-1.5">
          .
        </p>
      </div>

      <div class="flex flex-wrap items-center gap-3 pt-2 border-t border-[#F4EFE6]">
        <input
          v-model="filter.q"
          @keyup.enter="applyFilter"
          type="text"
          placeholder="Cari produk simulasi..."
          class="flex-1 min-w-[200px] px-4 py-2.5 text-sm border border-[#DCD3C2] rounded-full bg-[#FAF8F5] text-[#1C1917] placeholder-[#A8A29E] outline-none focus:border-[#1C1917] transition-colors"
        />
        <select
          v-model="filter.category"
          @change="applyFilter"
          class="px-4 py-2.5 text-sm border border-[#DCD3C2] rounded-full bg-[#FAF8F5] text-[#1C1917] outline-none focus:border-[#1C1917] transition-colors"
        >
          <option value="">Semua Kategori</option>
          <option v-for="c in flatCategories" :key="c.id" :value="c.slug">{{ c.label }}</option>
        </select>
        <input
          v-model.number="filter.max_moq"
          @keyup.enter="applyFilter"
          type="number"
          min="1"
          placeholder="Maks MOQ"
          class="w-32 px-4 py-2.5 text-sm border border-[#DCD3C2] rounded-full bg-[#FAF8F5] text-[#1C1917] placeholder-[#A8A29E] outline-none focus:border-[#1C1917] transition-colors"
        />
        <select
          v-model="filter.sort"
          @change="applyFilter"
          class="px-4 py-2.5 text-sm border border-[#DCD3C2] rounded-full bg-[#FAF8F5] text-[#1C1917] outline-none focus:border-[#1C1917] transition-colors"
        >
          <option value="newest">Terbaru</option>
          <option value="bestselling">Terlaris</option>
          <option value="cheapest">Termurah</option>
        </select>
        <button
          @click="applyFilter"
          class="bg-[#1C1917] hover:bg-[#332E2A] text-white px-6 py-2.5 rounded-full text-sm font-medium transition-colors shadow-sm"
        >
          Terapkan Filter
        </button>
      </div>
    </div>

    <div v-if="pending" class="text-center py-16 text-[#57534E] text-sm">
      Memuat katalog produk...
    </div>

    <template v-else-if="res?.data?.length">
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6 sm:gap-7">
        <NuxtLink
          v-for="item in res.data"
          :key="item.id"
          :to="`/products/${item.slug}`"
          class="group bg-white border border-[#E5DDD0] rounded-2xl overflow-hidden shadow-sm hover:shadow-md transition-all duration-300 hover:-translate-y-1 flex flex-col"
        >
          <!-- Gambar Atas -->
          <div class="aspect-[16/10] bg-[#EAE2D3] flex items-center justify-center text-[#78716C] text-xs font-medium overflow-hidden">
            <img
              v-if="item.thumbnail"
              :src="item.thumbnail"
              :alt="item.title"
              class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-500"
            />
            <span v-else class="px-4 text-center font-editorial italic text-sm">{{ item.category_name }}</span>
          </div>

          <!-- Konten Kartu -->
          <div class="p-6 flex-1 flex flex-col justify-between space-y-4">
            <div>
              <span class="inline-block bg-[#F4EFE6] text-[#78716C] text-[10px] font-semibold uppercase tracking-wider px-2.5 py-1 rounded-full">
                {{ item.category_name }} · MOQ {{ item.moq }} PCS
              </span>
              <h2 class="font-editorial text-xl font-bold text-[#1C1917] mt-3 line-clamp-2 leading-snug group-hover:text-[#6B4423] transition-colors">
                {{ item.title }}
              </h2>
              <p class="text-xs text-[#57534E] mt-2">
                {{ item.store_name }} · {{ item.store_city }} · ★ {{ item.rating_avg.toFixed(1) }} ({{ item.rating_count }})
              </p>
            </div>

            <div class="pt-3 border-t border-[#F4EFE6] flex items-center justify-between gap-2">
              <p class="text-[#1C1917] font-bold text-base">
                {{ formatHalu(item.min_price) }}
                <span v-if="item.max_price > item.min_price" class="text-xs font-normal text-[#78716C]">
                  – {{ formatHalu(item.max_price) }}
                </span>
              </p>
              <span class="text-xs font-semibold text-[#6B4423] shrink-0 group-hover:translate-x-0.5 transition-transform">
                Detail →
              </span>
            </div>
          </div>
        </NuxtLink>
      </div>

      <!-- Pagination -->
      <div v-if="totalPages > 1" class="flex justify-center gap-2 pt-8">
        <button
          v-for="p in totalPages"
          :key="p"
          @click="goPage(p)"
          class="w-10 h-10 rounded-full text-sm font-semibold border transition-colors"
          :class="
            filter.page === p
              ? 'bg-[#1C1917] text-white border-[#1C1917]'
              : 'bg-white border-[#DCD3C2] text-[#44403C] hover:border-[#1C1917]'
          "
        >
          {{ p }}
        </button>
      </div>
    </template>

    <div v-else class="bg-white border border-[#E5DDD0] rounded-2xl p-12 text-center text-[#57534E] text-sm">
      Tidak ditemukan produk yang cocok dengan filter Anda.
    </div>
  </div>
</template>

<script setup lang="ts">
import type { Category, ProductSummary } from '~/types/api'

const route = useRoute()
const router = useRouter()
const { request } = useApi()
const { formatHalu } = useFormat()

const filter = reactive({
  q: String(route.query.q || ''),
  category: String(route.query.category || ''),
  max_moq: route.query.max_moq ? Number(route.query.max_moq) : undefined as number | undefined,
  sort: String(route.query.sort || 'newest'),
  page: Number(route.query.page || 1),
})

watch(
  () => route.query,
  (q) => {
    filter.q = String(q.q || '')
    filter.category = String(q.category || '')
    filter.max_moq = q.max_moq ? Number(q.max_moq) : undefined
    filter.sort = String(q.sort || 'newest')
    filter.page = Number(q.page || 1)
  }
)

const { data: catRes } = await useAsyncData('catalog-categories', () =>
  request<Category[]>('/categories')
)

const flatCategories = computed(() => {
  const out: { id: string; slug: string; label: string }[] = []
  for (const c of catRes.value?.data || []) {
    out.push({ id: c.id, slug: c.slug, label: c.name })
    for (const ch of c.children || []) {
      out.push({ id: ch.id, slug: ch.slug, label: `— ${ch.name}` })
    }
  }
  return out
})

const { data: res, pending } = await useAsyncData(
  'catalog-products',
  () =>
    request<ProductSummary[]>('/products', {
      query: {
        q: filter.q || undefined,
        category: filter.category || undefined,
        max_moq: filter.max_moq && filter.max_moq > 0 ? filter.max_moq : undefined,
        sort: filter.sort,
        page: filter.page,
        per_page: 20,
      },
    }),
  { watch: [() => route.query] }
)

const totalPages = computed(() => {
  if (!res.value?.meta) return 1
  return Math.max(1, Math.ceil(res.value.meta.total / res.value.meta.per_page))
})

function applyFilter() {
  filter.page = 1
  router.push({
    path: '/products',
    query: {
      ...(filter.q ? { q: filter.q } : {}),
      ...(filter.category ? { category: filter.category } : {}),
      ...(filter.max_moq && filter.max_moq > 0 ? { max_moq: filter.max_moq } : {}),
      sort: filter.sort,
    },
  })
}

function goPage(p: number) {
  filter.page = p
  router.push({
    path: '/products',
    query: {
      ...(filter.q ? { q: filter.q } : {}),
      ...(filter.category ? { category: filter.category } : {}),
      ...(filter.max_moq && filter.max_moq > 0 ? { max_moq: filter.max_moq } : {}),
      sort: filter.sort,
      page: p,
    },
  })
}
</script>