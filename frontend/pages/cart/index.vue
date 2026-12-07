<template>
  <div class="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8 py-10 sm:py-12">
    <div v-if="!authStore.isAuthenticated" class="bg-white border border-[#E5DDD0] rounded-3xl p-10 sm:p-12 text-center space-y-4 shadow-sm">
      <span class="inline-block bg-[#F4EFE6] text-[#78716C] text-[11px] font-bold uppercase tracking-widest px-3 py-1 rounded-full">
        Akses Keranjang
      </span>
      <h1 class="font-editorial text-2xl sm:text-3xl font-bold text-[#1C1917]">Keranjang Halu</h1>
      <p class="text-[#57534E] text-sm max-w-md mx-auto">
        Silakan masuk terlebih dahulu untuk melihat dan mengelola keranjang belanja simulasi Anda.
      </p>
      <div class="pt-2">
        <NuxtLink to="/login" class="inline-block bg-[#1C1917] hover:bg-[#332E2A] text-white px-6 py-3 rounded-full font-medium text-sm transition-colors">
          Masuk ke Akun
        </NuxtLink>
      </div>
    </div>

    <template v-else>
      <div class="flex flex-wrap items-end justify-between gap-4 mb-8">
        <div>
          <span class="text-[11px] font-bold uppercase tracking-widest text-[#78716C]">Daftar Belanja</span>
          <h1 class="font-editorial text-2xl sm:text-3xl font-bold text-[#1C1917] mt-1">Keranjang Halu</h1>
        </div>
        <span class="bg-white border border-[#E5DDD0] text-[#57534E] text-xs font-semibold px-3.5 py-1.5 rounded-full">
          {{ cartStore.totalItems }} item dipilih
        </span>
      </div>

      <!-- Empty cart -->
      <div v-if="!cartStore.cart?.stores?.length" class="bg-white border border-[#E5DDD0] rounded-3xl p-12 text-center space-y-4 shadow-sm">
        <span class="inline-block bg-[#F4EFE6] text-[#78716C] text-[11px] font-bold uppercase tracking-widest px-3 py-1 rounded-full">
          Kosong
        </span>
        <p class="font-editorial text-2xl font-bold text-[#1C1917]">Keranjang Halu masih kosong</p>
        <p class="text-sm text-[#57534E]">Belum ada produk grosir simulasi yang kamu pilih.</p>
        <div class="pt-2">
          <NuxtLink to="/products" class="inline-block bg-[#1C1917] hover:bg-[#332E2A] text-white px-6 py-3 rounded-full font-medium text-sm transition-colors">
            Jelajahi Katalog Grosir
          </NuxtLink>
        </div>
      </div>

      <div v-else class="grid grid-cols-1 lg:grid-cols-12 gap-7">
        <!-- Cart items per toko -->
        <div class="lg:col-span-8 space-y-5">
          <div
            v-for="group in cartStore.cart.stores"
            :key="group.store_id"
            class="bg-white border border-[#E5DDD0] rounded-3xl overflow-hidden shadow-sm"
          >
            <div class="flex items-center gap-2 px-6 py-4 border-b border-[#F4EFE6] bg-[#FAF8F5]">
              <span class="font-editorial text-base font-bold text-[#1C1917]">{{ group.store_name }}</span>
              <span class="text-xs text-[#78716C]">· {{ group.store_city }}</span>
              <span
                v-if="group.is_self_owned"
                class="ml-auto text-[11px] bg-[#F4EFE6] text-[#6B4423] border border-[#DCD3C2] px-2.5 py-0.5 rounded-full font-semibold"
              >
                Toko Sendiri
              </span>
            </div>

            <div class="divide-y divide-[#F4EFE6]">
              <div v-for="item in group.items" :key="item.id" class="flex flex-col sm:flex-row sm:items-start gap-4 p-6">
                <div class="flex items-start gap-4 flex-1 min-w-0">
                  <!-- Checkbox pilih item -->
                  <input
                    type="checkbox"
                    :checked="item.selected"
                    :disabled="!item.is_available || group.is_self_owned || cartStore.loading"
                    @change="cartStore.updateItem(item.id, { selected: !item.selected })"
                    class="mt-1.5 w-4 h-4 accent-[#1C1917] rounded cursor-pointer"
                  />

                  <!-- Thumbnail -->
                  <div class="w-16 h-16 sm:w-20 sm:h-20 rounded-2xl bg-[#EAE2D3] border border-[#E5DDD0] flex items-center justify-center shrink-0 overflow-hidden">
                    <img v-if="item.thumbnail" :src="item.thumbnail" :alt="item.variant_name" class="w-full h-full object-cover" />
                    <span v-else class="font-editorial italic text-[#78716C] text-xs text-center px-1.5">{{ item.title.slice(0, 15) }}</span>
                  </div>

                  <!-- Info -->
                  <div class="flex-1 min-w-0">
                    <NuxtLink
                      :to="`/products/${item.product_slug}`"
                      class="font-editorial font-bold text-[#1C1917] text-base hover:text-[#6B4423] line-clamp-2 transition-colors"
                    >
                      {{ item.title }}
                    </NuxtLink>
                    <p class="text-xs text-[#57534E] mt-1">Varian: {{ item.variant_name }} · SKU: {{ item.sku }}</p>
                    <p v-if="!item.is_available" class="text-xs text-red-700 font-semibold mt-1.5">
                      ⚠ {{ item.issue || 'Produk tidak tersedia' }}
                    </p>
                    <p v-else class="text-xs text-[#78716C] mt-1">Stok: {{ item.stock }} · MOQ: {{ item.moq }} pcs</p>
                  </div>
                </div>

                <!-- Harga & Qty -->
                <div class="flex sm:flex-col items-center sm:items-end justify-between sm:justify-start gap-2 shrink-0 pl-8 sm:pl-0">
                  <div class="sm:text-right">
                    <p class="font-bold text-[#1C1917] text-base">{{ formatHalu(item.subtotal) }}</p>
                    <p class="text-xs text-[#78716C]">{{ formatHalu(item.unit_price) }}/pcs</p>
                  </div>
                  <div class="flex items-center gap-1.5 mt-1">
                    <button
                      @click="changeQty(item, item.qty - 1)"
                      :disabled="item.qty <= item.moq || cartStore.loading"
                      class="w-7 h-7 rounded-full border border-[#DCD3C2] bg-[#FAF8F5] text-xs font-bold text-[#1C1917] hover:border-[#1C1917] disabled:opacity-40 transition-colors"
                    >−</button>
                    <span class="text-sm font-semibold w-9 text-center text-[#1C1917]">{{ item.qty }}</span>
                    <button
                      @click="changeQty(item, item.qty + 1)"
                      :disabled="item.qty >= item.stock || cartStore.loading"
                      class="w-7 h-7 rounded-full border border-[#DCD3C2] bg-[#FAF8F5] text-xs font-bold text-[#1C1917] hover:border-[#1C1917] disabled:opacity-40 transition-colors"
                    >+</button>
                    <button
                      @click="cartStore.removeItem(item.id)"
                      :disabled="cartStore.loading"
                      class="ml-2 text-[#78716C] hover:text-red-700 text-xs font-medium transition-colors"
                    >Hapus</button>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Ringkasan & Checkout -->
        <div class="lg:col-span-4 space-y-5">
          <div class="bg-white border border-[#E5DDD0] rounded-3xl p-6 sm:p-7 space-y-5 sticky top-24 shadow-sm">
            <h2 class="font-editorial text-xl font-bold text-[#1C1917]">Ringkasan Pesanan</h2>

            <div class="space-y-2 text-sm">
              <div class="flex justify-between">
                <span class="text-[#57534E]">Subtotal terpilih</span>
                <span class="font-semibold text-[#1C1917]">{{ formatHalu(cartStore.selectedSubtotal) }}</span>
              </div>
              <div class="flex justify-between text-[#78716C] text-xs">
                <span>Ongkos kirim dihitung saat checkout</span>
              </div>
            </div>

            <div class="border-t border-[#F4EFE6] pt-4">
              <div class="flex justify-between font-bold text-base">
                <span class="text-[#1C1917]">Total Sementara</span>
                <span class="text-[#1C1917]">{{ formatHalu(cartStore.selectedSubtotal) }}</span>
              </div>
            </div>

            <button
              @click="goCheckout"
              :disabled="cartStore.selectedSubtotal === 0 || checkoutLoading"
              class="w-full bg-[#1C1917] hover:bg-[#332E2A] text-white py-3.5 rounded-full font-medium text-sm transition-colors shadow-sm disabled:opacity-50"
            >
              {{ checkoutLoading ? 'Memproses...' : 'Lanjut ke Checkout →' }}
            </button>

            <div
              v-if="checkoutError && !previewData"
              class="text-xs text-red-800 font-medium bg-red-50 border border-red-200 rounded-2xl p-3 space-y-1.5"
            >
              <p>{{ checkoutError }}</p>
              <NuxtLink v-if="addresses.length === 0" to="/me/addresses" class="inline-block text-[#6B4423] font-bold underline">
                Kelola / Tambah Alamat Pengiriman →
              </NuxtLink>
            </div>

            <NuxtLink to="/products" class="block text-center text-xs text-[#6B4423] hover:text-[#1C1917] underline underline-offset-4 font-medium">
              + Tambah Produk Lain
            </NuxtLink>
          </div>

          <!-- Preview Checkout Modal -->
          <div v-if="previewData" class="bg-white border border-[#E5DDD0] rounded-3xl p-6 sm:p-7 space-y-5 shadow-sm">
            <div class="flex items-center justify-between border-b border-[#F4EFE6] pb-3">
              <h2 class="font-editorial text-lg font-bold text-[#1C1917]">Preview Checkout</h2>
              <button @click="previewData = null" class="text-[#78716C] hover:text-[#1C1917] text-xs font-medium">✕ Tutup</button>
            </div>

            <!-- Pilih Alamat -->
            <div>
              <label class="block text-[11px] font-bold uppercase tracking-widest text-[#78716C] mb-2">Alamat Pengiriman</label>
              <div v-if="addresses.length" class="space-y-2">
                <label
                  v-for="addr in addresses"
                  :key="addr.id"
                  class="flex items-start gap-2.5 p-3.5 border rounded-2xl cursor-pointer text-xs transition-colors"
                  :class="selectedAddressId === addr.id ? 'border-[#1C1917] bg-[#F4EFE6]' : 'border-[#E5DDD0] bg-[#FAF8F5]'"
                >
                  <input type="radio" v-model="selectedAddressId" :value="addr.id" class="mt-0.5 accent-[#1C1917]" />
                  <div>
                    <p class="font-semibold text-[#1C1917]">{{ addr.label }} — {{ addr.recipient }}</p>
                    <p class="text-[#57534E] mt-0.5">{{ addr.address_text }}, {{ addr.city }}</p>
                    <p class="text-[#78716C]">{{ addr.phone }}</p>
                  </div>
                </label>
              </div>
              <p v-else class="text-xs text-[#57534E]">
                Belum ada alamat. <NuxtLink to="/me/addresses" class="text-[#6B4423] font-semibold underline">Tambah alamat</NuxtLink>
              </p>
            </div>

            <!-- Pilih Kurir & Voucher per Toko -->
            <div v-if="previewData.stores.length" class="space-y-3">
              <div v-for="st in previewData.stores" :key="st.store_id" class="border border-[#E5DDD0] bg-[#FAF8F5] rounded-2xl p-4 space-y-3">
                <p class="font-editorial text-sm font-bold text-[#1C1917]">{{ st.store_name }}</p>
                <select
                  v-model="shippingChoices[st.store_id]"
                  @change="refreshPreview"
                  class="w-full text-xs px-3.5 py-2 border border-[#DCD3C2] rounded-full bg-white text-[#1C1917] outline-none focus:border-[#1C1917]"
                >
                  <option v-for="sm in shippingMethods" :key="sm.code" :value="sm.code">
                    {{ sm.name }} — {{ sm.eta }} ({{ formatHalu(sm.cost) }})
                  </option>
                </select>
                <div class="flex gap-2">
                  <input
                    v-model="voucherChoices[st.store_id]"
                    type="text"
                    placeholder="Kode voucher (mis. DISKONHALU20)"
                    class="flex-1 text-xs px-3.5 py-2 border border-[#DCD3C2] rounded-full bg-white text-[#1C1917] uppercase outline-none focus:border-[#1C1917]"
                  />
                  <button
                    type="button"
                    @click="refreshPreview"
                    :disabled="checkoutLoading"
                    class="text-xs px-4 py-2 rounded-full bg-[#F4EFE6] hover:bg-[#EAE2D3] border border-[#DCD3C2] font-semibold text-[#1C1917] transition-colors"
                  >
                    Pakai
                  </button>
                </div>
                <div class="text-xs text-[#57534E] space-y-1 pt-1 border-t border-[#E5DDD0]">
                  <div class="flex justify-between"><span>Subtotal</span><span>{{ formatHalu(st.subtotal) }}</span></div>
                  <div class="flex justify-between"><span>Diskon</span><span class="text-[#6B4423] font-medium">-{{ formatHalu(st.discount) }}</span></div>
                  <div class="flex justify-between"><span>Ongkir</span><span>{{ formatHalu(st.shipping_cost) }}</span></div>
                  <div class="flex justify-between font-bold text-[#1C1917] pt-1"><span>Total Toko</span><span>{{ formatHalu(st.total) }}</span></div>
                </div>
              </div>
            </div>

            <!-- Grand Total -->
            <div class="border-t border-[#F4EFE6] pt-4 space-y-1.5 text-sm">
              <div class="flex justify-between">
                <span class="text-[#57534E]">Grand Total</span>
                <span class="font-bold text-[#1C1917] text-base">{{ formatHalu(previewData.grand_total) }}</span>
              </div>
              <div class="flex justify-between text-xs">
                <span class="text-[#78716C]">Saldo Halu Anda</span>
                <span class="font-medium text-[#1C1917]">{{ formatHalu(previewData.wallet_balance) }}</span>
              </div>
              <div v-if="!previewData.sufficient" class="flex justify-between text-xs text-red-700 font-semibold">
                <span>Kekurangan saldo</span><span>{{ formatHalu(previewData.shortfall) }}</span>
              </div>
            </div>

            <p v-if="checkoutError" class="text-xs text-red-800 font-medium bg-red-50 border border-red-200 rounded-2xl p-3">
              {{ checkoutError }}
            </p>

            <div class="space-y-2.5 pt-1">
              <button
                @click="refreshPreview"
                :disabled="checkoutLoading || !selectedAddressId"
                class="w-full bg-[#F4EFE6] hover:bg-[#EAE2D3] text-[#1C1917] border border-[#DCD3C2] py-2.5 rounded-full font-medium text-xs transition-colors disabled:opacity-50"
              >
                Perbarui Preview
              </button>
              <button
                @click="executeCheckout"
                :disabled="checkoutLoading || !previewData.sufficient || !selectedAddressId"
                class="w-full bg-[#1C1917] hover:bg-[#332E2A] text-white py-3 rounded-full font-medium text-sm transition-colors shadow-sm disabled:opacity-50"
              >
                {{ checkoutLoading ? 'Memproses...' : `✓ Bayar ${formatHalu(previewData.grand_total)} Saldo Halu` }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import type { Address, ApiEnvelope, CartItemDetail, CheckoutPreviewResponse, CheckoutResult, PublicSettings, ShippingMethod } from '~/types/api'

const authStore = useAuthStore()
const cartStore = useCartStore()
const walletStore = useWalletStore()
const router = useRouter()
const { request } = useApi()
const { formatHalu } = useFormat()

const checkoutLoading = ref(false)
const checkoutError = ref('')
const previewData = ref<CheckoutPreviewResponse | null>(null)
const addresses = ref<Address[]>([])
const selectedAddressId = ref('')
const shippingMethods = ref<ShippingMethod[]>([])
const shippingChoices = ref<Record<string, string>>({})
const voucherChoices = ref<Record<string, string>>({})

onMounted(async () => {
  if (authStore.isAuthenticated) {
    await cartStore.fetchCart()
    const [addrRes, settingsRes] = await Promise.all([
      request<Address[]>('/me/addresses').catch(() => null),
      request<PublicSettings>('/settings/public').catch(() => null),
    ])
    if (addrRes?.data) {
      addresses.value = addrRes.data
      const def = addrRes.data.find((a) => a.is_default) || addrRes.data[0]
      if (def) selectedAddressId.value = def.id
    }
    if (settingsRes?.data?.shipping_methods) {
      shippingMethods.value = settingsRes.data.shipping_methods
    }
  }
})

function changeQty(item: CartItemDetail, newQty: number) {
  if (newQty < item.moq || newQty > item.stock) return
  cartStore.updateItem(item.id, { qty: newQty })
}

async function goCheckout() {
  if (!selectedAddressId.value) {
    checkoutError.value = 'Tambahkan dan pilih alamat pengiriman terlebih dahulu.'
    return
  }
  checkoutLoading.value = true
  checkoutError.value = ''
  try {
    const selectedStores = (cartStore.cart?.stores || []).filter((st) =>
      st.items.some((it) => it.selected && it.is_available)
    )
    const stores = selectedStores.map((st) => ({
      store_id: st.store_id,
      shipping_method_code: shippingChoices.value[st.store_id] || shippingMethods.value[0]?.code || 'merpati_turbo',
      voucher_code: voucherChoices.value[st.store_id]?.trim() || undefined,
    }))
    const res = await request<CheckoutPreviewResponse>('/checkout/preview', {
      method: 'POST',
      body: {
        address_id: selectedAddressId.value,
        stores,
      },
    })
    previewData.value = res.data
    for (const st of res.data.stores) {
      if (!shippingChoices.value[st.store_id]) {
        shippingChoices.value[st.store_id] = st.shipping_method.code
      }
    }
  } catch (e: unknown) {
    const apiErr = e as ApiEnvelope<null>
    checkoutError.value = apiErr.error?.message || 'Gagal memuat preview checkout.'
  } finally {
    checkoutLoading.value = false
  }
}

async function refreshPreview() {
  await goCheckout()
}

async function executeCheckout() {
  if (!previewData.value || !selectedAddressId.value) return
  checkoutLoading.value = true
  checkoutError.value = ''
  try {
    const stores = previewData.value.stores.map((st) => ({
      store_id: st.store_id,
      shipping_method_code: shippingChoices.value[st.store_id] || st.shipping_method.code,
      voucher_code: voucherChoices.value[st.store_id]?.trim() || st.voucher_code || undefined,
    }))
    const idempotencyKey = crypto.randomUUID()
    const res = await request<CheckoutResult>('/checkout', {
      method: 'POST',
      headers: { 'Idempotency-Key': idempotencyKey },
      body: {
        address_id: selectedAddressId.value,
        stores,
      },
    })
    await Promise.all([
      walletStore.fetchSummary().catch(() => {}),
      cartStore.fetchCart().catch(() => {}),
    ])
    router.push({ path: '/orders', query: { checkout: res.data.checkout_group_id } })
  } catch (e: unknown) {
    const apiErr = e as ApiEnvelope<null>
    checkoutError.value = apiErr.error?.message || 'Gagal melakukan checkout.'
  } finally {
    checkoutLoading.value = false
  }
}
</script>