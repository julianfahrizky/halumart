<template>
  <div class="min-h-screen flex bg-slate-100 text-slate-900">
    <aside class="w-64 bg-slate-900 text-slate-200 flex flex-col p-4 shrink-0">
      <NuxtLink to="/" class="flex items-center gap-2.5 text-lg font-extrabold text-white mb-6">
        <img
          src="/logo-mark.png"
          alt="Logo HaluMart"
          class="w-9 h-9 rounded-lg object-contain bg-[#FAF5ED] p-0.5 shrink-0"
        />
        <span>HaluMart <span class="text-orange-500">Admin</span></span>
      </NuxtLink>
      <nav class="space-y-1 text-sm flex-1">
        <NuxtLink to="/admin" class="block px-3 py-2 rounded-lg hover:bg-slate-800">Dashboard</NuxtLink>
        <NuxtLink to="/products" class="block px-3 py-2 rounded-lg hover:bg-slate-800">Lihat Katalog Publik</NuxtLink>
        <NuxtLink to="/wallet" class="block px-3 py-2 rounded-lg hover:bg-slate-800">Dompet Halu Saya</NuxtLink>
      </nav>
      <div class="text-xs text-slate-400 pt-4 border-t border-slate-800">
        Panel Admin Simulasi v1.1
      </div>
    </aside>
    <main class="flex-1 p-6">
      <slot />
    </main>
  </div>
</template>

