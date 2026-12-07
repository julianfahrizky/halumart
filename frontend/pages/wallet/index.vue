<template>
  <div class="max-w-5xl mx-auto px-4 sm:px-6 lg:px-8 py-10 sm:py-12 space-y-8">
    <div v-if="!authStore.isAuthenticated" class="bg-white border border-[#E5DDD0] rounded-3xl p-10 sm:p-12 text-center space-y-4 shadow-sm">
      <span class="inline-block bg-[#F4EFE6] text-[#78716C] text-[11px] font-bold uppercase tracking-widest px-3 py-1 rounded-full">
        Dompet Virtual
      </span>
      <h1 class="font-editorial text-2xl sm:text-3xl font-bold text-[#1C1917]">Dompet Saldo Halu</h1>
      <p class="text-[#57534E] text-sm max-w-md mx-auto">
        Silakan masuk terlebih dahulu untuk mengakses Saldo Halu, klaim harian, dan Top Up Halu instan.
      </p>
      <div class="pt-2">
        <NuxtLink to="/login" class="inline-block bg-[#1C1917] hover:bg-[#332E2A] text-white px-6 py-3 rounded-full font-medium text-sm transition-colors">
          Masuk ke Akun
        </NuxtLink>
      </div>
    </div>

    <template v-else>
      <!-- Header Dompet: Ringkasan Saldo & Kartu Kasta Sultan 3D -->
      <div class="bg-white border border-[#E5DDD0] rounded-3xl p-6 sm:p-9 shadow-sm">
        <div class="grid grid-cols-1 lg:grid-cols-12 gap-8 items-center">
          <!-- Kiri: Info Saldo & Klaim Harian -->
          <div class="lg:col-span-7 space-y-5">
            <div>
              <span class="inline-flex items-center gap-2 bg-[#F4EFE6] text-[#6B4423] text-[11px] font-bold uppercase tracking-widest px-3 py-1 rounded-full border border-[#E5DDD0]">
                <span class="w-1.5 h-1.5 rounded-full bg-[#6B4423]"></span>
                Dompet HaluPay Simulasi
              </span>
              <p class="font-editorial text-3xl sm:text-4xl md:text-5xl font-bold text-[#1C1917] mt-3 tracking-tight">
                {{ formatHalu(walletStore.balance) }}
              </p>
              <p class="text-xs text-[#57534E] mt-2.5">
                Mode Top Up: <span class="font-bold uppercase text-[#1C1917]">{{ walletStore.summary?.topup_mode ?? 'auto' }}</span> ·
                Limit Harian Terpakai: {{ formatHalu(walletStore.summary?.daily_topup_used) }} / {{ formatHalu(walletStore.summary?.daily_topup_limit) }}
              </p>
            </div>

            <!-- Progress Kenaikan Kasta -->
            <div class="bg-[#FAF8F5] border border-[#E5DDD0] rounded-2xl p-4 space-y-2">
              <div class="flex items-center justify-between text-xs">
                <span class="font-semibold text-[#1C1917]">
                  Kasta Saat Ini: <span class="text-[#6B4423]">{{ currentTier.name }}</span>
                </span>
                <span class="text-[11px] text-[#78716C] font-medium">
                  {{ currentTier.nextLabel }}
                </span>
              </div>
              <div class="w-full h-2 bg-[#EAE2D3] rounded-full overflow-hidden">
                <div
                  class="h-full bg-[#1C1917] rounded-full transition-all duration-700"
                  :style="{ width: `${currentTier.progress}%` }"
                ></div>
              </div>
            </div>

            <div class="flex flex-wrap gap-3 pt-1">
              <button
                @click="handleDailyClaim"
                :disabled="walletStore.summary?.daily_claimed_today || walletStore.loading"
                class="px-6 py-3 rounded-full font-medium text-sm transition-colors disabled:opacity-50"
                :class="
                  walletStore.summary?.daily_claimed_today
                    ? 'bg-[#EAE2D3] text-[#78716C]'
                    : 'bg-[#1C1917] text-white hover:bg-[#332E2A] shadow-xs'
                "
              >
                {{ walletStore.summary?.daily_claimed_today ? '✓ Sudah Klaim Hari Ini' : `Klaim Harian (+${formatHalu(walletStore.summary?.daily_claim_amount)})` }}
              </button>
            </div>
          </div>

          <!-- Kanan: Kartu Kasta Sultan Interaktif 3D Tilt -->
          <div class="lg:col-span-5 flex flex-col items-center">
            <div
              ref="cardRef"
              @mousemove="handleCardMove"
              @mouseleave="resetCardTilt"
              :style="cardTransformStyle"
              class="sultan-card w-full max-w-sm aspect-[1.586/1] rounded-3xl p-6 flex flex-col justify-between relative overflow-hidden select-none shadow-lg border transition-shadow duration-300"
              :class="currentTier.cardClass"
            >
              <!-- Kilau Cahaya Mengikuti Kursor -->
              <div
                class="pointer-events-none absolute inset-0 transition-opacity duration-300"
                :style="glareStyle"
              ></div>

              <!-- Dekorasi Lingkaran Latar -->
              <div class="pointer-events-none absolute -right-12 -top-12 w-40 h-40 rounded-full border border-white/10"></div>
              <div class="pointer-events-none absolute -right-6 -bottom-16 w-48 h-48 rounded-full border border-white/10"></div>

              <!-- Baris Atas Kartu -->
              <div class="relative z-10 flex items-center justify-between">
                <div class="font-editorial text-lg font-bold tracking-tight">
                  <span>halu</span><span class="italic font-normal opacity-75">pay</span>
                </div>
                <span
                  class="text-[10px] font-bold uppercase tracking-widest px-2.5 py-1 rounded-full"
                  :class="currentTier.badgeClass"
                >
                  {{ currentTier.badge }}
                </span>
              </div>

              <!-- Chip & Nomor Kartu Simulasi -->
              <div class="relative z-10 space-y-2.5 my-auto">
                <div class="flex items-center gap-3">
                  <div class="w-10 h-7 rounded-md bg-gradient-to-br from-[#E7D8C5] via-[#C69C6D] to-[#8C5A32] border border-white/25 opacity-90"></div>
                  <span class="text-xs tracking-[0.22em] font-mono opacity-80">
                    4829 •••• •••• 2026
                  </span>
                </div>
              </div>

              <!-- Baris Bawah Kartu -->
              <div class="relative z-10 flex items-end justify-between gap-3">
                <div class="min-w-0">
                  <span class="block text-[9px] uppercase tracking-widest opacity-65">Pemegang Kartu</span>
                  <p class="text-xs sm:text-sm font-bold tracking-wide uppercase truncate">
                    {{ authStore.user?.name || 'Member Halu' }}
                  </p>
                </div>
                <div class="text-right shrink-0">
                  <span class="block text-[9px] uppercase tracking-widest opacity-65">Kasta</span>
                  <p class="font-editorial italic text-xs sm:text-sm font-bold">
                    {{ currentTier.name }}
                  </p>
                </div>
              </div>
            </div>
            <p class="text-[11px] text-[#78716C] mt-2.5">
              Arahkan kursor ke kartu untuk melihat efek kilau kasta
            </p>
          </div>
        </div>
      </div>

      <p
        v-if="feedback"
        class="p-4 rounded-2xl text-sm font-medium"
        :class="
          isError
            ? 'bg-red-50 text-red-800 border border-red-200'
            : 'bg-white text-[#1C1917] border border-[#DCD3C2] shadow-sm'
        "
      >
        {{ feedback }}
      </p>

      <!-- Top Up & Redeem Voucher -->
      <div class="grid grid-cols-1 md:grid-cols-2 gap-6 sm:gap-7">
        <form @submit.prevent="handleTopup" class="bg-white border border-[#E5DDD0] rounded-3xl p-6 sm:p-8 space-y-5 shadow-sm">
          <div>
            <span class="inline-block bg-[#F4EFE6] text-[#78716C] text-[10px] font-bold uppercase tracking-widest px-2.5 py-0.5 rounded-full mb-2">
              Isi Saldo
            </span>
            <h2 class="font-editorial text-xl font-bold text-[#1C1917]">Top Up Halu Instan</h2>
          </div>

          <!-- Pilihan Nominal Cepat -->
          <div>
            <label class="block text-xs font-semibold text-[#57534E] mb-1.5">Pilih Cepat atau Ketik Nominal</label>
            <div class="grid grid-cols-4 gap-2 mb-2.5">
              <button
                v-for="preset in quickAmounts"
                :key="preset.value"
                type="button"
                @click="topupAmount = preset.value"
                class="py-1.5 px-2 rounded-full text-xs font-semibold border transition-colors"
                :class="
                  topupAmount === preset.value
                    ? 'bg-[#1C1917] text-white border-[#1C1917]'
                    : 'bg-[#FAF8F5] text-[#44403C] border-[#DCD3C2] hover:border-[#1C1917]'
                "
              >
                {{ preset.label }}
              </button>
            </div>
            <input
              v-model.number="topupAmount"
              type="number"
              min="10000"
              step="10000"
              class="w-full px-4 py-2.5 border border-[#DCD3C2] rounded-full text-sm bg-[#FAF8F5] text-[#1C1917] outline-none focus:border-[#1C1917] transition-colors"
            />
          </div>

          <div>
            <label class="block text-xs font-semibold text-[#57534E] mb-1.5">Kanal Pembayaran Parodi</label>
            <select
              v-model="topupChannel"
              class="w-full px-4 py-2.5 border border-[#DCD3C2] rounded-full text-sm bg-[#FAF8F5] text-[#1C1917] outline-none focus:border-[#1C1917] transition-colors"
            >
              <option value="VA Bank Halu Nusantara">VA Bank Halu Nusantara</option>
              <option value="QRIS Imajinasi Nasional">QRIS Imajinasi Nasional</option>
              <option value="Transfer Mimpi Indah">Transfer Mimpi Indah</option>
            </select>
          </div>
          <button
            type="submit"
            :disabled="walletStore.loading"
            class="w-full bg-[#1C1917] hover:bg-[#332E2A] text-white py-3 rounded-full font-medium text-sm transition-colors shadow-sm disabled:opacity-50"
          >
            Ajukan Top Up Halu
          </button>
        </form>

        <form @submit.prevent="handleRedeem" class="bg-white border border-[#E5DDD0] rounded-3xl p-6 sm:p-8 space-y-5 shadow-sm flex flex-col justify-between">
          <div class="space-y-4">
            <div>
              <span class="inline-block bg-[#F4EFE6] text-[#78716C] text-[10px] font-bold uppercase tracking-widest px-2.5 py-0.5 rounded-full mb-2">
                Kode Hadiah
              </span>
              <h2 class="font-editorial text-xl font-bold text-[#1C1917]">Redeem Kode Voucher Saldo</h2>
              <p class="text-xs text-[#57534E] mt-1.5">
                Coba kode demo:
                <button
                  type="button"
                  @click="voucherCode = 'HALUGAJIAN'"
                  class="bg-[#F4EFE6] hover:bg-[#EAE2D3] text-[#6B4423] border border-[#E5DDD0] px-2.5 py-0.5 rounded-full font-bold transition-colors"
                  title="Klik untuk memakai kode"
                >
                  HALUGAJIAN
                </button>
              </p>
            </div>
            <div>
              <label class="block text-xs font-semibold text-[#57534E] mb-1.5">Kode Voucher</label>
              <input
                v-model="voucherCode"
                type="text"
                placeholder="Masukkan kode voucher..."
                class="w-full px-4 py-2.5 border border-[#DCD3C2] rounded-full text-sm bg-[#FAF8F5] text-[#1C1917] uppercase outline-none focus:border-[#1C1917] transition-colors"
              />
            </div>
          </div>
          <button
            type="submit"
            :disabled="walletStore.loading"
            class="w-full bg-[#6B4423] hover:bg-[#54351B] text-white py-3 rounded-full font-medium text-sm transition-colors shadow-sm disabled:opacity-50"
          >
            Tukar Voucher
          </button>
        </form>
      </div>

      <!-- Riwayat Permintaan Top Up -->
      <div class="bg-white border border-[#E5DDD0] rounded-3xl p-6 sm:p-8 space-y-4 shadow-sm">
        <h2 class="font-editorial text-xl font-bold text-[#1C1917]">Riwayat Permintaan Top Up Halu</h2>
        <div class="overflow-x-auto">
          <table class="min-w-[600px] w-full text-sm text-left">
            <thead class="text-[11px] uppercase tracking-wider text-[#78716C] border-b border-[#E5DDD0]">
              <tr>
                <th class="py-3 pr-4">Waktu (WIB)</th>
                <th class="py-3 pr-4">Kode Bayar</th>
                <th class="py-3 pr-4">Kanal</th>
                <th class="py-3 pr-4 text-right">Nominal</th>
                <th class="py-3 pr-4 text-center">Mode</th>
                <th class="py-3 text-center">Status</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-[#F4EFE6]">
              <tr v-for="tp in walletStore.topups" :key="tp.id">
                <td class="py-3 pr-4 text-[#57534E] whitespace-nowrap">{{ formatDateWIB(tp.created_at) }}</td>
                <td class="py-3 pr-4">
                  <code class="text-xs bg-[#F4EFE6] text-[#1C1917] px-2.5 py-0.5 rounded-full">{{ tp.halu_payment_code }}</code>
                </td>
                <td class="py-3 pr-4 text-[#44403C]">{{ tp.channel_label }}</td>
                <td class="py-3 pr-4 text-right font-bold text-[#1C1917]">{{ formatHalu(tp.amount) }}</td>
                <td class="py-3 pr-4 text-center text-xs uppercase text-[#78716C]">{{ tp.mode }}</td>
                <td class="py-3 text-center">
                  <span
                    class="text-[11px] px-3 py-0.5 rounded-full font-semibold"
                    :class="
                      tp.status === 'approved'
                        ? 'bg-[#F4EFE6] text-[#1C1917] border border-[#DCD3C2]'
                        : tp.status === 'pending'
                        ? 'bg-amber-50 text-amber-800 border border-amber-200'
                        : 'bg-red-50 text-red-800 border border-red-200'
                    "
                  >{{ tp.status }}</span>
                </td>
              </tr>
              <tr v-if="!walletStore.topups.length">
                <td colspan="6" class="py-8 text-center text-[#78716C] text-sm">Belum ada riwayat permintaan top up.</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- Riwayat Mutasi Ledger -->
      <div class="bg-white border border-[#E5DDD0] rounded-3xl p-6 sm:p-8 space-y-4 shadow-sm">
        <h2 class="font-editorial text-xl font-bold text-[#1C1917]">Riwayat Mutasi Ledger Saldo Halu</h2>
        <div class="overflow-x-auto">
          <table class="min-w-[600px] w-full text-sm text-left">
            <thead class="text-[11px] uppercase tracking-wider text-[#78716C] border-b border-[#E5DDD0]">
              <tr>
                <th class="py-3 pr-4">Waktu (WIB)</th>
                <th class="py-3 pr-4">Tipe</th>
                <th class="py-3 pr-4">Catatan</th>
                <th class="py-3 pr-4 text-right">Nominal</th>
                <th class="py-3 text-right">Saldo Akhir</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-[#F4EFE6]">
              <tr v-for="tx in walletStore.transactions" :key="tx.id">
                <td class="py-3 pr-4 text-[#57534E] whitespace-nowrap">{{ formatDateWIB(tx.created_at) }}</td>
                <td class="py-3 pr-4 font-semibold text-[#1C1917]">{{ tx.type }}</td>
                <td class="py-3 pr-4 text-[#57534E]">{{ tx.note || '-' }}</td>
                <td
                  class="py-3 pr-4 text-right font-bold"
                  :class="tx.direction === 'credit' ? 'text-emerald-700' : 'text-red-700'"
                >
                  {{ tx.direction === 'credit' ? '+' : '-' }}{{ formatHalu(tx.amount) }}
                </td>
                <td class="py-3 text-right font-semibold text-[#1C1917]">{{ formatHalu(tx.balance_after) }}</td>
              </tr>
              <tr v-if="!walletStore.transactions.length">
                <td colspan="5" class="py-8 text-center text-[#78716C] text-sm">Belum ada mutasi saldo.</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import type { ApiEnvelope } from '~/types/api'

const authStore = useAuthStore()
const walletStore = useWalletStore()
const { formatHalu, formatDateWIB } = useFormat()

const topupAmount = ref(500000)
const topupChannel = ref('VA Bank Halu Nusantara')
const voucherCode = ref('')
const feedback = ref('')
const isError = ref(false)

const quickAmounts = [
  { label: '+100 rb', value: 100000 },
  { label: '+500 rb', value: 500000 },
  { label: '+1 jt', value: 1000000 },
  { label: '+10 jt', value: 10000000 },
]

// Logika Kasta Sultan otomatis berdasarkan Saldo Halu
const numericBalance = computed(() => Number(walletStore.balance || 0))

const currentTier = computed(() => {
  const bal = numericBalance.value
  if (bal >= 50_000_000) {
    return {
      name: 'Sultan Black Priority',
      badge: 'TIER IV · MAX',
      nextLabel: 'Kasta tertinggi tercapai',
      progress: 100,
      cardClass: 'bg-gradient-to-br from-[#1C1917] via-[#141210] to-[#2B2118] text-[#F4EFE6] border-[#6B4423]',
      badgeClass: 'bg-[#6B4423] text-white',
    }
  }
  if (bal >= 10_000_000) {
    const pct = Math.min(Math.round(((bal - 10_000_000) / 40_000_000) * 100), 99)
    return {
      name: 'Direktur Imajinasi',
      badge: 'TIER III',
      nextLabel: 'Menuju Sultan Black (50 Jt)',
      progress: Math.max(pct, 15),
      cardClass: 'bg-gradient-to-br from-[#3B2A1E] via-[#54351B] to-[#292524] text-[#FAF8F5] border-[#8C5A32]',
      badgeClass: 'bg-white/15 text-[#F4EFE6]',
    }
  }
  if (bal >= 1_000_000) {
    const pct = Math.min(Math.round(((bal - 1_000_000) / 9_000_000) * 100), 99)
    return {
      name: 'Juragan Kardus',
      badge: 'TIER II',
      nextLabel: 'Menuju Direktur (10 Jt)',
      progress: Math.max(pct, 15),
      cardClass: 'bg-gradient-to-br from-[#EAE2D3] via-[#DFD3BE] to-[#CFC0A6] text-[#1C1917] border-[#B8A689]',
      badgeClass: 'bg-[#1C1917] text-[#F4EFE6]',
    }
  }
  const pct = Math.min(Math.round((bal / 1_000_000) * 100), 99)
  return {
    name: 'Perintis Tanggal Tua',
    badge: 'TIER I',
    nextLabel: 'Menuju Juragan Kardus (1 Jt)',
    progress: Math.max(pct, 8),
    cardClass: 'bg-gradient-to-br from-[#FAF8F5] via-[#F4EFE6] to-[#EAE2D3] text-[#1C1917] border-[#DCD3C2]',
    badgeClass: 'bg-[#1C1917]/10 text-[#1C1917]',
  }
})

// Efek 3D Tilt & Kilau Kursor pada Kartu Sultan
const cardRef = ref<HTMLElement | null>(null)
const tilt = reactive({ rx: 0, ry: 0, gx: 50, gy: 50, active: false })

function handleCardMove(e: MouseEvent) {
  if (!cardRef.value) return
  const rect = cardRef.value.getBoundingClientRect()
  const x = e.clientX - rect.left
  const y = e.clientY - rect.top
  const px = x / rect.width
  const py = y / rect.height

  tilt.ry = (px - 0.5) * 16
  tilt.rx = (0.5 - py) * 16
  tilt.gx = Math.round(px * 100)
  tilt.gy = Math.round(py * 100)
  tilt.active = true
}

function resetCardTilt() {
  tilt.rx = 0
  tilt.ry = 0
  tilt.active = false
}

const cardTransformStyle = computed(() => ({
  transform: `perspective(900px) rotateX(${tilt.rx.toFixed(2)}deg) rotateY(${tilt.ry.toFixed(2)}deg)`,
  transition: tilt.active ? 'transform 80ms ease-out' : 'transform 450ms ease-out',
}))

const glareStyle = computed(() => ({
  opacity: tilt.active ? 1 : 0,
  background: `radial-gradient(circle at ${tilt.gx}% ${tilt.gy}%, rgba(255, 248, 235, 0.24), transparent 60%)`,
}))

onMounted(async () => {
  if (authStore.isAuthenticated) {
    await Promise.all([
      walletStore.fetchSummary(),
      walletStore.fetchTransactions(),
      walletStore.fetchTopups(),
    ])
  }
})

function setFeedback(msg: string, err = false) {
  feedback.value = msg
  isError.value = err
}

async function handleDailyClaim() {
  try {
    await walletStore.claimDaily()
    setFeedback('Klaim harian Saldo Halu berhasil!')
  } catch (e: unknown) {
    const apiErr = e as ApiEnvelope<null>
    setFeedback(apiErr.error?.message || 'Gagal klaim harian.', true)
  }
}

async function handleTopup() {
  try {
    const res = await walletStore.createTopup(topupAmount.value, topupChannel.value)
    setFeedback(`Top Up berhasil (${res.status}) dengan kode bayar ${res.halu_payment_code}.`)
  } catch (e: unknown) {
    const apiErr = e as ApiEnvelope<null>
    setFeedback(apiErr.error?.message || 'Gagal mengajukan Top Up Halu.', true)
  }
}

async function handleRedeem() {
  try {
    await walletStore.redeemVoucher(voucherCode.value)
    voucherCode.value = ''
    setFeedback('Voucher Saldo Halu berhasil ditukarkan!')
  } catch (e: unknown) {
    const apiErr = e as ApiEnvelope<null>
    setFeedback(apiErr.error?.message || 'Gagal menukarkan voucher.', true)
  }
}
</script>

<style scoped>
.sultan-card {
  will-change: transform;
}
</style>