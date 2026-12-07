<script setup lang="ts">
import type { NuxtError } from '#app'

defineProps<{
  error: NuxtError
}>()

const handleBack = () => clearError({ redirect: '/' })
</script>

<template>
  <div
    style="min-height: 100vh; width: 100%; display: flex; flex-direction: column; align-items: center; justify-content: center; background-color: #f8fafc; padding: 16px; box-sizing: border-box; text-align: center; font-family: system-ui, -apple-system, sans-serif;"
  >
    <h1 style="font-size: 80px; font-weight: 800; line-height: 1; color: #0f172a; margin: 0;">
      {{ error?.statusCode || 403 }}
    </h1>
    <p style="margin: 16px 0 0 0; font-size: 20px; font-weight: 600; color: #334155;">
      {{ error?.statusMessage || 'Akses Ditolak' }}
    </p>
    <button
      type="button"
      style="margin-top: 32px; height: auto; width: auto; display: inline-block; padding: 12px 24px; border: none; border-radius: 8px; background-color: #0f172a; color: #ffffff; font-size: 14px; font-weight: 500; cursor: pointer;"
      @click="handleBack"
    >
      Kembali ke Beranda
    </button>
  </div>
</template>