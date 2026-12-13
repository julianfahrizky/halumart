import type { User } from '~/types/api'

export default defineNuxtRouteMiddleware(async (to) => {
  const protectedPaths = ['/admin', '/products/admin']
  const isProtected = protectedPaths.some((path) => to.path.startsWith(path))

  if (!isProtected) return

  const authStore = useAuthStore()
  const userCookie = useCookie<User | null>('halumart_user')
  const tokenCookie = useCookie<string | null>('halumart_access_token')

  // Sinkronkan state dari cookie (berjalan baik di SSR maupun Client saat F5)
  if (!authStore.user && userCookie.value) {
    authStore.user = userCookie.value
  }
  if (!authStore.accessToken && tokenCookie.value) {
    authStore.accessToken = tokenCookie.value
  }

  // Fallback di client jika cookie user belum ada namun refresh token HttpOnly masih aktif
  if (!authStore.user && !authStore.initialized && import.meta.client) {
    await authStore.refreshSession()
  }

  const role = authStore.user?.role
  if (role !== 'super_admin') {
    throw createError({
      statusCode: 403,
      statusMessage: 'Akses Ditolak: Anda tidak memiliki izin untuk mengakses halaman ini.',
      fatal: true,
    })
  }
})
