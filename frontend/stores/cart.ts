import { defineStore } from 'pinia'
import type { CartResponse } from '~/types/api'

export const useCartStore = defineStore('cart', () => {
  const cart = ref<CartResponse | null>(null)
  const loading = ref(false)

  const totalItems = computed(() => cart.value?.total_items ?? 0)
  const selectedSubtotal = computed(() => cart.value?.selected_subtotal ?? 0)

  async function fetchCart() {
    const { request } = useApi()
    const res = await request<CartResponse>('/cart/')
    cart.value = res.data
    return res.data
  }

  async function addItem(variantId: string, qty: number) {
    loading.value = true
    try {
      const { request } = useApi()
      const res = await request<CartResponse>('/cart/items', {
        method: 'POST',
        body: { variant_id: variantId, qty },
      })
      cart.value = res.data
      return res.data
    } finally {
      loading.value = false
    }
  }

  async function updateItem(itemId: string, payload: { qty?: number; selected?: boolean }) {
    loading.value = true
    try {
      const { request } = useApi()
      const res = await request<CartResponse>(`/cart/items/${itemId}`, {
        method: 'PUT',
        body: payload,
      })
      cart.value = res.data
      return res.data
    } finally {
      loading.value = false
    }
  }

  async function removeItem(itemId: string) {
    loading.value = true
    try {
      const { request } = useApi()
      const res = await request<CartResponse>(`/cart/items/${itemId}`, {
        method: 'DELETE',
      })
      cart.value = res.data
      return res.data
    } finally {
      loading.value = false
    }
  }

  function reset() {
    cart.value = null
  }

  return {
    cart,
    loading,
    totalItems,
    selectedSubtotal,
    fetchCart,
    addItem,
    updateItem,
    removeItem,
    reset,
  }
})
