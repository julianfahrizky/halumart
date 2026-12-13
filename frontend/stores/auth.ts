import { defineStore } from 'pinia'
import type { User, Wallet } from '~/types/api'

interface AuthResponseData {
  user: User
  wallet?: Wallet
  access_token: string
}

export const useAuthStore = defineStore('auth', () => {
  const tokenCookie = useCookie<string | null>('halumart_access_token', {
    sameSite: 'lax',
    path: '/',
    maxAge: 60 * 60 * 24 * 7,
    default: () => null,
  })
  const userCookie = useCookie<User | null>('halumart_user', {
    sameSite: 'lax',
    path: '/',
    maxAge: 60 * 60 * 24 * 7,
    default: () => null,
  })

  const user = ref<User | null>(userCookie.value ?? null)
  const accessToken = ref<string | null>(tokenCookie.value ?? null)
  const initialized = ref(false)

  const isAuthenticated = computed(() => Boolean(user.value && accessToken.value))
  const isAdmin = computed(() => user.value?.role === 'super_admin')

  function setSession(nextUser: User | null, nextToken: string | null) {
    user.value = nextUser
    accessToken.value = nextToken
    userCookie.value = nextUser
    tokenCookie.value = nextToken
  }

  async function login(email: string, password: string) {
    const { request } = useApi()
    const res = await request<AuthResponseData>('/auth/login', {
      method: 'POST',
      body: { email, password },
      retryOn401: false,
    })
    setSession(res.data.user, res.data.access_token)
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
    setSession(res.data.user, res.data.access_token)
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
      setSession(res.data.user, res.data.access_token)
      initialized.value = true
      return true
    } catch {
      setSession(null, null)
      initialized.value = true
      return false
    }
  }

  async function logout() {
    try {
      const { request } = useApi()
      await request('/auth/logout', { method: 'POST', retryOn401: false })
    } finally {
      setSession(null, null)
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
