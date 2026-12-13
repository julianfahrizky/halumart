<template>
  <div class="space-y-6">
    <!-- Tabs Navigasi -->
    <div class="flex flex-wrap gap-2 mb-6">
      <button
        v-for="t in tabs"
        :key="t.value"
        @click="activeTab = t.value; onTabChange()"
        class="text-xs px-3 py-2 rounded-lg font-semibold border transition"
        :class="activeTab === t.value ? 'bg-orange-600 text-white border-orange-600' : 'border-slate-300 text-slate-600 hover:bg-slate-50'"
      >
        {{ t.label }}
      </button>
    </div>

    <!-- Feedback pesan -->
    <p v-if="adminMsg" class="text-xs rounded-xl p-3 font-semibold"
      :class="adminErr ? 'bg-red-50 text-red-700 border border-red-200' : 'bg-emerald-50 text-emerald-700 border border-emerald-200'"
    >
      {{ adminMsg }}
    </p>

    <!-- Tab: Dashboard Stats -->
    <div v-if="activeTab === 'dashboard'">
      <h1 class="text-xl font-extrabold text-slate-900 mb-5">Dashboard Admin HaluMart</h1>
      <div v-if="statsLoading" class="text-sm text-slate-500">Memuat statistik...</div>
      <div v-else-if="stats" class="grid grid-cols-2 md:grid-cols-3 gap-4">
        <div class="bg-white border border-slate-200 rounded-2xl p-5 space-y-1">
          <p class="text-xs text-slate-500 uppercase font-semibold">Total Pengguna</p>
          <p class="text-2xl font-extrabold text-slate-900">{{ stats.total_users.toLocaleString() }}</p>
        </div>
        <div class="bg-white border border-slate-200 rounded-2xl p-5 space-y-1">
          <p class="text-xs text-slate-500 uppercase font-semibold">Toko Aktif</p>
          <p class="text-2xl font-extrabold text-slate-900">{{ stats.active_stores.toLocaleString() }}</p>
        </div>
        <div class="bg-white border border-slate-200 rounded-2xl p-5 space-y-1">
          <p class="text-xs text-slate-500 uppercase font-semibold">Order Hari Ini</p>
          <p class="text-2xl font-extrabold text-orange-600">{{ stats.orders_today.toLocaleString() }}</p>
        </div>
        <div class="bg-white border border-slate-200 rounded-2xl p-5 space-y-1">
          <p class="text-xs text-slate-500 uppercase font-semibold">Total Saldo Halu Beredar</p>
          <p class="text-2xl font-extrabold text-emerald-600">{{ formatHalu(stats.total_circulating_halu) }}</p>
        </div>
        <div class="bg-white border border-slate-200 rounded-2xl p-5 space-y-1">
          <p class="text-xs text-slate-500 uppercase font-semibold">Topup Pending</p>
          <p class="text-2xl font-extrabold text-amber-600">{{ stats.pending_topups }}</p>
        </div>
        <div class="bg-white border border-slate-200 rounded-2xl p-5 space-y-1">
          <p class="text-xs text-slate-500 uppercase font-semibold">Mode Top Up</p>
          <p class="text-xl font-extrabold uppercase" :class="stats.topup_mode === 'auto' ? 'text-emerald-600' : 'text-amber-600'">{{ stats.topup_mode }}</p>
        </div>
      </div>
    </div>

    <!-- Tab: Pengguna -->
    <div v-else-if="activeTab === 'users'" class="space-y-4">
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <h2 class="text-base font-bold text-slate-900">Manajemen Pengguna</h2>
        <div class="flex gap-2">
          <input v-model="userQuery" @keyup.enter="loadUsers" type="text" placeholder="Cari nama / email..." class="px-3 py-1.5 text-xs border border-slate-300 rounded-lg bg-white" />
          <button @click="loadUsers" class="bg-slate-900 text-white px-3 py-1.5 rounded-lg text-xs font-semibold">Cari</button>
        </div>
      </div>
      <div v-if="usersLoading" class="text-sm text-slate-500">Memuat data pengguna...</div>
      <div v-else class="bg-white border border-slate-200 rounded-2xl overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="text-xs uppercase text-slate-500 bg-slate-50 border-b border-slate-200">
            <tr>
              <th class="px-5 py-3 text-left">Nama</th>
              <th class="px-5 py-3 text-left">Email</th>
              <th class="px-5 py-3 text-left">Role</th>
              <th class="px-5 py-3 text-right">Saldo Halu</th>
              <th class="px-5 py-3 text-center">Status</th>
              <th class="px-5 py-3 text-center">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-for="u in users" :key="u.id">
              <td class="px-5 py-3 font-semibold text-slate-900">{{ u.name }}</td>
              <td class="px-5 py-3 text-slate-500 text-xs">{{ u.email }}</td>
              <td class="px-5 py-3">
                <span class="text-xs px-2 py-0.5 rounded-full font-semibold"
                  :class="u.role === 'super_admin' ? 'bg-purple-100 text-purple-700' : 'bg-slate-100 text-slate-600'"
                >{{ u.role }}</span>
              </td>
              <td class="px-5 py-3 text-right font-semibold text-orange-600">{{ formatHalu(u.wallet_balance) }}</td>
              <td class="px-5 py-3 text-center">
                <span class="text-xs px-2 py-0.5 rounded-full font-semibold"
                  :class="u.status === 'active' ? 'bg-emerald-100 text-emerald-700' : 'bg-red-100 text-red-700'"
                >{{ u.status }}</span>
              </td>
              <td class="px-5 py-3 text-center">
                <div class="flex justify-center gap-2">
                  <button v-if="u.status === 'active'" @click="userAction(u.id, 'suspend')" :disabled="adminLoading" class="text-xs text-red-600 hover:underline font-semibold">Suspend</button>
                  <button v-else @click="userAction(u.id, 'activate')" :disabled="adminLoading" class="text-xs text-emerald-600 hover:underline font-semibold">Aktifkan</button>
                  <button @click="openResetPw(u)" :disabled="adminLoading" class="text-xs text-slate-600 hover:underline font-semibold">Reset PW</button>
                  <button @click="openAdjustWallet(u)" :disabled="adminLoading" class="text-xs text-orange-600 hover:underline font-semibold">Saldo</button>
                  <button v-if="u.role !== 'super_admin'" @click="openDeleteUser(u)" :disabled="adminLoading" class="text-xs text-red-700 hover:underline font-bold">Hapus</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Tab: Toko -->
    <div v-else-if="activeTab === 'stores'">
      <h2 class="text-base font-bold text-slate-900 mb-4">Manajemen Toko</h2>
      <div v-if="storesLoading" class="text-sm text-slate-500">Memuat toko...</div>
      <div v-else class="bg-white border border-slate-200 rounded-2xl overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="text-xs uppercase text-slate-500 bg-slate-50 border-b border-slate-200">
            <tr>
              <th class="px-5 py-3 text-left">Nama Toko</th>
              <th class="px-5 py-3 text-left">Kota</th>
              <th class="px-5 py-3 text-right">Omzet Virtual</th>
              <th class="px-5 py-3 text-center">Status</th>
              <th class="px-5 py-3 text-center">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-for="st in stores" :key="st.id">
              <td class="px-5 py-3 font-semibold text-slate-900">{{ st.name }}</td>
              <td class="px-5 py-3 text-xs text-slate-500">{{ st.city }}</td>
              <td class="px-5 py-3 text-right font-semibold text-orange-600">{{ formatHalu(st.virtual_revenue) }}</td>
              <td class="px-5 py-3 text-center">
                <span class="text-xs px-2 py-0.5 rounded-full font-semibold"
                  :class="st.status === 'active' ? 'bg-emerald-100 text-emerald-700' : 'bg-red-100 text-red-700'"
                >{{ st.status }}</span>
              </td>
              <td class="px-5 py-3 text-center">
                <button v-if="st.status === 'active'" @click="storeAction(st.id, 'suspend')" :disabled="adminLoading" class="text-xs text-red-600 hover:underline font-semibold">Suspend</button>
                <button v-else @click="storeAction(st.id, 'activate')" :disabled="adminLoading" class="text-xs text-emerald-600 hover:underline font-semibold">Aktifkan</button>
              </td>
            </tr>
            <tr v-if="!stores.length"><td colspan="5" class="px-5 py-6 text-center text-slate-400">Tidak ada toko.</td></tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Tab: Pesanan -->
    <div v-else-if="activeTab === 'orders'" class="space-y-4">
      <div class="flex items-center justify-between">
        <h2 class="text-base font-bold text-slate-900">Semua Pesanan</h2>
        <select v-model="adminOrderFilter" @change="loadOrders" class="text-xs px-3 py-1.5 border border-slate-300 rounded-lg bg-white">
          <option value="">Semua Status</option>
          <option value="pending_confirmation">pending_confirmation</option>
          <option value="processing">processing</option>
          <option value="shipped">shipped</option>
          <option value="in_transit">in_transit</option>
          <option value="completed">completed</option>
          <option value="cancelled">cancelled</option>
          <option value="refunded">refunded</option>
        </select>
      </div>
      <div v-if="ordersLoading" class="text-sm text-slate-500">Memuat pesanan...</div>
      <div v-else class="bg-white border border-slate-200 rounded-2xl overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="text-xs uppercase text-slate-500 bg-slate-50 border-b border-slate-200">
            <tr>
              <th class="px-5 py-3 text-left">Order</th>
              <th class="px-5 py-3 text-left">Pembeli / Toko</th>
              <th class="px-5 py-3 text-right">Total</th>
              <th class="px-5 py-3 text-center">Status</th>
              <th class="px-5 py-3 text-center">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-for="o in adminOrders" :key="o.id">
              <td class="px-5 py-3">
                <NuxtLink :to="`/orders/${o.id}`" class="font-bold text-slate-900 hover:text-orange-600 text-xs">{{ o.order_no }}</NuxtLink>
                <p class="text-[11px] text-slate-400">{{ formatDateWIB(o.created_at) }}</p>
              </td>
              <td class="px-5 py-3 text-xs">
                <p class="font-semibold text-slate-800">{{ o.buyer_name }}</p>
                <p class="text-slate-500">🏪 {{ o.store_name }}</p>
              </td>
              <td class="px-5 py-3 text-right font-bold text-orange-600">{{ formatHalu(o.total) }}</td>
              <td class="px-5 py-3 text-center">
                <span class="text-xs px-2 py-0.5 rounded-full font-semibold bg-slate-100 text-slate-700">{{ o.status }}</span>
              </td>
              <td class="px-5 py-3 text-center">
                <div class="flex justify-center gap-2">
                  <button
                    v-if="!['completed', 'cancelled', 'refunded'].includes(o.status)"
                    @click="refundOrder(o.id)"
                    :disabled="adminLoading"
                    class="text-xs bg-red-50 text-red-700 border border-red-200 px-2 py-1 rounded font-semibold hover:bg-red-100"
                  >Refund Darurat</button>
                  <NuxtLink :to="`/orders/${o.id}`" class="text-xs text-orange-600 hover:underline font-semibold py-1">Detail</NuxtLink>
                </div>
              </td>
            </tr>
            <tr v-if="!adminOrders.length"><td colspan="5" class="px-5 py-6 text-center text-slate-400">Tidak ada pesanan.</td></tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Tab: Top Up -->
    <div v-else-if="activeTab === 'topups'">
      <h2 class="text-base font-bold text-slate-900 mb-4">Approval Top Up Halu</h2>
      <div v-if="topupsLoading" class="text-sm text-slate-500">Memuat data topup...</div>
      <div v-else class="bg-white border border-slate-200 rounded-2xl overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="text-xs uppercase text-slate-500 bg-slate-50 border-b border-slate-200">
            <tr>
              <th class="px-5 py-3 text-left">User</th>
              <th class="px-5 py-3 text-right">Nominal</th>
              <th class="px-5 py-3 text-left">Kanal</th>
              <th class="px-5 py-3 text-left">Kode Bayar</th>
              <th class="px-5 py-3 text-center">Status</th>
              <th class="px-5 py-3 text-left">Waktu</th>
              <th class="px-5 py-3 text-center">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-for="t in topups" :key="t.id">
              <td class="px-5 py-3">
                <p class="font-semibold text-slate-900 text-xs">{{ t.user_name }}</p>
                <p class="text-slate-400 text-xs">{{ t.user_email }}</p>
              </td>
              <td class="px-5 py-3 text-right font-bold text-orange-600">{{ formatHalu(t.amount) }}</td>
              <td class="px-5 py-3 text-xs text-slate-500">{{ t.channel_label }}</td>
              <td class="px-5 py-3"><code class="text-xs bg-slate-100 px-1.5 py-0.5 rounded">{{ t.halu_payment_code }}</code></td>
              <td class="px-5 py-3 text-center">
                <span class="text-xs px-2 py-0.5 rounded-full font-semibold"
                  :class="t.status === 'approved' ? 'bg-emerald-100 text-emerald-700' : t.status === 'pending' ? 'bg-amber-100 text-amber-700' : 'bg-red-100 text-red-700'"
                >{{ t.status }}</span>
              </td>
              <td class="px-5 py-3 text-xs text-slate-500">{{ formatDateWIB(t.created_at) }}</td>
              <td class="px-5 py-3 text-center">
                <div v-if="t.status === 'pending'" class="flex justify-center gap-2">
                  <button @click="topupAction(t.id, 'approve')" :disabled="adminLoading" class="text-xs bg-emerald-50 text-emerald-700 border border-emerald-200 px-2 py-1 rounded-lg font-semibold hover:bg-emerald-100">Approve</button>
                  <button @click="topupAction(t.id, 'reject')" :disabled="adminLoading" class="text-xs bg-red-50 text-red-700 border border-red-200 px-2 py-1 rounded-lg font-semibold hover:bg-red-100">Reject</button>
                </div>
                <span v-else class="text-xs text-slate-400">—</span>
              </td>
            </tr>
            <tr v-if="!topups.length"><td colspan="7" class="px-5 py-6 text-center text-slate-400">Tidak ada data topup.</td></tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Tab: Produk Admin -->
    <div v-else-if="activeTab === 'products'">
      <h2 class="text-base font-bold text-slate-900 mb-4">Moderasi Produk</h2>
      <div v-if="adminProductsLoading" class="text-sm text-slate-500">Memuat produk...</div>
      <div v-else class="bg-white border border-slate-200 rounded-2xl overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="text-xs uppercase text-slate-500 bg-slate-50 border-b border-slate-200">
            <tr>
              <th class="px-5 py-3 text-left">Produk</th>
              <th class="px-5 py-3 text-left">Toko</th>
              <th class="px-5 py-3 text-left">Kategori</th>
              <th class="px-5 py-3 text-center">Status</th>
              <th class="px-5 py-3 text-center">Featured</th>
              <th class="px-5 py-3 text-center">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-for="p in adminProducts" :key="p.id">
              <td class="px-5 py-3">
                <NuxtLink :to="`/products/${p.slug}`" class="font-semibold text-slate-900 hover:text-orange-600 text-xs line-clamp-2">{{ p.title }}</NuxtLink>
              </td>
              <td class="px-5 py-3 text-xs text-slate-500">{{ p.store_name }}</td>
              <td class="px-5 py-3 text-xs text-slate-500">{{ p.category_name }}</td>
              <td class="px-5 py-3 text-center">
                <span class="text-xs px-2 py-0.5 rounded-full font-semibold"
                  :class="p.status === 'active' ? 'bg-emerald-100 text-emerald-700' : p.status === 'suspended' ? 'bg-red-100 text-red-700' : 'bg-slate-100 text-slate-600'"
                >{{ p.status }}</span>
              </td>
              <td class="px-5 py-3 text-center text-xs">{{ p.is_featured ? '⭐ Ya' : '—' }}</td>
              <td class="px-5 py-3 text-center">
                <div class="flex justify-center gap-2">
                  <button v-if="p.status !== 'active'" @click="moderateProduct(p.id, 'active', p.is_featured)" :disabled="adminLoading" class="text-xs text-emerald-600 hover:underline font-semibold">Aktifkan</button>
                  <button v-if="p.status !== 'suspended'" @click="moderateProduct(p.id, 'suspended', p.is_featured)" :disabled="adminLoading" class="text-xs text-red-600 hover:underline font-semibold">Tangguhkan</button>
                  <button @click="moderateProduct(p.id, p.status, !p.is_featured)" :disabled="adminLoading" class="text-xs text-orange-600 hover:underline font-semibold">{{ p.is_featured ? 'Unfeature' : 'Feature' }}</button>
                </div>
              </td>
            </tr>
            <tr v-if="!adminProducts.length"><td colspan="6" class="px-5 py-6 text-center text-slate-400">Tidak ada produk.</td></tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Tab: Ledger & Rekonsiliasi -->
    <div v-else-if="activeTab === 'ledger'" class="space-y-4">
      <div class="flex items-center justify-between">
        <h2 class="text-base font-bold text-slate-900">Ledger Global &amp; Rekonsiliasi</h2>
        <button @click="reconcileLedger" :disabled="adminLoading" class="bg-slate-900 hover:bg-slate-800 text-white px-4 py-2 rounded-lg text-xs font-bold">
          Cek Rekonsiliasi Ledger
        </button>
      </div>

      <div v-if="reconcileResult" class="p-4 rounded-xl border text-xs space-y-1"
        :class="reconcileResult.healthy ? 'bg-emerald-50 border-emerald-200 text-emerald-800' : 'bg-red-50 border-red-200 text-red-800'"
      >
        <p class="font-bold">
          {{ reconcileResult.healthy ? '✓ Ledger Sehat (0 mismatch)' : `⚠ Ditemukan ${reconcileResult.mismatch_count} mismatch` }}
        </p>
        <p>Total dompet diperiksa: {{ reconcileResult.total_wallets }}</p>
      </div>

      <div v-if="ledgerLoading" class="text-sm text-slate-500">Memuat mutasi ledger...</div>
      <div v-else class="bg-white border border-slate-200 rounded-2xl overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="text-xs uppercase text-slate-500 bg-slate-50 border-b border-slate-200">
            <tr>
              <th class="px-5 py-3 text-left">Waktu</th>
              <th class="px-5 py-3 text-left">Pengguna</th>
              <th class="px-5 py-3 text-left">Tipe</th>
              <th class="px-5 py-3 text-left">Catatan</th>
              <th class="px-5 py-3 text-right">Nominal</th>
              <th class="px-5 py-3 text-right">Saldo Akhir</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-for="row in ledgerRows" :key="row.id">
              <td class="px-5 py-3 text-xs text-slate-500 whitespace-nowrap">{{ formatDateWIB(row.created_at) }}</td>
              <td class="px-5 py-3 text-xs">
                <p class="font-semibold text-slate-800">{{ row.user_name }}</p>
                <p class="text-slate-400">{{ row.user_email }}</p>
              </td>
              <td class="px-5 py-3 text-xs font-semibold">{{ row.type }}</td>
              <td class="px-5 py-3 text-xs text-slate-500">{{ row.note || '-' }}</td>
              <td class="px-5 py-3 text-right text-xs font-bold" :class="row.direction === 'credit' ? 'text-emerald-600' : 'text-red-600'">
                {{ row.direction === 'credit' ? '+' : '-' }}{{ formatHalu(row.amount) }}
              </td>
              <td class="px-5 py-3 text-right text-xs font-semibold">{{ formatHalu(row.balance_after) }}</td>
            </tr>
            <tr v-if="!ledgerRows.length"><td colspan="6" class="px-5 py-6 text-center text-slate-400">Tidak ada mutasi ledger.</td></tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Tab: Voucher -->
    <div v-else-if="activeTab === 'vouchers'">
      <div class="flex items-center justify-between mb-4">
        <h2 class="text-base font-bold text-slate-900">Manajemen Voucher</h2>
        <button @click="showAddVoucher = true" class="bg-orange-600 hover:bg-orange-700 text-white px-4 py-2 rounded-lg text-xs font-bold">+ Buat Voucher</button>
      </div>
      <div v-if="vouchersLoading" class="text-sm text-slate-500">Memuat voucher...</div>
      <div v-else class="bg-white border border-slate-200 rounded-2xl overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="text-xs uppercase text-slate-500 bg-slate-50 border-b border-slate-200">
            <tr>
              <th class="px-5 py-3 text-left">Kode</th>
              <th class="px-5 py-3 text-left">Tujuan</th>
              <th class="px-5 py-3 text-right">Nilai</th>
              <th class="px-5 py-3 text-right">Kuota</th>
              <th class="px-5 py-3 text-center">Status</th>
              <th class="px-5 py-3 text-center">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-for="v in vouchers" :key="v.id">
              <td class="px-5 py-3"><code class="text-xs font-bold bg-slate-100 px-2 py-0.5 rounded">{{ v.code }}</code></td>
              <td class="px-5 py-3 text-xs text-slate-500">{{ v.purpose }}</td>
              <td class="px-5 py-3 text-right text-xs">{{ v.discount_type === 'percent' ? `${v.value}%` : formatHalu(v.value) }}</td>
              <td class="px-5 py-3 text-right text-xs">{{ v.used }}/{{ v.quota }}</td>
              <td class="px-5 py-3 text-center">
                <span class="text-xs px-2 py-0.5 rounded-full font-semibold"
                  :class="v.is_active ? 'bg-emerald-100 text-emerald-700' : 'bg-slate-100 text-slate-600'"
                >{{ v.is_active ? 'Aktif' : 'Nonaktif' }}</span>
              </td>
              <td class="px-5 py-3 text-center">
                <div class="flex justify-center gap-3">
                  <button @click="toggleVoucherActive(v)" :disabled="adminLoading" class="text-xs text-slate-600 hover:underline font-semibold">
                    {{ v.is_active ? 'Nonaktifkan' : 'Aktifkan' }}
                  </button>
                  <button @click="deleteVoucher(v.id)" :disabled="adminLoading" class="text-xs text-red-600 hover:underline font-semibold">Hapus</button>
                </div>
              </td>
            </tr>
            <tr v-if="!vouchers.length"><td colspan="6" class="px-5 py-6 text-center text-slate-400">Belum ada voucher.</td></tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Tab: Pengaturan & Konten -->
    <div v-else-if="activeTab === 'settings'" class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <form @submit.prevent="saveSettings" class="bg-white border border-slate-200 rounded-2xl p-6 space-y-4">
        <h2 class="text-base font-bold text-slate-900">Pengaturan Sistem HaluMart</h2>
        <div>
          <label class="block text-xs font-semibold text-slate-600 mb-1">Mode Top Up</label>
          <select v-model="settingsForm.topup_mode" class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white">
            <option value="auto">auto (Instan Otomatis)</option>
            <option value="manual">manual (Approval Admin)</option>
          </select>
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-xs font-semibold text-slate-600 mb-1">Bonus Daftar</label>
            <input v-model.number="settingsForm.signup_bonus_amount" type="number" min="0" class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
          </div>
          <div>
            <label class="block text-xs font-semibold text-slate-600 mb-1">Klaim Harian</label>
            <input v-model.number="settingsForm.daily_claim_amount" type="number" min="0" class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
          </div>
          <div>
            <label class="block text-xs font-semibold text-slate-600 mb-1">Limit Top Up Harian</label>
            <input v-model.number="settingsForm.daily_topup_limit" type="number" min="0" class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
          </div>
          <div>
            <label class="block text-xs font-semibold text-slate-600 mb-1">Maks Saldo Dompet</label>
            <input v-model.number="settingsForm.max_wallet_balance" type="number" min="0" class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
          </div>
        </div>
        <label class="flex items-center gap-2 text-xs text-slate-700 cursor-pointer">
          <input v-model="settingsForm.maintenance_mode" type="checkbox" class="accent-orange-600" />
          <span>Mode Maintenance</span>
        </label>
        <button type="submit" :disabled="adminLoading" class="bg-orange-600 hover:bg-orange-700 text-white px-5 py-2 rounded-lg text-xs font-bold">
          Simpan Pengaturan
        </button>
      </form>

      <!-- Kategori -->
      <div class="bg-white border border-slate-200 rounded-2xl p-6 space-y-4">
        <h2 class="text-base font-bold text-slate-900">Kategori Produk</h2>
        <form @submit.prevent="createCategory" class="flex gap-2">
          <input v-model="newCategoryName" type="text" required placeholder="Nama kategori baru..." class="flex-1 px-3 py-2 border border-slate-300 rounded-lg text-sm" />
          <button type="submit" :disabled="adminLoading" class="bg-slate-900 text-white px-4 py-2 rounded-lg text-xs font-bold">+ Tambah</button>
        </form>
        <div class="divide-y divide-slate-100 text-xs">
          <div v-for="c in adminCategories" :key="c.id" class="py-2 flex items-center justify-between">
            <span class="font-semibold text-slate-800">{{ c.name }} <span class="text-slate-400">({{ c.slug }})</span></span>
            <button @click="deleteCategory(c.id)" :disabled="adminLoading" class="text-red-600 hover:underline font-semibold">Hapus</button>
          </div>
        </div>
      </div>
    </div>

    <!-- Tab: Audit Log -->
    <div v-else-if="activeTab === 'audit'">
      <h2 class="text-base font-bold text-slate-900 mb-4">Audit Log</h2>
      <div v-if="auditLoading" class="text-sm text-slate-500">Memuat log...</div>
      <div v-else class="bg-white border border-slate-200 rounded-2xl overflow-x-auto">
        <table class="w-full text-sm">
          <thead class="text-xs uppercase text-slate-500 bg-slate-50 border-b border-slate-200">
            <tr>
              <th class="px-5 py-3 text-left">Waktu</th>
              <th class="px-5 py-3 text-left">Admin</th>
              <th class="px-5 py-3 text-left">Aksi</th>
              <th class="px-5 py-3 text-left">Entitas</th>
              <th class="px-5 py-3 text-left">Alasan</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-for="log in auditLogs" :key="log.id">
              <td class="px-5 py-3 text-xs text-slate-500 whitespace-nowrap">{{ formatDateWIB(log.created_at) }}</td>
              <td class="px-5 py-3 text-xs font-semibold text-slate-800">{{ log.admin_name || log.admin_id }}</td>
              <td class="px-5 py-3 text-xs"><code class="bg-slate-100 px-1.5 py-0.5 rounded">{{ log.action }}</code></td>
              <td class="px-5 py-3 text-xs text-slate-500">{{ log.entity }} {{ log.entity_id ? `#${log.entity_id.slice(0, 8)}` : '' }}</td>
              <td class="px-5 py-3 text-xs text-slate-500">{{ log.reason || '—' }}</td>
            </tr>
            <tr v-if="!auditLogs.length"><td colspan="5" class="px-5 py-6 text-center text-slate-400">Tidak ada log audit.</td></tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Modal Tambah Voucher -->
    <div v-if="showAddVoucher" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
      <div class="bg-white rounded-2xl p-6 max-w-md w-full space-y-4">
        <div class="flex items-center justify-between">
          <h3 class="font-bold text-slate-900">Buat Voucher Baru</h3>
          <button @click="showAddVoucher = false" class="text-slate-400 hover:text-slate-600">✕</button>
        </div>
        <form @submit.prevent="createVoucher" class="space-y-3">
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-xs font-semibold text-slate-600 mb-1">Kode</label>
              <input v-model="newVoucher.code" type="text" required class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm uppercase" />
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-600 mb-1">Tujuan</label>
              <select v-model="newVoucher.purpose" class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white">
                <option value="wallet_topup">Wallet Topup</option>
                <option value="checkout_discount">Checkout Discount</option>
              </select>
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-600 mb-1">Tipe Diskon</label>
              <select v-model="newVoucher.discount_type" class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white">
                <option value="fixed">Fixed</option>
                <option value="percent" :disabled="newVoucher.purpose === 'wallet_topup'">Persen</option>
              </select>
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-600 mb-1">Nilai</label>
              <input v-model.number="newVoucher.value" type="number" min="1" required class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-600 mb-1">Kuota</label>
              <input v-model.number="newVoucher.quota" type="number" min="1" required class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-600 mb-1">Min. Belanja</label>
              <input v-model.number="newVoucher.min_spend" type="number" min="0" required class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-600 mb-1">Berlaku Mulai</label>
              <input v-model="newVoucher.starts_at" type="datetime-local" required class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-600 mb-1">Berlaku Hingga</label>
              <input v-model="newVoucher.ends_at" type="datetime-local" required class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            </div>
          </div>
          <button type="submit" :disabled="adminLoading" class="w-full bg-orange-600 hover:bg-orange-700 text-white py-2.5 rounded-xl font-bold text-sm">
            {{ adminLoading ? 'Membuat...' : 'Buat Voucher' }}
          </button>
        </form>
      </div>
    </div>

    <!-- Modal Reset Password User -->
    <div v-if="resetPwModal.open" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
      <div class="bg-white rounded-2xl p-6 max-w-sm w-full space-y-4">
        <div class="flex items-center justify-between">
          <h3 class="font-bold text-slate-900">Reset Password: {{ resetPwModal.userName }}</h3>
          <button @click="resetPwModal.open = false" class="text-slate-400 hover:text-slate-600">✕</button>
        </div>
        <form @submit.prevent="submitResetPw" class="space-y-3">
          <div>
            <label class="block text-xs font-semibold text-slate-600 mb-1">Kata Sandi Baru (min. 8 karakter)</label>
            <input v-model="resetPwModal.newPassword" type="password" required minlength="8" class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
          </div>
          <button type="submit" :disabled="adminLoading" class="w-full bg-slate-900 hover:bg-slate-800 text-white py-2.5 rounded-xl font-bold text-sm">
            Reset Kata Sandi
          </button>
        </form>
      </div>
    </div>

    <!-- Modal Penyesuaian Saldo User -->
    <div v-if="adjustModal.open" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
      <div class="bg-white rounded-2xl p-6 max-w-sm w-full space-y-4">
        <div class="flex items-center justify-between">
          <h3 class="font-bold text-slate-900">Adjust Saldo: {{ adjustModal.userName }}</h3>
          <button @click="adjustModal.open = false" class="text-slate-400 hover:text-slate-600">✕</button>
        </div>
        <form @submit.prevent="submitAdjustWallet" class="space-y-3">
          <div>
            <label class="block text-xs font-semibold text-slate-600 mb-1">Arah Mutasi</label>
            <select v-model="adjustModal.direction" class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm bg-white">
              <option value="credit">Credit (+ Tambah Saldo)</option>
              <option value="debit">Debit (- Kurangi Saldo)</option>
            </select>
          </div>
          <div>
            <label class="block text-xs font-semibold text-slate-600 mb-1">Nominal</label>
            <input v-model.number="adjustModal.amount" type="number" min="1" required class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
          </div>
          <div>
            <label class="block text-xs font-semibold text-slate-600 mb-1">Alasan (min. 3 karakter)</label>
            <input v-model="adjustModal.reason" type="text" required minlength="3" class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
          </div>
          <button type="submit" :disabled="adminLoading" class="w-full bg-orange-600 hover:bg-orange-700 text-white py-2.5 rounded-xl font-bold text-sm">
            Proses Penyesuaian
          </button>
        </form>
      </div>
    </div>

    <!-- Modal Konfirmasi Hapus User -->
    <div v-if="deleteUserModal.open" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
      <div class="bg-white rounded-2xl p-6 max-w-md w-full space-y-4">
        <div class="flex items-center justify-between">
          <h3 class="font-bold text-red-700">Hapus Akun Permanen</h3>
          <button @click="deleteUserModal.open = false" class="text-slate-400 hover:text-slate-600">✕</button>
        </div>
        <div class="bg-red-50 border border-red-200 rounded-xl p-3 text-xs text-red-800 space-y-1">
          <p class="font-bold">{{ deleteUserModal.userName }} ({{ deleteUserModal.userEmail }})</p>
          <p>Tindakan ini akan menghapus <strong>akun pengguna, toko miliknya (jika ada), serta seluruh produk di dalam toko tersebut</strong> secara permanen dan tidak dapat dibatalkan.</p>
        </div>
        <form @submit.prevent="submitDeleteUser" class="space-y-3">
          <div>
            <label class="block text-xs font-semibold text-slate-600 mb-1">Alasan Penghapusan (opsional)</label>
            <input v-model="deleteUserModal.reason" type="text" placeholder="Contoh: Akun duplikat / pelanggaran" class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
          </div>
          <div class="flex gap-2 pt-1">
            <button type="button" @click="deleteUserModal.open = false" :disabled="adminLoading" class="flex-1 border border-slate-300 text-slate-700 hover:bg-slate-50 py-2.5 rounded-xl font-semibold text-sm">
              Batal
            </button>
            <button type="submit" :disabled="adminLoading" class="flex-1 bg-red-600 hover:bg-red-700 text-white py-2.5 rounded-xl font-bold text-sm">
              {{ adminLoading ? 'Menghapus...' : 'Ya, Hapus Permanen' }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type {
  AdminDashboardStats,
  AdminLedgerRow,
  AdminProductRow,
  AdminTopupRow,
  AdminUserRow,
  ApiEnvelope,
  AuditLog,
  Category,
  Order,
  Store,
  Voucher,
} from '~/types/api'

definePageMeta({ layout: 'admin' })

const { request } = useApi()
const { formatHalu, formatDateWIB } = useFormat()

const tabs = [
  { label: 'Dashboard', value: 'dashboard' },
  { label: 'Pengguna', value: 'users' },
  { label: 'Toko', value: 'stores' },
  { label: 'Pesanan', value: 'orders' },
  { label: 'Top Up', value: 'topups' },
  { label: 'Produk', value: 'products' },
  { label: 'Ledger', value: 'ledger' },
  { label: 'Voucher', value: 'vouchers' },
  { label: 'Pengaturan', value: 'settings' },
  { label: 'Audit Log', value: 'audit' },
]

const activeTab = ref('dashboard')
const adminLoading = ref(false)
const adminMsg = ref('')
const adminErr = ref(false)

// Stats
const stats = ref<AdminDashboardStats | null>(null)
const statsLoading = ref(true)

// Users
const users = ref<AdminUserRow[]>([])
const usersLoading = ref(false)
const userQuery = ref('')
const resetPwModal = reactive({ open: false, userId: '', userName: '', newPassword: '' })
const adjustModal = reactive({ open: false, userId: '', userName: '', direction: 'credit' as 'credit' | 'debit', amount: 100000, reason: '' })
const deleteUserModal = reactive({ open: false, userId: '', userName: '', userEmail: '', reason: '' })

// Stores
const stores = ref<Store[]>([])
const storesLoading = ref(false)

// Orders
const adminOrders = ref<Order[]>([])
const ordersLoading = ref(false)
const adminOrderFilter = ref('')

// Topups
const topups = ref<AdminTopupRow[]>([])
const topupsLoading = ref(false)

// Products
const adminProducts = ref<AdminProductRow[]>([])
const adminProductsLoading = ref(false)

// Ledger
const ledgerRows = ref<AdminLedgerRow[]>([])
const ledgerLoading = ref(false)
const reconcileResult = ref<{ healthy: boolean; mismatch_count: number; total_wallets: number } | null>(null)

// Vouchers
const vouchers = ref<Voucher[]>([])
const vouchersLoading = ref(false)
const showAddVoucher = ref(false)
const newVoucher = reactive({
  code: '',
  purpose: 'wallet_topup',
  discount_type: 'fixed',
  value: 100000,
  quota: 100,
  min_spend: 0,
  per_user_limit: 1,
  starts_at: '',
  ends_at: '',
  is_active: true,
})

// Settings & Categories
const settingsForm = reactive({
  topup_mode: 'auto',
  maintenance_mode: false,
  signup_bonus_amount: 1000000,
  daily_claim_amount: 50000,
  daily_topup_limit: 20000000,
  max_wallet_balance: 100000000,
})
const adminCategories = ref<Category[]>([])
const newCategoryName = ref('')

// Audit
const auditLogs = ref<AuditLog[]>([])
const auditLoading = ref(false)

onMounted(async () => {
  await loadStats()
})

async function loadStats() {
  statsLoading.value = true
  try {
    const res = await request<AdminDashboardStats>('/admin/dashboard/stats')
    stats.value = res.data
  } catch {
    stats.value = null
  } finally {
    statsLoading.value = false
  }
}

function onTabChange() {
  adminMsg.value = ''
  if (activeTab.value === 'users') loadUsers()
  else if (activeTab.value === 'stores') loadStores()
  else if (activeTab.value === 'orders') loadOrders()
  else if (activeTab.value === 'topups') loadTopups()
  else if (activeTab.value === 'products') loadProducts()
  else if (activeTab.value === 'ledger') loadLedger()
  else if (activeTab.value === 'vouchers') loadVouchers()
  else if (activeTab.value === 'settings') loadSettingsAndCategories()
  else if (activeTab.value === 'audit') loadAudit()
}

async function loadUsers() {
  usersLoading.value = true
  try {
    const res = await request<AdminUserRow[]>('/admin/users', { query: { per_page: 50, ...(userQuery.value ? { q: userQuery.value } : {}) } })
    users.value = res.data || []
  } finally {
    usersLoading.value = false
  }
}

async function loadStores() {
  storesLoading.value = true
  try {
    const res = await request<Store[]>('/admin/stores', { query: { per_page: 50 } })
    stores.value = res.data || []
  } finally {
    storesLoading.value = false
  }
}

async function loadOrders() {
  ordersLoading.value = true
  try {
    const res = await request<Order[]>('/admin/orders', {
      query: { per_page: 50, ...(adminOrderFilter.value ? { status: adminOrderFilter.value } : {}) },
    })
    adminOrders.value = res.data || []
  } finally {
    ordersLoading.value = false
  }
}

async function loadTopups() {
  topupsLoading.value = true
  try {
    const res = await request<AdminTopupRow[]>('/admin/topups', { query: { per_page: 50 } })
    topups.value = res.data || []
  } finally {
    topupsLoading.value = false
  }
}

async function loadProducts() {
  adminProductsLoading.value = true
  try {
    const res = await request<AdminProductRow[]>('/admin/products', { query: { per_page: 50 } })
    adminProducts.value = res.data || []
  } finally {
    adminProductsLoading.value = false
  }
}

async function loadLedger() {
  ledgerLoading.value = true
  try {
    const res = await request<AdminLedgerRow[]>('/admin/ledger', { query: { per_page: 50 } })
    ledgerRows.value = res.data || []
  } finally {
    ledgerLoading.value = false
  }
}

async function reconcileLedger() {
  adminLoading.value = true
  try {
    const res = await request<{ healthy: boolean; mismatch_count: number; total_wallets: number }>('/admin/ledger/reconcile')
    reconcileResult.value = res.data
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    setMsg(err.error?.message || 'Gagal rekonsiliasi ledger.', true)
  } finally {
    adminLoading.value = false
  }
}

async function loadVouchers() {
  vouchersLoading.value = true
  try {
    const res = await request<Voucher[]>('/admin/vouchers')
    vouchers.value = res.data || []
  } finally {
    vouchersLoading.value = false
  }
}

async function loadSettingsAndCategories() {
  const [stRes, catRes] = await Promise.all([
    request<Record<string, unknown>>('/admin/settings').catch(() => null),
    request<Category[]>('/categories').catch(() => null),
  ])
  if (stRes?.data) {
    settingsForm.topup_mode = String(stRes.data.topup_mode || 'auto')
    settingsForm.maintenance_mode = Boolean(stRes.data.maintenance_mode)
    settingsForm.signup_bonus_amount = Number(stRes.data.signup_bonus_amount ?? 1000000)
    settingsForm.daily_claim_amount = Number(stRes.data.daily_claim_amount ?? 50000)
    settingsForm.daily_topup_limit = Number(stRes.data.daily_topup_limit ?? 20000000)
    settingsForm.max_wallet_balance = Number(stRes.data.max_wallet_balance ?? 100000000)
  }
  if (catRes?.data) {
    adminCategories.value = catRes.data
  }
}

async function loadAudit() {
  auditLoading.value = true
  try {
    const res = await request<AuditLog[]>('/admin/audit-logs', { query: { per_page: 50 } })
    auditLogs.value = res.data || []
  } finally {
    auditLoading.value = false
  }
}

function setMsg(msg: string, err = false) {
  adminMsg.value = msg
  adminErr.value = err
  setTimeout(() => { adminMsg.value = '' }, 5000)
}

async function userAction(userId: string, action: 'suspend' | 'activate') {
  adminLoading.value = true
  try {
    await request(`/admin/users/${userId}/${action}`, { method: 'POST', body: { reason: `Aksi admin: ${action}` } })
    setMsg(`User berhasil di-${action}.`)
    await loadUsers()
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    setMsg(err.error?.message || 'Gagal.', true)
  } finally {
    adminLoading.value = false
  }
}

function openResetPw(u: AdminUserRow) {
  resetPwModal.userId = u.id
  resetPwModal.userName = u.name
  resetPwModal.newPassword = ''
  resetPwModal.open = true
}

async function submitResetPw() {
  adminLoading.value = true
  try {
    await request(`/admin/users/${resetPwModal.userId}/reset-password`, {
      method: 'POST',
      body: { new_password: resetPwModal.newPassword },
    })
    resetPwModal.open = false
    setMsg('Kata sandi pengguna berhasil direset.')
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    setMsg(err.error?.message || 'Gagal reset kata sandi.', true)
  } finally {
    adminLoading.value = false
  }
}

function openAdjustWallet(u: AdminUserRow) {
  adjustModal.userId = u.id
  adjustModal.userName = u.name
  adjustModal.direction = 'credit'
  adjustModal.amount = 100000
  adjustModal.reason = ''
  adjustModal.open = true
}

async function submitAdjustWallet() {
  adminLoading.value = true
  try {
    await request(`/admin/wallets/${adjustModal.userId}/adjust`, {
      method: 'POST',
      body: { direction: adjustModal.direction, amount: adjustModal.amount, reason: adjustModal.reason },
    })
    adjustModal.open = false
    setMsg('Saldo Halu pengguna berhasil disesuaikan.')
    await loadUsers()
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    setMsg(err.error?.message || 'Gagal menyesuaikan saldo.', true)
  } finally {
    adminLoading.value = false
  }
}

function openDeleteUser(u: AdminUserRow) {
  deleteUserModal.userId = u.id
  deleteUserModal.userName = u.name
  deleteUserModal.userEmail = u.email
  deleteUserModal.reason = ''
  deleteUserModal.open = true
}

async function submitDeleteUser() {
  adminLoading.value = true
  try {
    const res = await request<{
      deleted: boolean
      deleted_name: string
      deleted_store?: string
      deleted_products: number
    }>(`/admin/users/${deleteUserModal.userId}`, {
      method: 'DELETE',
      body: { reason: deleteUserModal.reason },
    })
    deleteUserModal.open = false
    const storeInfo = res.data?.deleted_store
      ? ` beserta toko "${res.data.deleted_store}" dan ${res.data.deleted_products} produk`
      : ''
    setMsg(`Akun ${res.data?.deleted_name || deleteUserModal.userName}${storeInfo} berhasil dihapus permanen.`)
    await Promise.all([loadUsers(), loadStats()])
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    deleteUserModal.open = false
    setMsg(err.error?.message || 'Gagal menghapus pengguna.', true)
  } finally {
    adminLoading.value = false
  }
}

async function storeAction(storeId: string, action: 'suspend' | 'activate') {
  adminLoading.value = true
  try {
    await request(`/admin/stores/${storeId}/${action}`, { method: 'POST', body: { reason: `Aksi admin: ${action}` } })
    setMsg(`Toko berhasil di-${action}.`)
    await loadStores()
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    setMsg(err.error?.message || 'Gagal.', true)
  } finally {
    adminLoading.value = false
  }
}

async function refundOrder(orderId: string) {
  adminLoading.value = true
  try {
    await request(`/admin/orders/${orderId}/refund`, {
      method: 'POST',
      body: { reason: 'Refund darurat oleh Super Admin' },
    })
    setMsg('Pesanan berhasil di-refund ke dompet pembeli.')
    await loadOrders()
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    setMsg(err.error?.message || 'Gagal melakukan refund.', true)
  } finally {
    adminLoading.value = false
  }
}

async function topupAction(topupId: string, action: 'approve' | 'reject') {
  adminLoading.value = true
  try {
    await request(`/admin/topups/${topupId}/${action}`, { method: 'POST', body: { note: action === 'approve' ? 'Disetujui admin' : 'Ditolak admin' } })
    setMsg(`Top Up berhasil di-${action}.`)
    await Promise.all([loadTopups(), loadStats()])
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    setMsg(err.error?.message || 'Gagal.', true)
  } finally {
    adminLoading.value = false
  }
}

async function moderateProduct(productId: string, status: string, isFeatured: boolean) {
  adminLoading.value = true
  try {
    await request(`/admin/products/${productId}/moderate`, {
      method: 'PUT',
      body: { status, is_featured: isFeatured },
    })
    setMsg('Produk berhasil dimoderasi.')
    const p = adminProducts.value.find((x) => x.id === productId)
    if (p) { p.status = status; p.is_featured = isFeatured }
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    setMsg(err.error?.message || 'Gagal.', true)
  } finally {
    adminLoading.value = false
  }
}

async function createVoucher() {
  adminLoading.value = true
  try {
    const res = await request<Voucher>('/admin/vouchers', {
      method: 'POST',
      body: {
        ...newVoucher,
        starts_at: new Date(newVoucher.starts_at).toISOString(),
        ends_at: new Date(newVoucher.ends_at).toISOString(),
      },
    })
    vouchers.value.unshift(res.data)
    showAddVoucher.value = false
    setMsg('Voucher berhasil dibuat!')
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    setMsg(err.error?.message || 'Gagal membuat voucher.', true)
  } finally {
    adminLoading.value = false
  }
}

async function toggleVoucherActive(v: Voucher) {
  adminLoading.value = true
  try {
    const res = await request<Voucher>(`/admin/vouchers/${v.id}`, {
      method: 'PUT',
      body: { quota: v.quota, per_user_limit: v.per_user_limit, is_active: !v.is_active },
    })
    v.is_active = res.data.is_active
    setMsg('Status voucher diperbarui.')
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    setMsg(err.error?.message || 'Gagal memperbarui voucher.', true)
  } finally {
    adminLoading.value = false
  }
}

async function deleteVoucher(voucherId: string) {
  adminLoading.value = true
  try {
    await request(`/admin/vouchers/${voucherId}`, { method: 'DELETE' })
    vouchers.value = vouchers.value.filter((v) => v.id !== voucherId)
    setMsg('Voucher berhasil dihapus.')
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    setMsg(err.error?.message || 'Gagal menghapus voucher.', true)
  } finally {
    adminLoading.value = false
  }
}

async function saveSettings() {
  adminLoading.value = true
  try {
    await request('/admin/settings', { method: 'PUT', body: { ...settingsForm } })
    setMsg('Pengaturan sistem berhasil disimpan.')
    await loadStats()
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    setMsg(err.error?.message || 'Gagal menyimpan pengaturan.', true)
  } finally {
    adminLoading.value = false
  }
}

async function createCategory() {
  adminLoading.value = true
  try {
    await request('/admin/categories', { method: 'POST', body: { name: newCategoryName.value, sort_order: 0 } })
    newCategoryName.value = ''
    setMsg('Kategori berhasil ditambahkan.')
    await loadSettingsAndCategories()
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    setMsg(err.error?.message || 'Gagal menambah kategori.', true)
  } finally {
    adminLoading.value = false
  }
}

async function deleteCategory(catId: string) {
  adminLoading.value = true
  try {
    await request(`/admin/categories/${catId}`, { method: 'DELETE' })
    setMsg('Kategori berhasil dihapus.')
    await loadSettingsAndCategories()
  } catch (e: unknown) {
    const err = e as ApiEnvelope<null>
    setMsg(err.error?.message || 'Kategori masih digunakan.', true)
  } finally {
    adminLoading.value = false
  }
} 
</script> 