<template>
  <div class="max-w-md mx-auto px-4 py-14 sm:py-16">
    <div class="bg-white border border-[#E5DDD0] rounded-3xl p-7 sm:p-9 space-y-6 shadow-sm">
      <div>
        <span class="inline-block bg-[#F4EFE6] text-[#78716C] text-[10px] font-bold uppercase tracking-widest px-3 py-1 rounded-full mb-2.5">
          Akun Baru
        </span>
        <h1 class="font-editorial text-2xl sm:text-3xl font-bold text-[#1C1917]">Daftar Akun HaluMart</h1>
        <p class="text-sm text-[#57534E] mt-1.5">
          Langsung dapatkan bonus modal awal Saldo Halu untuk simulasi belanja grosir!
        </p>
      </div>

      <p v-if="errorMsg" class="p-3.5 rounded-2xl bg-red-50 border border-red-200 text-red-800 text-xs font-medium">
        {{ errorMsg }}
      </p>

      <form @submit.prevent="submit" class="space-y-4">
        <div>
          <label class="block text-xs font-semibold text-[#57534E] mb-1.5">Nama Tampilan</label>
          <input
            v-model="name"
            type="text"
            required
            minlength="2"
            placeholder="Juragan Halu"
            class="w-full px-4 py-2.5 border border-[#DCD3C2] rounded-full text-sm bg-[#FAF8F5] text-[#1C1917] placeholder-[#A8A29E] outline-none focus:border-[#1C1917] transition-colors"
          />
        </div>
        <div>
          <label class="block text-xs font-semibold text-[#57534E] mb-1.5">Email</label>
          <input
            v-model="email"
            type="email"
            required
            placeholder="nama@contoh.com"
            class="w-full px-4 py-2.5 border border-[#DCD3C2] rounded-full text-sm bg-[#FAF8F5] text-[#1C1917] placeholder-[#A8A29E] outline-none focus:border-[#1C1917] transition-colors"
          />
        </div>
        <div>
          <label class="block text-xs font-semibold text-[#57534E] mb-1.5">Kata Sandi (min. 8 karakter)</label>
          <input
            v-model="password"
            type="password"
            required
            minlength="8"
            placeholder="••••••••"
            class="w-full px-4 py-2.5 border border-[#DCD3C2] rounded-full text-sm bg-[#FAF8F5] text-[#1C1917] placeholder-[#A8A29E] outline-none focus:border-[#1C1917] transition-colors"
          />
        </div>
        <div class="pt-1">
          <button
            type="submit"
            :disabled="submitting"
            class="w-full bg-[#1C1917] hover:bg-[#332E2A] text-white py-3 rounded-full font-medium text-sm transition-colors shadow-sm disabled:opacity-50"
          >
            {{ submitting ? 'Mendaftarkan...' : 'Daftar & Klaim Bonus' }}
          </button>
        </div>
      </form>

      <p class="text-xs text-center text-[#57534E] pt-2 border-t border-[#F4EFE6]">
        Sudah punya akun?
        <NuxtLink to="/login" class="text-[#6B4423] font-semibold hover:text-[#1C1917] underline underline-offset-4 ml-1">
          Masuk
        </NuxtLink>
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { ApiEnvelope } from '~/types/api'

const router = useRouter()
const authStore = useAuthStore()
const walletStore = useWalletStore()
const cartStore = useCartStore()

const name = ref('')
const email = ref('')
const password = ref('')
const errorMsg = ref('')
const submitting = ref(false)

async function submit() {
  errorMsg.value = ''
  submitting.value = true
  try {
    await authStore.register(name.value, email.value, password.value)
    await Promise.all([
      walletStore.fetchSummary().catch(() => {}),
      cartStore.fetchCart().catch(() => {}),
    ])
    router.push('/wallet')
  } catch (e: unknown) {
    const apiErr = e as ApiEnvelope<null>
    errorMsg.value = apiErr.error?.message || 'Gagal mendaftar.'
  } finally {
    submitting.value = false
  }
}
</script>