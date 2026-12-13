<template>
  <div class="min-h-screen flex flex-col bg-[#F4EFE6] text-[#1C1917] overflow-x-hidden">
    <!-- Banner Disclaimer Permanen -->
    <div class="no-print bg-[#1C1917] text-[#F4EFE6] text-[11px] sm:text-xs font-medium py-2 px-3 sm:px-4 text-center tracking-wide leading-snug">
      <span>Situs simulasi/parodi — tidak ada transaksi nyata, Saldo Halu tidak bernilai uang asli.</span>
      <NuxtLink to="/disclaimer" class="underline text-[#E7D8C5] ml-1.5 hover:text-white whitespace-nowrap">
        Baca Ketentuan
      </NuxtLink>
    </div>

    <!-- Header -->
    <header class="no-print bg-[#F4EFE6]/95 backdrop-blur-md border-b border-[#E5DDD0] sticky top-0 z-30">
      <div class="max-w-7xl mx-auto px-3 sm:px-6 lg:px-8 h-16 sm:h-20 flex items-center justify-between gap-3 sm:gap-5">
        <!-- Logo HaluMart -->
        <NuxtLink to="/" class="flex items-center gap-2.5 shrink-0 group">
          <img
            src="/logo-mark.png"
            alt="Logo HaluMart"
            class="h-10 w-10 sm:h-11 sm:w-11 object-contain mix-blend-multiply transition-transform duration-200 group-hover:scale-105"
          />
          <div class="leading-none">
            <div class="font-editorial text-xl sm:text-2xl font-bold tracking-tight">
              <span class="text-[#1C1917]">Halu</span><span class="text-[#8B5A2B]">Mart</span>
            </div>
            <span class="block text-[9px] font-semibold uppercase tracking-[0.22em] text-[#78716C] mt-0.5">
              Marketplace
            </span>
          </div>
        </NuxtLink>

        <!-- Search Bar Pill Lega (Desktop) -->
        <form @submit.prevent="submitSearch" class="hidden md:flex flex-1 max-w-xl mx-2">
          <div class="flex w-full rounded-full bg-white border border-[#E5DDD0] px-1.5 py-1 shadow-xs focus-within:border-[#1C1917] transition-colors">
            <input
              v-model="searchQuery"
              type="text"
              placeholder="Cari produk grosir, kardus roket, atau mitra toko..."
              class="w-full px-4 py-1.5 text-sm outline-none bg-transparent text-[#1C1917] placeholder-[#A8A29E]"
            />
            <button
              type="submit"
              class="bg-[#1C1917] hover:bg-[#332E2A] text-white px-5 py-1.5 rounded-full text-xs font-semibold transition-colors shrink-0"
            >
              Cari
            </button>
          </div>
        </form>

        <!-- Navigation Desktop & Aksi Cepat -->
        <nav class="flex items-center gap-1.5 sm:gap-2.5 text-xs sm:text-sm font-medium shrink-0">
          <NuxtLink
            to="/products"
            class="hidden sm:inline-block text-[#44403C] hover:text-[#1C1917] px-3 py-2 rounded-full hover:bg-[#EAE2D3]/70 transition-colors"
          >
            Katalog
          </NuxtLink>

          <template v-if="authStore.isAuthenticated">
            <!-- Keranjang -->
            <NuxtLink
              to="/cart"
              class="relative inline-flex items-center text-[#44403C] hover:text-[#1C1917] px-2.5 sm:px-3 py-2 rounded-full hover:bg-[#EAE2D3]/70 transition-colors"
            >
              <span>Keranjang</span>
              <span
                v-if="cartStore.totalItems > 0"
                class="ml-1.5 inline-flex items-center justify-center px-1.5 py-0.5 text-[10px] font-bold bg-[#1C1917] text-[#F4EFE6] rounded-full"
              >
                {{ cartStore.totalItems }}
              </span>
            </NuxtLink>

            <!-- Saldo Halu Pill -->
            <NuxtLink
              to="/wallet"
              class="inline-flex items-center gap-1.5 bg-white text-[#1C1917] border border-[#DCD3C2] px-3 sm:px-3.5 py-1.5 sm:py-2 rounded-full hover:border-[#1C1917] transition-colors shadow-2xs max-w-[135px] sm:max-w-none"
              title="Buka Dompet Halu"
            >
              <span class="w-2 h-2 rounded-full bg-[#6B4423] shrink-0"></span>
              <span class="font-semibold text-[11px] sm:text-xs truncate">{{ formatHalu(walletStore.balance) }}</span>
            </NuxtLink>

            <!-- Dropdown Akun (Desktop) -->
            <div ref="accountDropdownRef" class="relative hidden lg:block">
              <button
                type="button"
                @click="accountMenuOpen = !accountMenuOpen"
                class="inline-flex items-center gap-2 bg-[#FAF8F5] hover:bg-white text-[#1C1917] border border-[#DCD3C2] hover:border-[#1C1917] pl-2 pr-3.5 py-1.5 rounded-full transition-colors shadow-2xs"
              >
                <span class="w-6 h-6 rounded-full bg-[#1C1917] text-[#F4EFE6] text-[11px] font-bold flex items-center justify-center uppercase">
                  {{ (authStore.user?.name || 'U').charAt(0) }}
                </span>
                <span class="text-xs font-semibold max-w-[110px] truncate">{{ authStore.user?.name }}</span>
                <span class="text-[10px] text-[#78716C] transition-transform duration-200" :class="accountMenuOpen ? 'rotate-180' : ''">
                  ▼
                </span>
              </button>

              <!-- Panel Popover Dropdown -->
              <div
                v-if="accountMenuOpen"
                class="absolute right-0 mt-2.5 w-60 bg-white border border-[#E5DDD0] rounded-3xl shadow-xl py-2 z-50 text-xs"
              >
                <div class="px-4 py-2.5 border-b border-[#F4EFE6]">
                  <p class="font-bold text-[#1C1917] truncate">{{ authStore.user?.name }}</p>
                  <p class="text-[11px] text-[#78716C] truncate">{{ authStore.user?.email }}</p>
                </div>

                <div class="py-1.5 space-y-0.5 px-2">
                  <NuxtLink
                    to="/orders"
                    class="flex items-center justify-between px-3 py-2 rounded-xl text-[#44403C] hover:bg-[#FAF8F5] hover:text-[#1C1917] font-medium transition-colors"
                  >
                    <span>Pesanan Saya</span>
                    <span class="text-[#A8A29E]">→</span>
                  </NuxtLink>
                  <NuxtLink
                    to="/seller"
                    class="flex items-center justify-between px-3 py-2 rounded-xl text-[#44403C] hover:bg-[#FAF8F5] hover:text-[#1C1917] font-medium transition-colors"
                  >
                    <span>Toko Saya (Seller)</span>
                    <span class="text-[#A8A29E]">→</span>
                  </NuxtLink>
                  <NuxtLink
                    to="/seller/chat"
                    class="flex items-center justify-between px-3 py-2 rounded-xl text-[#44403C] hover:bg-[#FAF8F5] hover:text-[#1C1917] font-medium transition-colors"
                  >
                    <span>Chat Penjual</span>
                    <span
                      v-if="chatWs.unreadCount.value > 0"
                      class="inline-flex items-center justify-center min-w-[18px] h-[18px] px-1 text-[10px] font-bold bg-[#6B4423] text-white rounded-full"
                    >
                      {{ chatWs.unreadCount.value }}
                    </span>
                    <span v-else class="text-[#A8A29E]">→</span>
                  </NuxtLink>
                  <NuxtLink
                    to="/wishlist"
                    class="flex items-center justify-between px-3 py-2 rounded-xl text-[#44403C] hover:bg-[#FAF8F5] hover:text-[#1C1917] font-medium transition-colors"
                  >
                    <span>Wishlist</span>
                    <span class="text-[#A8A29E]">→</span>
                  </NuxtLink>
                  <NuxtLink
                    to="/notifications"
                    class="flex items-center justify-between px-3 py-2 rounded-xl text-[#44403C] hover:bg-[#FAF8F5] hover:text-[#1C1917] font-medium transition-colors"
                  >
                    <span>Notifikasi</span>
                    <span class="text-[#A8A29E]">→</span>
                  </NuxtLink>
                  <NuxtLink
                    to="/me/addresses"
                    class="flex items-center justify-between px-3 py-2 rounded-xl text-[#44403C] hover:bg-[#FAF8F5] hover:text-[#1C1917] font-medium transition-colors"
                  >
                    <span>Profil &amp; Alamat</span>
                    <span class="text-[#A8A29E]">→</span>
                  </NuxtLink>

                  <NuxtLink
                    v-if="authStore.isAdmin"
                    to="/admin"
                    class="flex items-center justify-between px-3 py-2 rounded-xl bg-[#F4EFE6] text-[#6B4423] hover:bg-[#EAE2D3] font-bold transition-colors mt-1"
                  >
                    <span>Panel Super Admin</span>
                    <span>★</span>
                  </NuxtLink>
                </div>

                <div class="pt-1.5 mt-1 border-t border-[#F4EFE6] px-2">
                  <button
                    type="button"
                    @click="handleLogout"
                    class="w-full text-left px-3 py-2 rounded-xl text-red-700 hover:bg-red-50 font-semibold transition-colors"
                  >
                    Keluar dari Akun
                  </button>
                </div>
              </div>
            </div>
          </template>

          <template v-else>
            <NuxtLink
              to="/login"
              class="text-[#44403C] hover:text-[#1C1917] px-3 py-2 rounded-full hover:bg-[#EAE2D3]/70 transition-colors"
            >
              Masuk
            </NuxtLink>
            <NuxtLink
              to="/register"
              class="hidden sm:inline-block bg-[#1C1917] hover:bg-[#332E2A] text-white px-5 py-2.5 rounded-full text-xs sm:text-sm font-medium transition-colors shadow-xs"
            >
              Daftar Gratis
            </NuxtLink>
          </template>

          <!-- Tombol Drawer Menu untuk HP & Tablet -->
          <button
            @click="mobileMenuOpen = !mobileMenuOpen"
            type="button"
            aria-label="Menu Navigasi"
            class="lg:hidden inline-flex items-center justify-center w-9 h-9 rounded-full border border-[#DCD3C2] bg-white text-[#1C1917] hover:border-[#1C1917] transition-colors shrink-0"
          >
            <span class="text-sm font-bold">{{ mobileMenuOpen ? '✕' : '☰' }}</span>
          </button>
        </nav>
      </div>

      <!-- Panel Drawer Mobile & Tablet -->
      <div v-if="mobileMenuOpen" class="lg:hidden bg-white border-t border-[#E5DDD0] px-4 py-5 space-y-4 shadow-md">
        <form @submit.prevent="submitSearch" class="flex w-full rounded-full bg-[#FAF8F5] border border-[#DCD3C2] px-1.5 py-1">
          <input
            v-model="searchQuery"
            type="text"
            placeholder="Cari produk grosir simulasi..."
            class="w-full px-3.5 py-1.5 text-sm outline-none bg-transparent text-[#1C1917] placeholder-[#A8A29E]"
          />
          <button
            type="submit"
            class="bg-[#1C1917] text-white px-4 py-1.5 rounded-full text-xs font-semibold shrink-0"
          >
            Cari
          </button>
        </form>

        <div class="grid grid-cols-2 gap-2 text-xs font-medium">
          <NuxtLink @click="mobileMenuOpen = false" to="/products" class="px-3.5 py-2.5 rounded-2xl bg-[#FAF8F5] border border-[#E5DDD0] text-[#1C1917]">
            Katalog Grosir
          </NuxtLink>
          <template v-if="authStore.isAuthenticated">
            <NuxtLink @click="mobileMenuOpen = false" to="/cart" class="px-3.5 py-2.5 rounded-2xl bg-[#FAF8F5] border border-[#E5DDD0] text-[#1C1917]">
              Keranjang ({{ cartStore.totalItems }})
            </NuxtLink>
            <NuxtLink @click="mobileMenuOpen = false" to="/orders" class="px-3.5 py-2.5 rounded-2xl bg-[#FAF8F5] border border-[#E5DDD0] text-[#1C1917]">
              Pesanan Saya
            </NuxtLink>
            <NuxtLink @click="mobileMenuOpen = false" to="/wallet" class="px-3.5 py-2.5 rounded-2xl bg-[#FAF8F5] border border-[#E5DDD0] text-[#1C1917]">
              Dompet Halu
            </NuxtLink>
            <NuxtLink @click="mobileMenuOpen = false" to="/wishlist" class="px-3.5 py-2.5 rounded-2xl bg-[#FAF8F5] border border-[#E5DDD0] text-[#1C1917]">
              Wishlist
            </NuxtLink>
            <NuxtLink @click="mobileMenuOpen = false" to="/notifications" class="px-3.5 py-2.5 rounded-2xl bg-[#FAF8F5] border border-[#E5DDD0] text-[#1C1917]">
              Notifikasi
            </NuxtLink>
            <NuxtLink @click="mobileMenuOpen = false" to="/seller" class="px-3.5 py-2.5 rounded-2xl bg-[#FAF8F5] border border-[#E5DDD0] text-[#1C1917]">
              Toko Saya
            </NuxtLink>
            <NuxtLink @click="mobileMenuOpen = false" to="/seller/chat" class="px-3.5 py-2.5 rounded-2xl bg-[#FAF8F5] border border-[#E5DDD0] text-[#1C1917] flex items-center justify-between">
              <span>Chat Penjual</span>
              <span
                v-if="chatWs.unreadCount.value > 0"
                class="inline-flex items-center justify-center min-w-[18px] h-[18px] px-1 text-[10px] font-bold bg-[#6B4423] text-white rounded-full"
              >
                {{ chatWs.unreadCount.value }}
              </span>
            </NuxtLink>
            <NuxtLink @click="mobileMenuOpen = false" to="/me/addresses" class="px-3.5 py-2.5 rounded-2xl bg-[#FAF8F5] border border-[#E5DDD0] text-[#1C1917]">
              Profil &amp; Alamat
            </NuxtLink>
            <NuxtLink
              v-if="authStore.isAdmin"
              @click="mobileMenuOpen = false"
              to="/admin"
              class="col-span-2 text-center px-3.5 py-2.5 rounded-full bg-[#6B4423] text-white font-semibold"
            >
              Panel Admin
            </NuxtLink>
          </template>
          <template v-else>
            <NuxtLink @click="mobileMenuOpen = false" to="/login" class="px-3.5 py-2.5 rounded-2xl bg-[#FAF8F5] border border-[#E5DDD0] text-[#1C1917] text-center">
              Masuk
            </NuxtLink>
            <NuxtLink @click="mobileMenuOpen = false" to="/register" class="col-span-2 text-center px-4 py-2.5 rounded-full bg-[#1C1917] text-white font-semibold">
              Daftar Gratis
            </NuxtLink>
          </template>
        </div>

        <div v-if="authStore.isAuthenticated" class="pt-3 border-t border-[#F4EFE6] flex items-center justify-between text-xs">
          <span class="font-semibold text-[#1C1917] truncate">Akun: {{ authStore.user?.name }}</span>
          <button
            @click="handleLogout"
            class="px-4 py-1.5 rounded-full border border-red-200 bg-red-50 text-red-800 font-semibold"
          >
            Keluar
          </button>
        </div>
      </div>
    </header>

    <!-- Main Content -->
    <main class="flex-1 w-full">
      <slot />
    </main>

    <!-- Footer -->
    <footer class="no-print bg-[#EAE2D3] text-[#44403C] border-t border-[#DCD3C2] mt-16 sm:mt-20 py-10 sm:py-12">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-8 text-sm">
        <div>
          <h3 class="font-editorial text-[#1C1917] font-bold text-lg mb-2.5">HaluMart (Simulasi B2B)</h3>
          <p class="text-[#57534E] leading-relaxed">
            Platform e-commerce parodi dengan mata uang fiktif Saldo Halu. Seluruh produk, kurir, dan transaksi bersifat simulasi.
          </p>
        </div>
        <div>
          <h3 class="font-editorial text-[#1C1917] font-bold text-lg mb-2.5">Navigasi Cepat</h3>
          <ul class="space-y-2 text-[#57534E]">
            <li><NuxtLink to="/products" class="hover:text-[#1C1917] transition-colors">Katalog Grosir</NuxtLink></li>
            <li><NuxtLink to="/wallet" class="hover:text-[#1C1917] transition-colors">Dompet Saldo Halu</NuxtLink></li>
            <li><NuxtLink to="/wishlist" class="hover:text-[#1C1917] transition-colors">Wishlist</NuxtLink></li>
            <li><NuxtLink to="/me/addresses" class="hover:text-[#1C1917] transition-colors">Profil &amp; Alamat</NuxtLink></li>
            <li><NuxtLink to="/disclaimer" class="hover:text-[#1C1917] transition-colors">Syarat &amp; Disclaimer</NuxtLink></li>
          </ul>
        </div>
        <div>
          <h3 class="font-editorial text-[#1C1917] font-bold text-lg mb-2.5">Batasan Legal</h3>
          <p class="text-[#57534E] leading-relaxed">
            Tidak berafiliasi dengan merek marketplace mana pun. Tidak ada pengumpulan data KTP, rekening bank, atau kartu kredit.
          </p>
        </div>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const walletStore = useWalletStore()
