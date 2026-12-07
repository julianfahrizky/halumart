export default defineNuxtRouteMiddleware((to) => {
    const protectedPaths = ['/admin', '/seller', '/products/admin']
    const isProtected = protectedPaths.some((path) => to.path.startsWith(path))

    if (isProtected && import.meta.client) {
        const authStore = useAuthStore() as any
        const role = authStore?.user?.role

        if (role !== 'admin' && role !== 'super_admin') {
            throw createError({
                statusCode: 403,
                statusMessage: 'Forbidden:LU NGAPAIN WIBU.',
                fatal: true,
            })
        }
    }
})