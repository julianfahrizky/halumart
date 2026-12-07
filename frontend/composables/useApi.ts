import type { ApiEnvelope } from '~/types/api'

export function useApi() {
  const config = useRuntimeConfig()
  const authStore = useAuthStore()

  const baseURL = import.meta.server ? config.internalApiBase : config.public.apiBase

  async function request<T>(
    path: string,
    options: {
      method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'
      body?: Record<string, unknown>
      query?: Record<string, string | number | boolean | undefined>
      headers?: Record<string, string>
      retryOn401?: boolean
    } = {}
  ): Promise<ApiEnvelope<T>> {
    const headers: Record<string, string> = {
      ...(options.headers || {}),
    }

    if (authStore.accessToken) {
      headers.Authorization = `Bearer ${authStore.accessToken}`
    }

    try {
      return await $fetch<ApiEnvelope<T>>(`${baseURL}${path}`, {
        method: options.method || 'GET',
        body: options.body,
        query: options.query,
        headers,
        credentials: 'include',
      })
    } catch (err: unknown) {
      const fetchErr = err as { statusCode?: number; data?: ApiEnvelope<T> }
      if (fetchErr.statusCode === 401 && options.retryOn401 !== false && !import.meta.server && path !== '/auth/refresh') {
        const refreshed = await authStore.refreshSession()
        if (refreshed) {
          return request<T>(path, { ...options, retryOn401: false })
        }
      }
      if (fetchErr.data) {
        throw fetchErr.data
      }
      throw {
        success: false,
        data: null,
        meta: null,
        error: {
          code: 'NETWORK_ERROR',
          message: 'Gagal terhubung ke server HaluMart.',
        },
      } satisfies ApiEnvelope<null>
    }
  }

  return { request }
}

