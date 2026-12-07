import { defineStore } from 'pinia'
import type { User, Wallet } from '~/types/api'

interface AuthResponseData {
  user: User
  wallet?: Wallet
  access_token: string
}

export const useAuthStore = defineStore('auth', () => {
  const user = ref<User | null>(null)
  const accessToken = ref<string | null>(null)
  const initialized = ref(false)

  const isAuthenticated = computed(() => Boolean(user.value && accessToken.value))
  const isAdmin = computed(() => user.value?.role === 'super_admin')

  async function login(email: string, password: string) {
    const { request } = useApi()
    const res = await request<AuthResponseData>('/auth/login', {
      method: 'POST',
      body: { email, password },
      retryOn401: false,
    })
    user.value = res.data.user
    accessToken.value = res.data.access_token
    initialized.value = true
    return res.data
  }

  async function register(name: string, email: string, password: string) {
    const { request } = useApi()
    const res = await request<AuthResponseData>('/auth/register', {
      method: 'POST',
      body: { name, email, password },
      retryOn401: false,
    })
    user.value = res.data.user
    accessToken.value = res.data.access_token
    initialized.value = true
    return res.data
  }

  async function refreshSession(): Promise<boolean> {
    try {
      const { request } = useApi()
      const res = await request<AuthResponseData>('/auth/refresh', {
        method: 'POST',
        retryOn401: false,
      })
      user.value = res.data.user
      accessToken.value = res.data.access_token
      initialized.value = true
      return true
    } catch {
      user.value = null
      accessToken.value = null
      initialized.value = true
      return false
    }
  }

  async function logout() {
    try {
      const { request } = useApi()
      await request('/auth/logout', { method: 'POST', retryOn401: false })
    } finally {
      user.value = null
      accessToken.value = null
    }
  }

  return {
    user,
    accessToken,
    initialized,
    isAuthenticated,
    isAdmin,
    login,
    register,
    refreshSession,
    logout,
  }
})

