<script setup lang="ts">
import type { NuxtError } from '#app'

const props = defineProps<{
  error: NuxtError
}>()

const statusCode = computed(() => props.error?.statusCode || 404)

const headingText = computed(() => {
  if (statusCode.value === 403) return 'Akses Ditolak'
  if (statusCode.value === 404) return 'Halaman Tidak Ditemukan'
  return 'Terjadi Kesalahan'
})

const descriptionText = computed(() => {
  if (props.error?.statusMessage) return props.error.statusMessage
  if (statusCode.value === 403) {
    return 'Akses Ditolak: Anda tidak memiliki izin untuk mengakses halaman ini.'
  }
  if (statusCode.value === 404) {
    return 'Halaman yang Anda cari tidak tersedia atau telah dipindahkan.'
  }
  return 'Mohon maaf, terjadi kendala saat memuat halaman.'
})

const handleBack = () => clearError({ redirect: '/' })
</script>

<template>
  <div class="min-h-screen w-full bg-[#F4EFE6] text-[#1C1917] flex items-center justify-center px-4 py-12">
    <div class="w-full max-w-md bg-[#FFFDF9] border border-[#E5DDD0] rounded-3xl p-8 sm:p-10 text-center shadow-sm space-y-5">
      <div class="flex justify-center">
        <img
          src="/logo-mark.png"
          alt="HaluMart"
          class="w-12 h-12 object-contain mix-blend-multiply"
        />
      </div>

      <div class="space-y-2">
        <p class="text-xs font-bold uppercase tracking-[0.2em] text-[#6B4423]">
          Error {{ statusCode }}
        </p>
        <h1 class="font-editorial text-5xl sm:text-6xl font-bold text-[#1C1917] leading-none">
          {{ statusCode }}
        </h1>
        <p class="font-editorial text-xl font-bold text-[#1C1917] pt-1">
          {{ headingText }}
        </p>
        <p class="text-sm text-[#57534E] leading-relaxed">
          {{ descriptionText }}
        </p>
      </div>

      <div class="pt-2 flex justify-center">
        <button
          type="button"
          @click="handleBack"
          class="inline-flex items-center justify-center gap-2 px-6 py-3 rounded-full bg-[#1C1917] hover:bg-[#332E2A] text-[#FAF8F5] text-sm font-medium leading-none transition-colors shadow-xs"
        >
          <span>← Kembali ke Beranda</span>
        </button>
      </div>
    </div>
  </div>
</template>