const cartStore = useCartStore()
const { formatHalu } = useFormat()
const chatWs = useSellerChatWs()

const searchQuery = ref('')
const mobileMenuOpen = ref(false)
const accountMenuOpen = ref(false)
const accountDropdownRef = ref<HTMLElement | null>(null)

watch(
  () => route.fullPath,
  () => {
    mobileMenuOpen.value = false
    accountMenuOpen.value = false
  }
)

function handleClickOutside(event: MouseEvent) {
  if (accountDropdownRef.value && !accountDropdownRef.value.contains(event.target as Node)) {
    accountMenuOpen.value = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
  if (authStore.isAuthenticated) {
    chatWs.refreshRooms()
    chatWs.connect()
  }
})

watch(
  () => authStore.isAuthenticated,
  (isAuth) => {
    if (isAuth) {
      chatWs.refreshRooms()
      chatWs.connect()
    } else {
      chatWs.disconnect()
    }
  }
)

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})

function submitSearch() {
  mobileMenuOpen.value = false
  accountMenuOpen.value = false
  router.push({ path: '/products', query: searchQuery.value ? { q: searchQuery.value } : {} })
}

async function handleLogout() {
  mobileMenuOpen.value = false
  accountMenuOpen.value = false
  chatWs.disconnect()
  await authStore.logout()
  cartStore.reset()
  router.push('/')
}
</script>