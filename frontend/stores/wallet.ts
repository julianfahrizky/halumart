import { defineStore } from 'pinia'
import type { TopupRequest, WalletSummary, WalletTransaction } from '~/types/api'

export const useWalletStore = defineStore('wallet', () => {
  const summary = ref<WalletSummary | null>(null)
  const transactions = ref<WalletTransaction[]>([])
  const topups = ref<TopupRequest[]>([])
  const loading = ref(false)

  const balance = computed(() => summary.value?.wallet.balance ?? 0)

  async function fetchSummary() {
    const { request } = useApi()
    const res = await request<WalletSummary>('/wallet/')
    summary.value = res.data
    return res.data
  }

  async function fetchTransactions(page = 1, type = '') {
    const { request } = useApi()
    const res = await request<WalletTransaction[]>('/wallet/transactions', {
      query: { page, per_page: 20, ...(type ? { type } : {}) },
    })
    transactions.value = res.data
    return res
  }

  async function fetchTopups(page = 1) {
    const { request } = useApi()
    const res = await request<TopupRequest[]>('/wallet/topups', {
      query: { page, per_page: 10 },
    })
    topups.value = res.data
    return res
  }

  async function claimDaily() {
    loading.value = true
    try {
      const { request } = useApi()
      const res = await request<{ transaction: WalletTransaction; balance: number }>('/wallet/daily-claim', {
        method: 'POST',
      })
      await Promise.all([fetchSummary(), fetchTransactions()])
      return res.data
    } finally {
      loading.value = false
    }
  }

  async function createTopup(amount: number, channelLabel: string) {
    loading.value = true
    try {
      const { request } = useApi()
      const idempotencyKey = crypto.randomUUID()
      const res = await request<TopupRequest>('/wallet/topups', {
        method: 'POST',
        body: { amount, channel_label: channelLabel },
        headers: { 'Idempotency-Key': idempotencyKey },
      })
      await Promise.all([fetchSummary(), fetchTransactions(), fetchTopups()])
      return res.data
    } finally {
      loading.value = false
    }
  }

  async function redeemVoucher(code: string) {
    loading.value = true
    try {
      const { request } = useApi()
      const res = await request<{ transaction: WalletTransaction; balance: number }>('/wallet/vouchers/redeem', {
        method: 'POST',
        body: { code },
      })
      await Promise.all([fetchSummary(), fetchTransactions()])
      return res.data
    } finally {
      loading.value = false
    }
  }

  return {
    summary,
    transactions,
    topups,
    loading,
    balance,
    fetchSummary,
    fetchTransactions,
    fetchTopups,
    claimDaily,
    createTopup,
    redeemVoucher,
  }
})

