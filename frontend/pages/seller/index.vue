<template>
  <div class="max-w-6xl mx-auto px-4 sm:px-6 lg:px-8 py-10 sm:py-12">
    <div v-if="!authStore.isAuthenticated" class="bg-white border border-[#E5DDD0] rounded-3xl p-10 sm:p-12 text-center space-y-4 shadow-sm">
      <span class="inline-block bg-[#F4EFE6] text-[#78716C] text-[11px] font-bold uppercase tracking-widest px-3 py-1 rounded-full">
        Portal Penjual
      </span>
      <h1 class="font-editorial text-2xl sm:text-3xl font-bold text-[#1C1917]">Toko Saya</h1>
      <p class="text-[#57534E] text-sm max-w-md mx-auto">
        Silakan masuk terlebih dahulu untuk mengelola toko grosir dan produk simulasi Anda.
      </p>
      <div class="pt-2">
        <NuxtLink to="/login" class="inline-block bg-[#1C1917] hover:bg-[#332E2A] text-white px-6 py-3 rounded-full font-medium text-sm transition-colors">
          Masuk ke Akun
        </NuxtLink>
      </div>
    </div>

    <template v-else>
      <!-- Belum punya toko -->
      <div v-if="!store && !storeLoading" class="bg-white border border-[#E5DDD0] rounded-3xl p-8 sm:p-10 text-center space-y-5 max-w-md mx-auto shadow-sm">
        <span class="inline-block bg-[#F4EFE6] text-[#78716C] text-[10px] font-bold uppercase tracking-widest px-3 py-1 rounded-full">
          Registrasi Mitra
        </span>
        <h1 class="font-editorial text-2xl sm:text-3xl font-bold text-[#1C1917]">Buka Toko Grosir Halu</h1>
        <p class="text-sm text-[#57534E]">
          Simulasikan menjadi penjual grosir B2B di HaluMart. Daftarkan toko dan mulai jual produk absurd Anda!
        </p>
        <form @submit.prevent="createStore" class="text-left space-y-4 pt-2">
          <div>
            <label class="block text-xs font-semibold text-[#57534E] mb-1.5">Nama Toko</label>
            <input
              v-model="newStore.name"
              type="text"
              required
              minlength="3"
              placeholder="Contoh: PT Kardus Jaya"
              class="w-full px-4 py-2.5 border border-[#DCD3C2] rounded-full text-sm bg-[#FAF8F5] text-[#1C1917] placeholder-[#A8A29E] outline-none focus:border-[#1C1917] transition-colors"
            />
          </div>
          <div>
            <label class="block text-xs font-semibold text-[#57534E] mb-1.5">Kota</label>
            <input
              v-model="newStore.city"
              type="text"
              required
              minlength="2"
              placeholder="Contoh: Jakarta Selatan"
              class="w-full px-4 py-2.5 border border-[#DCD3C2] rounded-full text-sm bg-[#FAF8F5] text-[#1C1917] placeholder-[#A8A29E] outline-none focus:border-[#1C1917] transition-colors"
            />
          </div>
          <div>
            <label class="block text-xs font-semibold text-[#57534E] mb-1.5">Deskripsi Toko</label>
            <textarea
              v-model="newStore.description"
              rows="3"
              placeholder="Ceritakan tentang toko grosir Anda..."
              class="w-full px-4 py-3 border border-[#DCD3C2] rounded-2xl text-sm bg-[#FAF8F5] text-[#1C1917] placeholder-[#A8A29E] outline-none focus:border-[#1C1917] transition-colors resize-none"
            />
          </div>

          <!-- Upload Gambar Toko Baru -->
          <div>
            <label class="block text-xs font-semibold text-[#57534E] mb-1.5">Logo / Foto Toko (Opsional, maks. 8MB)</label>
            <div class="border border-dashed border-[#DCD3C2] bg-[#FAF8F5] rounded-2xl p-3.5 space-y-2.5">
              <div v-if="newStore.logo_url" class="flex items-center justify-between gap-3 bg-white p-2 rounded-xl border border-[#E5DDD0]">
                <img :src="newStore.logo_url" alt="Preview logo toko" class="w-12 h-12 rounded-xl object-cover shrink-0" />
                <span class="text-xs text-[#57534E] truncate flex-1">Foto toko siap dipakai</span>
                <button
                  type="button"
                  @click="newStore.logo_url = ''"
                  class="text-xs text-red-700 hover:underline font-semibold shrink-0"
                >
                  Hapus
                </button>
              </div>
              <label class="flex flex-col items-center justify-center cursor-pointer py-1 text-center">
                <span class="bg-[#1C1917] text-white text-xs font-medium px-4 py-2 rounded-full hover:bg-[#332E2A] transition-colors">
                  {{ uploadingStoreLogo ? 'Mengunggah...' : (newStore.logo_url ? 'Ganti Gambar Toko' : 'Pilih Gambar Toko') }}
                </span>
                <span class="text-[11px] text-[#78716C] mt-1">JPG, PNG, atau WEBP</span>
                <input
                  type="file"
                  accept="image/jpeg,image/png,image/webp,image/gif"
                  :disabled="uploadingStoreLogo"
                  @change="(e) => handleStoreLogoUpload(e, 'create')"
                  class="hidden"
                />
              </label>
            </div>
          </div>

          <button
            type="submit"
            :disabled="storeActionLoading || uploadingStoreLogo"
            class="w-full bg-[#1C1917] hover:bg-[#332E2A] text-white py-3 rounded-full font-medium text-sm transition-colors shadow-sm disabled:opacity-50"
          >
            {{ storeActionLoading ? 'Membuat...' : 'Buka Toko Sekarang' }}
          </button>
          <p v-if="storeError" class="text-xs text-red-700 font-semibold text-center">{{ storeError }}</p>
        </form>
      </div>

      <!-- Dashboard Seller -->
      <div v-else-if="store" class="space-y-6">
        <!-- Header Toko -->
        <div class="bg-white border border-[#E5DDD0] rounded-3xl p-6 sm:p-7 flex flex-col sm:flex-row sm:items-center justify-between gap-5 shadow-sm">
          <div class="flex items-center gap-4">
            <img
              v-if="store.logo_url"
              :src="store.logo_url"
              :alt="store.name"
              class="w-14 h-14 rounded-2xl object-cover border border-[#E5DDD0] shrink-0"
            />
            <div
              v-else
              class="w-14 h-14 rounded-2xl bg-[#1C1917] text-[#F4EFE6] font-editorial italic font-bold flex items-center justify-center text-2xl shrink-0"
            >
              {{ store.name.charAt(0).toUpperCase() }}
            </div>
            <div>
              <h1 class="font-editorial text-xl sm:text-2xl font-bold text-[#1C1917]">{{ store.name }}</h1>
              <p class="text-xs text-[#57534E] mt-0.5">
                {{ store.city }} ·
                <span class="font-semibold" :class="store.status === 'active' ? 'text-emerald-700' : 'text-red-700'">
                  {{ store.status === 'active' ? 'Aktif' : 'Tersuspend' }}
                </span>
              </p>
              <p class="text-xs text-[#78716C] mt-1">
                Virtual Revenue: <span class="font-bold text-[#6B4423]">{{ formatHalu(store.virtual_revenue) }}</span>
              </p>
            </div>
          </div>
          <div class="flex flex-wrap gap-2">
            <button
              @click="tab = 'store'"
              :class="tab === 'store' ? 'bg-[#1C1917] text-white border-[#1C1917]' : 'bg-[#FAF8F5] text-[#44403C] border-[#DCD3C2] hover:border-[#1C1917]'"
              class="text-xs px-4 py-2 rounded-full border font-medium transition-colors"
            >
              Info Toko
            </button>
            <button
              @click="tab = 'products'; fetchProducts()"
              :class="tab === 'products' ? 'bg-[#1C1917] text-white border-[#1C1917]' : 'bg-[#FAF8F5] text-[#44403C] border-[#DCD3C2] hover:border-[#1C1917]'"
              class="text-xs px-4 py-2 rounded-full border font-medium transition-colors"
            >
              Produk
            </button>
            <button
              @click="tab = 'orders'; fetchSellerOrders()"
              :class="tab === 'orders' ? 'bg-[#1C1917] text-white border-[#1C1917]' : 'bg-[#FAF8F5] text-[#44403C] border-[#DCD3C2] hover:border-[#1C1917]'"
              class="text-xs px-4 py-2 rounded-full border font-medium transition-colors"
            >
              Pesanan
            </button>
            <NuxtLink
              to="/seller/chat"
              class="inline-flex items-center gap-1.5 text-xs px-4 py-2 rounded-full border border-[#6B4423]/40 bg-[#FAF8F5] text-[#6B4423] hover:border-[#6B4423] font-semibold transition-colors"
            >
              <span>Chat Penjual</span>
            </NuxtLink>
          </div>
        </div>

        <!-- Tab: Info Toko -->
        <div v-if="tab === 'store'" class="bg-white border border-[#E5DDD0] rounded-3xl p-6 sm:p-8 max-w-xl shadow-sm">
          <h2 class="font-editorial text-xl font-bold text-[#1C1917] mb-5">Edit Info Toko</h2>
          <form @submit.prevent="updateStore" class="space-y-4">
            <!-- Upload Gambar Toko -->
            <div>
              <label class="block text-xs font-semibold text-[#57534E] mb-1.5">Logo / Foto Toko (Opsional, maks. 8MB)</label>
              <div class="border border-dashed border-[#DCD3C2] bg-[#FAF8F5] rounded-2xl p-4 space-y-3">
                <div class="flex items-center gap-4">
                  <img
                    v-if="editStore.logo_url"
                    :src="editStore.logo_url"
                    alt="Preview foto toko"
                    class="w-16 h-16 rounded-2xl object-cover border border-[#E5DDD0] bg-white shrink-0"
                  />
                  <div
                    v-else
                    class="w-16 h-16 rounded-2xl bg-[#1C1917] text-[#F4EFE6] font-editorial italic font-bold flex items-center justify-center text-2xl shrink-0"
                  >
                    {{ (editStore.name || 'T').charAt(0).toUpperCase() }}
                  </div>
                  <div class="flex flex-wrap items-center gap-2">
                    <label class="cursor-pointer bg-[#1C1917] text-white text-xs font-medium px-4 py-2 rounded-full hover:bg-[#332E2A] transition-colors">
                      {{ uploadingStoreLogo ? 'Mengunggah...' : (editStore.logo_url ? 'Ganti Gambar Toko' : 'Pilih Gambar Toko') }}
                      <input
                        type="file"
                        accept="image/jpeg,image/png,image/webp,image/gif"
                        :disabled="uploadingStoreLogo"
                        @change="(e) => handleStoreLogoUpload(e, 'edit')"
                        class="hidden"
                      />
                    </label>
                    <button
                      v-if="editStore.logo_url"
                      type="button"
                      @click="editStore.logo_url = ''"
                      class="text-xs text-red-700 hover:underline font-semibold px-2 py-1"
                    >
                      Hapus Foto
                    </button>
                  </div>
                </div>
              </div>
            </div>

            <div>
              <label class="block text-xs font-semibold text-[#57534E] mb-1.5">Nama Toko</label>
              <input
                v-model="editStore.name"
                type="text"
                required
                minlength="3"
                class="w-full px-4 py-2.5 border border-[#DCD3C2] rounded-full text-sm bg-[#FAF8F5] text-[#1C1917] outline-none focus:border-[#1C1917] transition-colors"
              />
            </div>
            <div>
              <label class="block text-xs font-semibold text-[#57534E] mb-1.5">Kota</label>
              <input
                v-model="editStore.city"
                type="text"
                required
                minlength="2"
                class="w-full px-4 py-2.5 border border-[#DCD3C2] rounded-full text-sm bg-[#FAF8F5] text-[#1C1917] outline-none focus:border-[#1C1917] transition-colors"
              />
            </div>
            <div>
              <label class="block text-xs font-semibold text-[#57534E] mb-1.5">Deskripsi</label>
              <textarea
                v-model="editStore.description"
                rows="3"
                class="w-full px-4 py-3 border border-[#DCD3C2] rounded-2xl text-sm bg-[#FAF8F5] text-[#1C1917] outline-none focus:border-[#1C1917] transition-colors resize-none"
              />
            </div>
            <button
              type="submit"
              :disabled="storeActionLoading || uploadingStoreLogo"
              class="bg-[#1C1917] hover:bg-[#332E2A] text-white px-6 py-2.5 rounded-full font-medium text-sm transition-colors shadow-sm disabled:opacity-50"
            >
              {{ storeActionLoading ? 'Menyimpan...' : 'Simpan Perubahan' }}
            </button>
            <p v-if="storeMsg" class="text-xs mt-1 font-medium" :class="storeError ? 'text-red-700' : 'text-emerald-700'">
              {{ storeMsg }}
            </p>
          </form>
        </div>

        <!-- Tab: Produk Seller -->
        <div v-else-if="tab === 'products'" class="space-y-4">
          <div class="flex items-center justify-between">
            <h2 class="font-editorial text-xl font-bold text-[#1C1917]">Produk Toko</h2>
            <button
              @click="openAddProduct"
              class="bg-[#1C1917] hover:bg-[#332E2A] text-white px-5 py-2.5 rounded-full text-xs font-medium transition-colors shadow-sm"
            >
              + Tambah Produk
            </button>
          </div>

          <div v-if="productsLoading" class="text-center py-12 text-[#57534E] text-sm">Memuat produk...</div>

          <div v-else-if="sellerProducts.length" class="bg-white border border-[#E5DDD0] rounded-3xl overflow-x-auto shadow-sm">
            <table class="min-w-[640px] w-full text-sm">
              <thead class="text-[11px] uppercase tracking-wider text-[#78716C] bg-[#FAF8F5] border-b border-[#E5DDD0]">
                <tr>
                  <th class="px-6 py-3.5 text-left">Produk</th>
                  <th class="px-5 py-3.5 text-left">Kategori</th>
                  <th class="px-5 py-3.5 text-center">Status</th>
                  <th class="px-5 py-3.5 text-center">MOQ</th>
                  <th class="px-5 py-3.5 text-right">Terjual</th>
                  <th class="px-6 py-3.5 text-center">Aksi</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-[#F4EFE6]">
                <tr v-for="p in sellerProducts" :key="p.id">
                  <td class="px-6 py-3.5">
                    <NuxtLink :to="`/products/${p.slug}`" class="font-semibold text-[#1C1917] hover:text-[#6B4423] line-clamp-1 transition-colors">
                      {{ p.title }}
                    </NuxtLink>
                    <p class="text-[11px] text-[#78716C]">{{ p.variants?.length || 0 }} varian · {{ p.price_tiers?.length || 0 }} tier harga</p>
                  </td>
                  <td class="px-5 py-3.5 text-[#57534E] text-xs">{{ p.category_name }}</td>
                  <td class="px-5 py-3.5 text-center">
                    <span
                      class="text-[11px] px-2.5 py-0.5 rounded-full font-semibold"
                      :class="
                        p.status === 'active'
                          ? 'bg-[#F4EFE6] text-[#1C1917] border border-[#DCD3C2]'
                          : p.status === 'suspended'
                          ? 'bg-red-50 text-red-800 border border-red-200'
                          : 'bg-stone-100 text-stone-600'
                      "
                    >{{ p.status }}</span>
                  </td>
                  <td class="px-5 py-3.5 text-center text-[#57534E]">{{ p.moq }}</td>
                  <td class="px-5 py-3.5 text-right text-[#57534E]">{{ p.sold_count }}</td>
                  <td class="px-6 py-3.5 text-center">
                    <div class="flex justify-center gap-3">
                      <button @click="openEditProduct(p)" class="text-xs text-[#6B4423] hover:text-[#1C1917] underline font-semibold">
                        Edit / Varian
                      </button>
                      <button
                        v-if="p.status !== 'archived'"
                        @click="archiveProduct(p.id)"
                        :disabled="storeActionLoading"
                        class="text-xs text-red-700 hover:underline font-semibold"
                      >
                        Arsipkan
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <div v-else class="bg-white border border-[#E5DDD0] rounded-3xl p-12 text-center text-[#57534E] text-sm shadow-sm">
            Belum ada produk. Tambahkan produk pertama Anda!
          </div>
        </div>

        <!-- Tab: Pesanan Seller -->
        <div v-else-if="tab === 'orders'" class="space-y-4">
          <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
            <h2 class="font-editorial text-xl font-bold text-[#1C1917]">Pesanan Masuk</h2>
            <select
              v-model="orderStatusFilter"
              @change="fetchSellerOrders"
              class="text-xs px-4 py-2 border border-[#DCD3C2] rounded-full bg-white text-[#1C1917] outline-none focus:border-[#1C1917]"
            >
              <option value="">Semua Status</option>
              <option value="pending_confirmation">Menunggu Konfirmasi</option>
              <option value="processing">Diproses</option>
              <option value="shipped">Dikirim</option>
              <option value="in_transit">Dalam Perjalanan</option>
              <option value="completed">Selesai</option>
              <option value="cancelled">Dibatalkan</option>
              <option value="refunded">Dikembalikan</option>
            </select>
          </div>

          <div v-if="sellerOrdersLoading" class="text-center py-12 text-[#57534E] text-sm">Memuat pesanan...</div>

          <div v-else-if="sellerOrders.length" class="space-y-3">
            <div
              v-for="order in sellerOrders"
              :key="order.id"
              class="bg-white border border-[#E5DDD0] rounded-3xl p-5 sm:p-6 flex flex-col sm:flex-row sm:items-center justify-between gap-4 shadow-sm"
            >
              <div class="space-y-1">
                <div class="flex flex-wrap items-center gap-2">
                  <NuxtLink :to="`/orders/${order.id}`" class="font-bold text-[#1C1917] text-sm hover:text-[#6B4423] transition-colors">
                    {{ order.order_no }}
                  </NuxtLink>
                  <span class="inline-block text-[11px] px-2.5 py-0.5 rounded-full font-semibold" :class="statusClass(order.status)">
                    {{ statusLabel(order.status) }}
                  </span>
                </div>
                <p class="text-xs text-[#57534E]">Pembeli: {{ order.buyer_name || 'User' }} · {{ formatDateWIB(order.created_at) }}</p>
              </div>
              <div class="flex flex-wrap items-center gap-3 shrink-0">
                <p class="font-bold text-[#1C1917] text-base">{{ formatHalu(order.total) }}</p>
                <div class="flex flex-wrap gap-2">
                  <button
                    v-if="order.status === 'pending_confirmation'"
                    @click="sellerAction(order.id, 'confirm')"
                    :disabled="storeActionLoading"
                    class="text-xs bg-[#1C1917] text-white px-3.5 py-1.5 rounded-full font-medium hover:bg-[#332E2A] transition-colors"
                  >
                    Konfirmasi
                  </button>
                  <button
                    v-if="order.status === 'processing'"
                    @click="openOrderNoteModal(order.id, 'ship')"
                    :disabled="storeActionLoading"
                    class="text-xs bg-[#6B4423] text-white px-3.5 py-1.5 rounded-full font-medium hover:bg-[#54351B] transition-colors"
                  >
                    Kirim
                  </button>
                  <button
                    v-if="order.status === 'pending_confirmation'"
                    @click="openOrderNoteModal(order.id, 'reject')"
                    :disabled="storeActionLoading"
                    class="text-xs bg-red-50 text-red-800 border border-red-200 px-3.5 py-1.5 rounded-full font-semibold hover:bg-red-100 transition-colors"
                  >
                    Tolak
                  </button>
                  <NuxtLink
                    :to="`/orders/${order.id}`"
                    class="text-xs border border-[#DCD3C2] bg-[#FAF8F5] text-[#44403C] px-3.5 py-1.5 rounded-full font-medium hover:border-[#1C1917] transition-colors"
                  >
                    Detail
                  </NuxtLink>
                </div>
              </div>
            </div>
          </div>

          <div v-else class="bg-white border border-[#E5DDD0] rounded-3xl p-12 text-center text-[#57534E] text-sm shadow-sm">
            Belum ada pesanan masuk.
          </div>

          <p
            v-if="sellerActionMsg"
            class="text-xs rounded-2xl p-3.5 font-semibold"
            :class="
              sellerActionErr
                ? 'bg-red-50 text-red-800 border border-red-200'
                : 'bg-white text-[#1C1917] border border-[#DCD3C2] shadow-sm'
            "
          >
            {{ sellerActionMsg }}
          </p>
        </div>
      </div>

      <!-- Modal Tambah Produk (Upload Gambar File) -->
      <div v-if="showAddProduct" class="fixed inset-0 bg-black/50 backdrop-blur-xs flex items-start justify-center z-50 p-4 overflow-y-auto">
        <div class="bg-white border border-[#E5DDD0] rounded-3xl p-6 sm:p-7 max-w-lg w-full my-6 space-y-4 shadow-lg">
          <div class="flex items-center justify-between border-b border-[#F4EFE6] pb-3">
            <h3 class="font-editorial text-xl font-bold text-[#1C1917]">Tambah Produk Baru</h3>
            <button @click="showAddProduct = false" class="text-[#78716C] hover:text-[#1C1917] text-sm font-bold">✕</button>
          </div>
          <form @submit.prevent="addProduct" class="space-y-3.5">
            <div>
              <label class="block text-xs font-semibold text-[#57534E] mb-1">Judul Produk</label>
              <input
                v-model="newProduct.title"
                type="text"
                required
                minlength="3"
                class="w-full px-4 py-2 border border-[#DCD3C2] rounded-full text-sm bg-[#FAF8F5] text-[#1C1917] outline-none focus:border-[#1C1917]"
              />
            </div>
            <div>
              <label class="block text-xs font-semibold text-[#57534E] mb-1">Deskripsi</label>
              <textarea
                v-model="newProduct.description"
                rows="3"
                class="w-full px-4 py-2.5 border border-[#DCD3C2] rounded-2xl text-sm bg-[#FAF8F5] text-[#1C1917] outline-none focus:border-[#1C1917] resize-none"
              />
            </div>
            <div class="grid grid-cols-2 gap-3">
              <div>
                <label class="block text-xs font-semibold text-[#57534E] mb-1">MOQ (pcs)</label>
                <input
                  v-model.number="newProduct.moq"
                  type="number"
                  min="1"
                  required
                  class="w-full px-4 py-2 border border-[#DCD3C2] rounded-full text-sm bg-[#FAF8F5] text-[#1C1917] outline-none focus:border-[#1C1917]"
                />
              </div>
              <div>
                <label class="block text-xs font-semibold text-[#57534E] mb-1">Kategori</label>
                <select
                  v-model="newProduct.category_id"
                  required
                  class="w-full px-4 py-2 border border-[#DCD3C2] rounded-full text-sm bg-[#FAF8F5] text-[#1C1917] outline-none focus:border-[#1C1917]"
                >
                  <option value="" disabled>Pilih kategori...</option>
                  <option v-for="c in flatCategories" :key="c.id" :value="c.id">{{ c.label }}</option>
                </select>
              </div>
            </div>

            <!-- Upload File Gambar Produk -->
            <div>
              <label class="block text-xs font-semibold text-[#57534E] mb-1.5">Foto Produk (Opsional, maks. 8MB)</label>
              <div class="border border-dashed border-[#DCD3C2] bg-[#FAF8F5] rounded-2xl p-4 space-y-3">
                <div v-if="newProduct.thumbnail" class="relative w-full h-40 rounded-xl overflow-hidden bg-[#EAE2D3]">
                  <img :src="newProduct.thumbnail" alt="Preview produk" class="w-full h-full object-cover" />
                  <button
                    type="button"
                    @click="newProduct.thumbnail = ''"
                    class="absolute top-2 right-2 bg-[#1C1917]/80 hover:bg-[#1C1917] text-white text-xs px-3 py-1 rounded-full font-medium"
                  >
                    Hapus Foto
                  </button>
                </div>

                <label class="flex flex-col items-center justify-center cursor-pointer py-2 text-center">
                  <span class="bg-[#1C1917] text-white text-xs font-medium px-4 py-2 rounded-full hover:bg-[#332E2A] transition-colors">
                    {{ uploadingImage ? 'Mengunggah gambar...' : (newProduct.thumbnail ? 'Ganti Gambar' : 'Pilih Gambar dari Perangkat') }}
                  </span>
                  <span class="text-[11px] text-[#78716C] mt-1.5">Format JPG, PNG, atau WEBP</span>
                  <input
                    type="file"
                    accept="image/jpeg,image/png,image/webp,image/gif"
                    :disabled="uploadingImage"
                    @change="handleThumbnailUpload"
                    class="hidden"
                  />
                </label>
              </div>
            </div>

            <div class="border-t border-[#F4EFE6] pt-3">
              <p class="text-xs font-bold text-[#1C1917] mb-2">Varian Pertama</p>
              <div class="grid grid-cols-3 gap-2">
                <div>
                  <label class="block text-[11px] font-semibold text-[#57534E] mb-1">Nama Varian</label>
                  <input v-model="firstVariant.name" type="text" required placeholder="Default" class="w-full px-3 py-1.5 border border-[#DCD3C2] bg-[#FAF8F5] rounded-full text-xs" />
                </div>
                <div>
                  <label class="block text-[11px] font-semibold text-[#57534E] mb-1">SKU (Opsional)</label>
                  <input v-model="firstVariant.sku" type="text" placeholder="Auto" class="w-full px-3 py-1.5 border border-[#DCD3C2] bg-[#FAF8F5] rounded-full text-xs" />
                </div>
                <div>
                  <label class="block text-[11px] font-semibold text-[#57534E] mb-1">Stok</label>
                  <input v-model.number="firstVariant.stock" type="number" min="0" required class="w-full px-3 py-1.5 border border-[#DCD3C2] bg-[#FAF8F5] rounded-full text-xs" />
                </div>
              </div>
            </div>
            <div class="border-t border-[#F4EFE6] pt-3 space-y-2">
              <div class="flex items-center justify-between">
                <p class="text-xs font-bold text-[#1C1917]">Price Tier (Harga Bertingkat)</p>
                <button type="button" @click="newTiers.push({ min_qty: 10, max_qty: null, price: 40000 })" class="text-xs text-[#6B4423] font-semibold hover:underline">
                  + Tier
                </button>
              </div>
              <div v-for="(t, i) in newTiers" :key="i" class="grid grid-cols-4 gap-2 items-end">
                <div>
                  <label class="block text-[11px] text-[#78716C] mb-1">Min Qty</label>
                  <input v-model.number="t.min_qty" type="number" min="1" required class="w-full px-3 py-1.5 border border-[#DCD3C2] bg-[#FAF8F5] rounded-full text-xs" />
                </div>
                <div>
                  <label class="block text-[11px] text-[#78716C] mb-1">Max Qty</label>
                  <input v-model.number="t.max_qty" type="number" min="1" placeholder="∞" class="w-full px-3 py-1.5 border border-[#DCD3C2] bg-[#FAF8F5] rounded-full text-xs" />
                </div>
                <div>
                  <label class="block text-[11px] text-[#78716C] mb-1">Harga/pcs</label>
                  <input v-model.number="t.price" type="number" min="0" required class="w-full px-3 py-1.5 border border-[#DCD3C2] bg-[#FAF8F5] rounded-full text-xs" />
                </div>
                <button v-if="newTiers.length > 1" type="button" @click="newTiers.splice(i, 1)" class="text-xs text-red-700 py-1.5 font-medium">
                  Hapus
                </button>
              </div>
            </div>
            <div class="pt-2">
              <button
                type="submit"
                :disabled="storeActionLoading || uploadingImage"
                class="w-full bg-[#1C1917] hover:bg-[#332E2A] text-white py-3 rounded-full font-medium text-sm transition-colors disabled:opacity-50"
              >
                {{ storeActionLoading ? 'Menyimpan...' : 'Tambah Produk' }}
              </button>
            </div>
            <p v-if="productError" class="text-xs text-red-700 font-semibold text-center">{{ productError }}</p>
          </form>
        </div>
      </div>

      <!-- Modal Edit Produk & Kelola Varian -->
      <div v-if="editingProduct" class="fixed inset-0 bg-black/50 backdrop-blur-xs flex items-start justify-center z-50 p-4 overflow-y-auto">
        <div class="bg-white border border-[#E5DDD0] rounded-3xl p-6 sm:p-7 max-w-xl w-full my-6 space-y-5 shadow-lg">
          <div class="flex items-center justify-between border-b border-[#F4EFE6] pb-3">
            <h3 class="font-editorial text-xl font-bold text-[#1C1917]">Edit Produk &amp; Varian</h3>
            <button @click="editingProduct = null" class="text-[#78716C] hover:text-[#1C1917] text-sm font-bold">✕</button>
          </div>

          <form @submit.prevent="saveEditProduct" class="space-y-3.5">
            <div>
              <label class="block text-xs font-semibold text-[#57534E] mb-1">Judul Produk</label>
              <input v-model="editForm.title" type="text" required minlength="3" class="w-full px-4 py-2 border border-[#DCD3C2] bg-[#FAF8F5] rounded-full text-sm" />
            </div>
            <div>
              <label class="block text-xs font-semibold text-[#57534E] mb-1">Deskripsi</label>
              <textarea v-model="editForm.description" rows="2" class="w-full px-4 py-2.5 border border-[#DCD3C2] bg-[#FAF8F5] rounded-2xl text-sm resize-none" />
            </div>
            <div class="grid grid-cols-3 gap-2.5">
              <div>
                <label class="block text-xs font-semibold text-[#57534E] mb-1">Kategori</label>
                <select v-model="editForm.category_id" required class="w-full px-3 py-2 border border-[#DCD3C2] bg-[#FAF8F5] rounded-full text-xs">
                  <option v-for="c in flatCategories" :key="c.id" :value="c.id">{{ c.label }}</option>
                </select>
              </div>
              <div>
                <label class="block text-xs font-semibold text-[#57534E] mb-1">MOQ</label>
                <input v-model.number="editForm.moq" type="number" min="1" required class="w-full px-3 py-2 border border-[#DCD3C2] bg-[#FAF8F5] rounded-full text-xs" />
              </div>
              <div>
                <label class="block text-xs font-semibold text-[#57534E] mb-1">Status</label>
                <select v-model="editForm.status" class="w-full px-3 py-2 border border-[#DCD3C2] bg-[#FAF8F5] rounded-full text-xs">
                  <option value="active">active</option>
                  <option value="draft">draft</option>
                  <option value="archived">archived</option>
                </select>
              </div>
            </div>

            <div class="border-t border-[#F4EFE6] pt-3 space-y-2">
              <div class="flex items-center justify-between">
                <p class="text-xs font-bold text-[#1C1917]">Price Tiers</p>
                <button type="button" @click="editForm.price_tiers.push({ min_qty: 1, max_qty: null, price: 50000 })" class="text-xs text-[#6B4423] font-semibold hover:underline">
                  + Tier
                </button>
              </div>
              <div v-for="(t, i) in editForm.price_tiers" :key="i" class="grid grid-cols-4 gap-2 items-center">
                <input v-model.number="t.min_qty" type="number" min="1" placeholder="Min" class="px-3 py-1.5 border border-[#DCD3C2] bg-[#FAF8F5] rounded-full text-xs" />
                <input v-model.number="t.max_qty" type="number" min="1" placeholder="Max (opsional)" class="px-3 py-1.5 border border-[#DCD3C2] bg-[#FAF8F5] rounded-full text-xs" />
                <input v-model.number="t.price" type="number" min="0" placeholder="Harga" class="px-3 py-1.5 border border-[#DCD3C2] bg-[#FAF8F5] rounded-full text-xs" />
                <button v-if="editForm.price_tiers.length > 1" type="button" @click="editForm.price_tiers.splice(i, 1)" class="text-xs text-red-700 font-medium">
                  Hapus
                </button>
              </div>
            </div>

            <button
              type="submit"
              :disabled="storeActionLoading"
              class="w-full bg-[#1C1917] hover:bg-[#332E2A] text-white py-2.5 rounded-full font-medium text-xs transition-colors"
            >
              Simpan Produk &amp; Harga
            </button>
          </form>

          <!-- Kelola Varian -->
          <div class="border-t border-[#E5DDD0] pt-4 space-y-3">
            <p class="text-xs font-bold text-[#1C1917]">Varian Produk</p>
            <div v-for="v in editingProduct.variants" :key="v.id" class="grid grid-cols-12 gap-2 items-center text-xs">
              <input v-model="v.name" type="text" class="col-span-4 px-3 py-1.5 border border-[#DCD3C2] bg-[#FAF8F5] rounded-full" />
              <input :value="v.sku" disabled class="col-span-3 px-3 py-1.5 border border-[#E5DDD0] bg-[#F4EFE6] rounded-full text-[#78716C]" />
              <input v-model.number="v.stock" type="number" min="0" class="col-span-2 px-3 py-1.5 border border-[#DCD3C2] bg-[#FAF8F5] rounded-full" />
              <label class="col-span-1 flex items-center justify-center"><input v-model="v.is_active" type="checkbox" class="accent-[#1C1917]" /></label>
              <button type="button" @click="updateVariant(v)" :disabled="storeActionLoading" class="col-span-2 bg-[#1C1917] text-white py-1.5 rounded-full font-medium">
                Simpan
              </button>
            </div>

            <form @submit.prevent="addVariantToProduct" class="grid grid-cols-12 gap-2 items-center text-xs pt-2 border-t border-[#F4EFE6]">
              <input v-model="newVariantInEdit.name" type="text" required placeholder="Varian baru" class="col-span-4 px-3 py-1.5 border border-[#DCD3C2] bg-[#FAF8F5] rounded-full" />
              <input v-model="newVariantInEdit.sku" type="text" placeholder="SKU (opsional)" class="col-span-3 px-3 py-1.5 border border-[#DCD3C2] bg-[#FAF8F5] rounded-full" />
              <input v-model.number="newVariantInEdit.stock" type="number" min="0" required class="col-span-2 px-3 py-1.5 border border-[#DCD3C2] bg-[#FAF8F5] rounded-full" />
              <button type="submit" :disabled="storeActionLoading" class="col-span-3 bg-[#6B4423] text-white py-1.5 rounded-full font-medium">
                + Varian
              </button>
            </form>
          </div>

          <p v-if="productError" class="text-xs text-red-700 font-semibold text-center">{{ productError }}</p>
        </div>
      </div>

      <!-- Modal Catatan Kirim / Alasan Tolak Pesanan -->
      <div v-if="orderModal.open" class="fixed inset-0 bg-black/50 backdrop-blur-xs flex items-center justify-center z-50 p-4">
        <div class="bg-white border border-[#E5DDD0] rounded-3xl p-6 sm:p-7 max-w-md w-full space-y-4 shadow-lg">
          <div class="flex items-center justify-between border-b border-[#F4EFE6] pb-3">
            <h3 class="font-editorial text-lg font-bold text-[#1C1917]">
              {{ orderModal.action === 'ship' ? 'Kirim Pesanan Simulasi' : 'Tolak Pesanan' }}
            </h3>
            <button @click="orderModal.open = false" class="text-[#78716C] hover:text-[#1C1917] text-sm font-bold">✕</button>
          </div>
          <div>
            <label class="block text-xs font-semibold text-[#57534E] mb-1.5">
              {{ orderModal.action === 'ship' ? 'Catatan / Nomor Resi Simulasi (Opsional)' : 'Alasan Penolakan' }}
            </label>
            <input
              v-model="orderModal.text"
              type="text"
              :placeholder="orderModal.action === 'ship' ? 'Kosongkan untuk resi HALU otomatis...' : 'Contoh: Stok fisik sedang habis di alam mimpi'"
              class="w-full px-4 py-2.5 border border-[#DCD3C2] bg-[#FAF8F5] rounded-full text-sm outline-none focus:border-[#1C1917]"
            />
          </div>
          <button
            type="button"
            @click="submitOrderModal"
            :disabled="storeActionLoading"
            class="w-full py-3 rounded-full font-medium text-sm text-white transition-colors"
            :class="orderModal.action === 'ship' ? 'bg-[#1C1917] hover:bg-[#332E2A]' : 'bg-red-700 hover:bg-red-800'"
          >
            {{ orderModal.action === 'ship' ? 'Konfirmasi Kirim' : 'Tolak &amp; Refund Otomatis' }}
          </button>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import type { ApiEnvelope, Category, Order, ProductVariant, SellerProductItem, Store } from '~/types/api'

const authStore = useAuthStore()
const { request } = useApi()
const { formatHalu, formatDateWIB } = useFormat()

const store = ref<Store | null>(null)
const storeLoading = ref(true)
const storeActionLoading = ref(false)
const uploadingStoreLogo = ref(false)
const storeError = ref('')
const storeMsg = ref('')
const tab = ref<'store' | 'products' | 'orders'>('store')

const newStore = reactive({ name: '', city: '', description: '', logo_url: '' })
const editStore = reactive({ name: '', city: '', description: '', logo_url: '' })

// Categories
const categories = ref<Category[]>([])
const flatCategories = computed(() => {
  const out: { id: string; label: string }[] = []
  for (const c of categories.value) {
    out.push({ id: c.id, label: c.name })
    for (const ch of c.children || []) {
      out.push({ id: ch.id, label: `${c.name} — ${ch.name}` })
    }
  }
  return out
})

// Produk
const sellerProducts = ref<SellerProductItem[]>([])
const productsLoading = ref(false)
const showAddProduct = ref(false)
const uploadingImage = ref(false)
const productError = ref('')
const newProduct = reactive({ title: '', description: '', moq: 1, category_id: '', thumbnail: '' })
const firstVariant = reactive({ name: 'Default', sku: '', stock: 100 })
const newTiers = ref<{ min_qty: number; max_qty: number | null; price: number }[]>([
  { min_qty: 1, max_qty: null, price: 50000 },
])

// Edit Produk
const editingProduct = ref<SellerProductItem | null>(null)
const editForm = reactive({
  title: '',
  description: '',
  category_id: '',
  moq: 1,
  status: 'active',
  price_tiers: [] as { min_qty: number; max_qty: number | null; price: number }[],
})
const newVariantInEdit = reactive({ name: '', sku: '', stock: 50 })

// Pesanan Seller
const sellerOrders = ref<Order[]>([])
const sellerOrdersLoading = ref(false)
const orderStatusFilter = ref('')
const sellerActionMsg = ref('')
const sellerActionErr = ref(false)
const orderModal = reactive<{ open: boolean; orderId: string; action: 'ship' | 'reject'; text: string }>({
  open: false,
  orderId: '',
  action: 'ship',
  text: '',
})

onMounted(async () => {
  if (!authStore.isAuthenticated) {
    storeLoading.value = false
    return
  }
  storeLoading.value = true
  try {
    const [storeRes, catRes] = await Promise.all([
      request<Store>('/seller/store').catch(() => null),
      request<Category[]>('/categories').catch(() => null),
    ])
    if (catRes?.data) categories.value = catRes.data
    if (storeRes?.data) {
      store.value = storeRes.data
      editStore.name = storeRes.data.name
      editStore.city = storeRes.data.city
      editStore.description = storeRes.data.description || ''
      editStore.logo_url = storeRes.data.logo_url || ''
    }
  } finally {
    storeLoading.value = false
  }
})

async function handleStoreLogoUpload(event: Event, mode: 'create' | 'edit') {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return

  uploadingStoreLogo.value = true
  storeError.value = ''
  storeMsg.value = ''
  try {
    const formData = new FormData()
    formData.append('file', file)

    const res = await request<{ url: string }>('/seller/upload', {
      method: 'POST',
      body: formData,
    })
    if (mode === 'create') {
      newStore.logo_url = res.data.url
    } else {
      editStore.logo_url = res.data.url
    }
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    const msg = err.error?.message || 'Gagal mengunggah gambar toko.'
    storeError.value = msg
    if (mode === 'edit') storeMsg.value = msg
  } finally {
    uploadingStoreLogo.value = false
    input.value = ''
  }
}

async function handleThumbnailUpload(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return

  uploadingImage.value = true
  productError.value = ''
  try {
    const formData = new FormData()
    formData.append('file', file)

    const res = await request<{ url: string }>('/seller/upload', {
      method: 'POST',
      body: formData,
    })
    newProduct.thumbnail = res.data.url
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    productError.value = err.error?.message || 'Gagal mengunggah gambar.'
  } finally {
    uploadingImage.value = false
    input.value = ''
  }
}

async function createStore() {
  storeActionLoading.value = true
  storeError.value = ''
  try {
    const res = await request<Store>('/seller/store', {
      method: 'POST',
      body: {
        name: newStore.name,
        city: newStore.city,
        description: newStore.description,
        logo_url: newStore.logo_url,
      },
    })
    store.value = res.data
    editStore.name = res.data.name
    editStore.city = res.data.city
    editStore.description = res.data.description || ''
    editStore.logo_url = res.data.logo_url || ''
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    storeError.value = err.error?.message || 'Gagal membuat toko.'
  } finally {
    storeActionLoading.value = false
  }
}

async function updateStore() {
  storeActionLoading.value = true
  storeMsg.value = ''
  storeError.value = ''
  try {
    const res = await request<Store>('/seller/store', {
      method: 'PUT',
      body: {
        name: editStore.name,
        city: editStore.city,
        description: editStore.description,
        logo_url: editStore.logo_url,
      },
    })
    store.value = res.data
    editStore.logo_url = res.data.logo_url || ''
    storeMsg.value = 'Info toko berhasil diperbarui!'
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    storeError.value = err.error?.message || 'Gagal memperbarui toko.'
    storeMsg.value = storeError.value
  } finally {
    storeActionLoading.value = false
  }
}

async function fetchProducts() {
  productsLoading.value = true
  try {
    const res = await request<SellerProductItem[]>('/seller/products')
    sellerProducts.value = res.data || []
  } catch {
    sellerProducts.value = []
  } finally {
    productsLoading.value = false
  }
}

function openAddProduct() {
  productError.value = ''
  if (!newProduct.category_id && flatCategories.value.length) {
    newProduct.category_id = flatCategories.value[0].id
  }
  showAddProduct.value = true
}

async function addProduct() {
  storeActionLoading.value = true
  productError.value = ''
  try {
    const cleanedTiers = newTiers.value.map((t) => ({
      min_qty: t.min_qty,
      max_qty: t.max_qty && t.max_qty >= t.min_qty ? t.max_qty : null,
      price: t.price,
    }))
    await request<{ id: string }>('/seller/products', {
      method: 'POST',
      body: {
        title: newProduct.title,
        description: newProduct.description,
        moq: newProduct.moq,
        category_id: newProduct.category_id,
        thumbnail: newProduct.thumbnail || '',
        variants: [{ name: firstVariant.name, sku: firstVariant.sku, stock: firstVariant.stock, is_active: true }],
        price_tiers: cleanedTiers,
      },
    })
    showAddProduct.value = false
    Object.assign(newProduct, { title: '', description: '', moq: 1, category_id: flatCategories.value[0]?.id || '', thumbnail: '' })
    Object.assign(firstVariant, { name: 'Default', sku: '', stock: 100 })
    newTiers.value = [{ min_qty: 1, max_qty: null, price: 50000 }]
    await fetchProducts()
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    productError.value = err.error?.message || 'Gagal menambahkan produk.'
  } finally {
    storeActionLoading.value = false
  }
}

function openEditProduct(p: SellerProductItem) {
  productError.value = ''
  editingProduct.value = JSON.parse(JSON.stringify(p))
  editForm.title = p.title
  editForm.description = p.description
  editForm.category_id = p.category_id
  editForm.moq = p.moq
  editForm.status = p.status
  editForm.price_tiers = (p.price_tiers || []).map((t) => ({
    min_qty: t.min_qty,
    max_qty: t.max_qty,
    price: t.price,
  }))
}

async function saveEditProduct() {
  if (!editingProduct.value) return
  storeActionLoading.value = true
  productError.value = ''
  try {
    const cleanedTiers = editForm.price_tiers.map((t) => ({
      min_qty: t.min_qty,
      max_qty: t.max_qty && t.max_qty >= t.min_qty ? t.max_qty : null,
      price: t.price,
    }))
    await request(`/seller/products/${editingProduct.value.id}`, {
      method: 'PUT',
      body: {
        title: editForm.title,
        description: editForm.description,
        category_id: editForm.category_id,
        moq: editForm.moq,
        status: editForm.status,
        price_tiers: cleanedTiers,
      },
    })
    editingProduct.value = null
    await fetchProducts()
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    productError.value = err.error?.message || 'Gagal memperbarui produk.'
  } finally {
    storeActionLoading.value = false
  }
}

async function updateVariant(v: ProductVariant) {
  storeActionLoading.value = true
  productError.value = ''
  try {
    await request(`/seller/variants/${v.id}`, {
      method: 'PUT',
      body: { name: v.name, stock: v.stock, is_active: v.is_active },
    })
    await fetchProducts()
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    productError.value = err.error?.message || 'Gagal memperbarui varian.'
  } finally {
    storeActionLoading.value = false
  }
}

async function addVariantToProduct() {
  if (!editingProduct.value) return
  storeActionLoading.value = true
  productError.value = ''
  try {
    const res = await request<ProductVariant>(`/seller/products/${editingProduct.value.id}/variants`, {
      method: 'POST',
      body: { name: newVariantInEdit.name, sku: newVariantInEdit.sku, stock: newVariantInEdit.stock, is_active: true },
    })
    editingProduct.value.variants.push(res.data)
    Object.assign(newVariantInEdit, { name: '', sku: '', stock: 50 })
    await fetchProducts()
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    productError.value = err.error?.message || 'Gagal menambah varian.'
  } finally {
    storeActionLoading.value = false
  }
}

async function archiveProduct(id: string) {
  storeActionLoading.value = true
  try {
    await request(`/seller/products/${id}`, { method: 'DELETE' })
    await fetchProducts()
  } finally {
    storeActionLoading.value = false
  }
}

async function fetchSellerOrders() {
  sellerOrdersLoading.value = true
  try {
    const res = await request<Order[]>('/seller/orders', {
      query: {
        per_page: 20,
        ...(orderStatusFilter.value ? { status: orderStatusFilter.value } : {}),
      },
    })
    sellerOrders.value = res.data || []
  } catch {
    sellerOrders.value = []
  } finally {
    sellerOrdersLoading.value = false
  }
}

function openOrderNoteModal(orderId: string, action: 'ship' | 'reject') {
  orderModal.orderId = orderId
  orderModal.action = action
  orderModal.text = ''
  orderModal.open = true
}

async function submitOrderModal() {
  orderModal.open = false
  const body = orderModal.action === 'ship'
    ? { note: orderModal.text }
    : { reason: orderModal.text }
  await sellerAction(orderModal.orderId, orderModal.action, body)
}

async function sellerAction(orderId: string, action: 'confirm' | 'ship' | 'reject', body?: Record<string, unknown>) {
  storeActionLoading.value = true
  sellerActionMsg.value = ''
  try {
    await request(`/seller/orders/${orderId}/${action}`, { method: 'POST', body })
    sellerActionMsg.value = `Pesanan berhasil di-${action === 'confirm' ? 'konfirmasi' : action === 'ship' ? 'kirim' : 'tolak'}.`
    sellerActionErr.value = false
    await fetchSellerOrders()
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    sellerActionMsg.value = err.error?.message || 'Gagal memproses aksi pesanan.'
    sellerActionErr.value = true
  } finally {
    storeActionLoading.value = false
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