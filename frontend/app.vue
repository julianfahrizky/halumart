<template>
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
</template>

<script setup lang="ts">
const authStore = useAuthStore()
const walletStore = useWalletStore()
const cartStore = useCartStore()

onMounted(async () => {
  if (!authStore.initialized) {
    const ok = await authStore.refreshSession()
    if (ok) {
      await Promise.all([
        walletStore.fetchSummary().catch(() => {}),
        cartStore.fetchCart().catch(() => {}),
      ])
    }
  }
})
</script>
