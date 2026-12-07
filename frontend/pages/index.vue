<template>
  <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8 sm:py-12 space-y-14">
    <!-- Hero Section 2-Kolom + Floating Product Spotlight -->
    <section class="rounded-3xl bg-white border border-[#E5DDD0] p-7 sm:p-11 md:p-14 shadow-sm relative overflow-hidden">
      <!-- Dekorasi Latar Halus -->
      <div class="pointer-events-none absolute -right-24 -top-24 w-80 h-80 rounded-full bg-[#F4EFE6]/80 blur-2xl"></div>
      <div class="pointer-events-none absolute right-1/3 -bottom-24 w-64 h-64 rounded-full bg-[#EAE2D3]/50 blur-2xl"></div>

      <div class="grid grid-cols-1 lg:grid-cols-12 gap-8 lg:gap-10 items-center relative z-10">
        <!-- Kolom Kiri: Copywriting Editorial -->
        <div class="lg:col-span-7 space-y-5">
          <span class="inline-flex items-center gap-2 bg-[#F4EFE6] text-[#6B4423] text-[11px] font-bold uppercase tracking-widest px-3.5 py-1.5 rounded-full border border-[#E5DDD0]">
            <span class="w-1.5 h-1.5 rounded-full bg-[#6B4423] animate-ping"></span>
            Marketplace Grosir B2B Imajinasi
          </span>

          <h1 class="font-editorial text-3xl sm:text-4xl md:text-5xl font-bold text-[#1C1917] leading-[1.15]">
            Belanja Grosir Imajinasi Tanpa Takut Tanggal Tua
          </h1>

          <p class="text-[#57534E] text-base sm:text-lg leading-relaxed max-w-xl">
            Daftar dan langsung dapatkan modal awal Saldo Halu. Borong produk absurd harga bertingkat dan lacak pengiriman roket kardus secara langsung.
          </p>

          <div class="flex flex-wrap items-center gap-3.5 pt-2">
            <NuxtLink
              to="/products"
              class="bg-[#1C1917] hover:bg-[#332E2A] text-white font-medium text-sm px-6 py-3 rounded-full transition-all duration-200 hover:-translate-y-0.5 shadow-sm"
            >
              Jelajahi Katalog
            </NuxtLink>
            <NuxtLink
              to="/wallet"
              class="bg-[#F4EFE6] hover:bg-[#EAE2D3] text-[#1C1917] border border-[#DCD3C2] font-medium text-sm px-6 py-3 rounded-full transition-all duration-200 hover:-translate-y-0.5"
            >
              Dompet &amp; Top Up Halu
            </NuxtLink>
          </div>

          <!-- Highlight Keunggulan Singkat -->
          <div class="grid grid-cols-3 gap-3 pt-4 border-t border-[#F4EFE6] max-w-lg">
            <div>
              <p class="font-editorial font-bold text-lg sm:text-xl text-[#1C1917]">Tier Grosir</p>
              <p class="text-[11px] text-[#78716C]">Makin banyak makin murah</p>
            </div>
            <div>
              <p class="font-editorial font-bold text-lg sm:text-xl text-[#1C1917]">Saldo Instan</p>
              <p class="text-[11px] text-[#78716C]">Klaim harian Rp Halu</p>
            </div>
            <div>
              <p class="font-editorial font-bold text-lg sm:text-xl text-[#1C1917]">Roket Kardus</p>
              <p class="text-[11px] text-[#78716C]">Lacak resi real-time</p>
            </div>
          </div>
        </div>

        <!-- Kolom Kanan: Floating Product Spotlight Card -->
        <div
          class="lg:col-span-5"
          @mouseenter="spotlightPaused = true"
          @mouseleave="spotlightPaused = false"
        >
          <div v-if="activeSpotlight" class="animate-float relative">
            <div class="absolute -inset-2 rounded-[28px] bg-gradient-to-tr from-[#EAE2D3] via-[#F4EFE6] to-transparent opacity-80 blur-sm"></div>

            <NuxtLink
              :to="`/products/${activeSpotlight.slug}`"
              class="group relative block bg-[#FAF8F5] border border-[#DCD3C2] rounded-3xl p-4 sm:p-5 shadow-md hover:border-[#1C1917] transition-all duration-300"
            >
              <div class="flex items-center justify-between mb-3">
                <span class="inline-flex items-center gap-1.5 bg-[#1C1917] text-white text-[10px] font-bold uppercase tracking-wider px-3 py-1 rounded-full">
                  Sorotan Grosir #{{ spotlightIndex + 1 }}
                </span>
                <span class="text-[11px] font-semibold text-[#6B4423]">
                  Terjual {{ activeSpotlight.sold_count }} pcs
                </span>
              </div>

              <div class="aspect-[16/10] rounded-2xl overflow-hidden bg-[#EAE2D3] relative">
                <img
                  v-if="activeSpotlight.thumbnail"
                  :src="activeSpotlight.thumbnail"
                  :alt="activeSpotlight.title"
                  class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-700"
                />
                <div v-else class="w-full h-full flex items-center justify-center font-editorial italic text-[#78716C] text-base px-4 text-center">
                  {{ activeSpotlight.category_name }}
                </div>
                <span class="absolute bottom-2.5 left-2.5 bg-white/95 backdrop-blur-xs text-[#1C1917] text-[10px] font-bold px-2.5 py-1 rounded-full border border-[#E5DDD0]">
                  MOQ {{ activeSpotlight.moq }} PCS
                </span>
              </div>

              <div class="mt-4 space-y-1.5">
                <p class="text-[11px] font-medium text-[#78716C]">
                  {{ activeSpotlight.store_name }} · {{ activeSpotlight.store_city }}
                </p>
                <h2 class="font-editorial text-lg sm:text-xl font-bold text-[#1C1917] line-clamp-1 group-hover:text-[#6B4423] transition-colors">
                  {{ activeSpotlight.title }}
                </h2>
                <div class="pt-2 flex items-center justify-between border-t border-[#E5DDD0]">
                  <div>
                    <span class="block text-[10px] text-[#78716C]">Mulai dari</span>
                    <span class="font-bold text-base text-[#1C1917]">{{ formatHalu(activeSpotlight.min_price) }}</span>
                  </div>
                  <span class="bg-[#1C1917] group-hover:bg-[#6B4423] text-white text-xs font-medium px-4 py-2 rounded-full transition-colors">
                    Lihat Produk →
                  </span>
                </div>
              </div>
            </NuxtLink>

            <!-- Indikator Slide Produk -->
            <div v-if="spotlightProducts.length > 1" class="flex items-center justify-center gap-2 mt-4">
              <button
                v-for="(sp, idx) in spotlightProducts"
                :key="sp.id"
                type="button"
                @click="spotlightIndex = idx"
                :aria-label="`Tampilkan produk ${idx + 1}`"
                class="h-2 rounded-full transition-all duration-300"
                :class="spotlightIndex === idx ? 'w-7 bg-[#1C1917]' : 'w-2 bg-[#DCD3C2] hover:bg-[#78716C]'"
              />
            </div>
          </div>

          <!-- Fallback jika produk belum ada -->
          <div v-else class="animate-float bg-[#FAF8F5] border border-[#DCD3C2] rounded-3xl p-6 space-y-4 shadow-sm">
            <span class="inline-block bg-[#1C1917] text-white text-[10px] font-bold uppercase tracking-wider px-3 py-1 rounded-full">
              HaluPay Priority
            </span>
            <p class="font-editorial text-2xl font-bold text-[#1C1917]">Modal Awal Tanpa Batas</p>
            <p class="text-xs text-[#57534E] leading-relaxed">
              Top up saldo instan kapan saja dan mulai transaksi grosir pertamamu di HaluMart.
            </p>
            <NuxtLink to="/wallet" class="inline-block text-xs font-bold text-[#6B4423] underline">
              Buka Dompet Halu →
            </NuxtLink>
          </div>
        </div>
      </div>
    </section>

    <!-- Etalase Produk Berjalan Otomatis (Smooth Infinite Marquee) -->
    <section v-if="marqueeProducts.length" class="space-y-4">
      <div class="flex items-center justify-between">
        <div class="flex items-center gap-2.5">
          <span class="w-2 h-2 rounded-full bg-[#6B4423]"></span>
          <span class="text-xs font-bold uppercase tracking-widest text-[#57534E]">
            Etalase Grosir Berjalan
          </span>
        </div>
        <span class="text-[11px] text-[#78716C] hidden sm:inline">
          Arahkan kursor ke kartu untuk menjeda
        </span>
      </div>

      <div class="marquee-mask overflow-hidden py-1">
        <div class="marquee-track flex w-max">
          <NuxtLink
            v-for="(item, idx) in marqueeProducts"
            :key="`${item.id}-${idx}`"
            :to="`/products/${item.slug}`"
            class="group mr-5 w-64 sm:w-72 shrink-0 bg-white border border-[#E5DDD0] hover:border-[#1C1917] rounded-2xl p-3.5 shadow-xs hover:shadow-md transition-all duration-300 hover:-translate-y-1 flex items-center gap-3.5"
          >
            <div class="w-16 h-16 rounded-xl bg-[#EAE2D3] overflow-hidden shrink-0 flex items-center justify-center">
              <img
                v-if="item.thumbnail"
                :src="item.thumbnail"
                :alt="item.title"
                class="w-full h-full object-cover group-hover:scale-110 transition-transform duration-500"
              />
              <span v-else class="font-editorial italic text-[10px] text-[#78716C] text-center px-1">
                {{ item.category_name }}
              </span>
            </div>

            <div class="min-w-0 flex-1">
              <span class="inline-block text-[10px] font-semibold text-[#6B4423] bg-[#F4EFE6] px-2 py-0.5 rounded-full">
                MOQ {{ item.moq }} pcs
              </span>
              <p class="font-editorial font-bold text-sm text-[#1C1917] truncate mt-1 group-hover:text-[#6B4423] transition-colors">
                {{ item.title }}
              </p>
              <p class="text-xs font-bold text-[#1C1917] mt-0.5">
                {{ formatHalu(item.min_price) }}
              </p>
            </div>
          </NuxtLink>
        </div>
      </div>
    </section>

    <!-- Banner Promo (Editorial Swiss & Fintech Card Style) -->
    <section v-if="banners?.data?.length" class="grid grid-cols-1 md:grid-cols-2 gap-6">
      <NuxtLink
        v-for="(b, idx) in banners.data"
        :key="b.id"
        :to="b.link_url || '/products'"
        class="group relative flex flex-col justify-between rounded-2xl overflow-hidden border border-[#E5DDD0] hover:border-[#1C1917] bg-white shadow-sm transition-all duration-300 hover:-translate-y-1 hover:shadow-md"
      >
        <!-- KARTU 1 (INDEX GENAP): GAYA GROSIR / LOGISTIK ORANYE -->
        <div
          v-if="idx % 2 === 0"
          class="relative h-56 sm:h-60 bg-[#F26B1D] p-6 sm:p-7 flex flex-col justify-between overflow-hidden text-white"
        >
          <!-- Technical Grid -->
          <div
            class="absolute inset-0 opacity-20 transition-transform duration-500 group-hover:scale-105"
            style="background-image: linear-gradient(to right, rgba(255,255,255,0.4) 1px, transparent 1px), linear-gradient(to bottom, rgba(255,255,255,0.4) 1px, transparent 1px); background-size: 24px 24px;"
          ></div>

          <div class="relative z-10 flex items-center justify-between text-[11px] font-mono tracking-widest uppercase text-white/85">
            <span class="px-2 py-0.5 rounded bg-black/15">BATCH // 2026-SIM</span>
            <span>MOQ 1 PCS — ∞</span>
          </div>

          <div class="relative z-10 my-auto pr-20">
            <h3 class="text-3xl sm:text-4xl font-extrabold tracking-tight leading-none">
              HaluMart
            </h3>
            <p class="font-editorial italic text-2xl sm:text-3xl text-[#FFF3E6] mt-1">
              Grosir Simulasi
            </p>
          </div>

          <div class="relative z-10 flex items-center gap-3 text-[11px] font-mono text-white/80">
            <span>DISKON 99.9%</span>
            <span class="h-1 w-1 rounded-full bg-white/60"></span>
            <span>KODE: HL-00093</span>
          </div>

          <!-- SVG Kardus Isometrik -->
          <svg
            class="absolute -right-4 -bottom-4 w-44 h-44 text-white/20 transition-transform duration-500 group-hover:rotate-3 group-hover:scale-105 pointer-events-none"
            viewBox="0 0 160 160"
            fill="none"
          >
            <path d="M80 22L134 53V115L80 146L26 115V53L80 22Z" stroke="currentColor" stroke-width="2.5" />
            <path d="M80 22V84M80 84L134 53M80 84L26 53" stroke="currentColor" stroke-width="2.5" />
            <path d="M53 37.5L107 68.5V95" stroke="currentColor" stroke-width="2" stroke-dasharray="4 4" />
            <circle cx="118" cy="42" r="24" stroke="currentColor" stroke-width="1.5" stroke-dasharray="3 3" />
          </svg>
        </div>

        <!-- KARTU 2 (INDEX GANJIL): GAYA FINTECH NAVY BLACK-PRIORITY -->
        <div
          v-else
          class="relative h-56 sm:h-60 bg-[#111C2D] p-6 sm:p-7 flex flex-col justify-between overflow-hidden text-[#F7F3EB]"
        >
          <!-- Inset Frame & Crosshairs -->
          <div class="absolute inset-3 rounded-xl border border-[#F7F3EB]/15 pointer-events-none"></div>
          <span class="absolute top-2 left-2 text-[10px] font-mono text-[#E5C158]/60 select-none">+</span>
          <span class="absolute top-2 right-2 text-[10px] font-mono text-[#E5C158]/60 select-none">+</span>
          <span class="absolute bottom-2 left-2 text-[10px] font-mono text-[#E5C158]/60 select-none">+</span>
          <span class="absolute bottom-2 right-2 text-[10px] font-mono text-[#E5C158]/60 select-none">+</span>

          <div class="relative z-10 flex items-center justify-between">
            <div class="flex items-center gap-2 text-[11px] font-mono tracking-widest uppercase text-[#E5C158]">
              <span class="w-2 h-2 rounded-full bg-emerald-400 animate-pulse"></span>
              <span>HALUPAY VAULT</span>
            </div>

            <!-- Chip EMV -->
            <svg class="w-9 h-7 text-[#E5C158]/80" viewBox="0 0 36 28" fill="none">
              <rect x="1" y="1" width="34" height="26" rx="4" stroke="currentColor" stroke-width="1.5" />
              <path d="M12 1V27M24 1V27M1 10H12M24 10H35M1 18H12M24 18H35" stroke="currentColor" stroke-width="1.2" />
            </svg>
          </div>

          <div class="relative z-10 my-auto">
            <h3 class="text-3xl sm:text-4xl font-bold tracking-tight text-white">
              Top Up Halu Instan
            </h3>
            <p class="font-mono text-xs sm:text-sm text-[#E5C158] mt-2 tracking-wider">
              LIMIT: Rp 50.000 → Rp 999.999.999.999+
            </p>
          </div>

          <div class="relative z-10 flex items-end justify-between opacity-50">
            <div class="flex items-end gap-[3px] h-4">
              <span class="w-[2px] h-full bg-[#F7F3EB]"></span>
              <span class="w-[1px] h-3 bg-[#F7F3EB]"></span>
              <span class="w-[3px] h-full bg-[#F7F3EB]"></span>
              <span class="w-[1px] h-2 bg-[#F7F3EB]"></span>
              <span class="w-[2px] h-full bg-[#F7F3EB]"></span>
              <span class="w-[4px] h-3.5 bg-[#F7F3EB]"></span>
              <span class="w-[1px] h-full bg-[#F7F3EB]"></span>
              <span class="w-[2px] h-2.5 bg-[#F7F3EB]"></span>
              <span class="w-[3px] h-full bg-[#F7F3EB]"></span>
            </div>
            <span class="text-[10px] font-mono tracking-widest">PRIORITY // BLACK</span>
          </div>
        </div>

        <!-- Footer Kartu -->
        <div class="p-5 bg-white flex items-center justify-between gap-4">
          <div>
            <span
              class="inline-block text-[10px] font-bold uppercase tracking-wider px-2.5 py-0.5 rounded-full mb-1.5"
              :class="idx % 2 === 0 ? 'bg-[#FFF1E6] text-[#D9580E]' : 'bg-[#EEF1F6] text-[#111C2D]'"
            >
              {{ idx % 2 === 0 ? 'Katalog Grosir' : 'Klaim Harian' }}
            </span>
            <p class="font-editorial text-lg font-bold text-[#1C1917] group-hover:text-[#6B4423] transition-colors">
              {{ b.title }}
            </p>
          </div>
          <span
            class="w-9 h-9 rounded-full bg-[#FAF8F5] border border-[#DCD3C2] flex items-center justify-center text-sm font-bold shrink-0 transition-all duration-300 group-hover:translate-x-0.5"
            :class="idx % 2 === 0 ? 'group-hover:bg-[#F26B1D] group-hover:border-[#F26B1D] group-hover:text-white' : 'group-hover:bg-[#111C2D] group-hover:border-[#111C2D] group-hover:text-white'"
          >
            →
          </span>
        </div>
      </NuxtLink>
    </section>

    <!-- Mitra Grosir Pilihan (Etalase Toko Terverifikasi) -->
    <section v-if="featuredStores.length">
      <div class="flex items-end justify-between mb-6">
        <div>
          <span class="text-[11px] font-bold uppercase tracking-widest text-[#78716C]">Suplier &amp; Pabrik</span>
          <h2 class="font-editorial text-2xl sm:text-3xl font-bold text-[#1C1917] mt-1">Mitra Grosir Pilihan</h2>
        </div>
        <NuxtLink to="/seller" class="text-sm font-medium text-[#1C1917] hover:text-[#6B4423] underline underline-offset-4 transition-colors">
          Buka Toko Anda
        </NuxtLink>
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4 sm:gap-5">
        <NuxtLink
          v-for="(st, idx) in featuredStores"
          :key="st.name"
          :to="{ path: '/products', query: { q: st.name } }"
          :style="{ animationDelay: `${idx * 80}ms` }"
          class="animate-fade-up group bg-white border border-[#E5DDD0] hover:border-[#1C1917] rounded-2xl p-5 shadow-xs hover:shadow-md transition-all duration-300 hover:-translate-y-1 flex flex-col justify-between space-y-4"
        >
          <div class="flex items-center gap-3.5">
            <img
              v-if="st.logoUrl"
              :src="st.logoUrl"
              :alt="st.name"
              class="w-12 h-12 rounded-2xl object-cover border border-[#E5DDD0] shrink-0 group-hover:scale-105 transition-transform duration-300"
            />
            <div
              v-else
              class="w-12 h-12 rounded-2xl bg-[#1C1917] text-[#F4EFE6] font-editorial italic font-bold flex items-center justify-center text-xl shrink-0 group-hover:bg-[#6B4423] transition-colors"
            >
              {{ st.name.charAt(0).toUpperCase() }}
            </div>

            <div class="min-w-0">
              <span class="inline-flex items-center gap-1 text-[10px] font-bold uppercase tracking-wider text-[#6B4423] bg-[#F4EFE6] px-2 py-0.5 rounded-full">
                Mitra Resmi
              </span>
              <h3 class="font-editorial font-bold text-base text-[#1C1917] truncate mt-1 group-hover:text-[#6B4423] transition-colors">
                {{ st.name }}
              </h3>
              <p class="text-xs text-[#78716C] truncate">{{ st.city }}</p>
            </div>
          </div>

          <div class="pt-3 border-t border-[#F4EFE6] flex items-center justify-between text-xs">
            <span class="text-[#57534E]">
              <strong class="text-[#1C1917]">{{ st.productCount }}</strong> etalase · {{ st.totalSold }} terjual
            </span>
            <span class="font-semibold text-[#6B4423] group-hover:translate-x-0.5 transition-transform">
              Kunjungi →
            </span>
          </div>
        </NuxtLink>
      </div>
    </section>

    <!-- Kategori -->
    <section v-if="categories?.data?.length">
      <div class="flex items-end justify-between mb-6">
        <div>
          <span class="text-[11px] font-bold uppercase tracking-widest text-[#78716C]">Eksplorasi</span>
          <h2 class="font-editorial text-2xl sm:text-3xl font-bold text-[#1C1917] mt-1">Kategori Grosir</h2>
        </div>
        <NuxtLink to="/products" class="text-sm font-medium text-[#1C1917] hover:text-[#6B4423] underline underline-offset-4 transition-colors">
          Lihat Semua
        </NuxtLink>
      </div>
      <div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 gap-4 sm:gap-5">
        <NuxtLink
          v-for="(cat, i) in categories.data"
          :key="cat.id"
          :to="{ path: '/products', query: { category: cat.slug } }"
          :style="{ animationDelay: `${i * 70}ms` }"
          class="animate-fade-up group bg-white border border-[#E5DDD0] rounded-2xl p-5 hover:border-[#1C1917] transition-all duration-300 hover:-translate-y-1 shadow-sm flex flex-col justify-between"
        >
          <div>
            <div class="flex items-center justify-between mb-3">
              <span class="inline-block bg-[#F4EFE6] text-[#78716C] text-[10px] font-semibold uppercase tracking-wider px-2.5 py-0.5 rounded-full">
                Kategori
              </span>
              <span class="font-editorial italic text-xs text-[#A8A29E] group-hover:text-[#1C1917] transition-colors">
                0{{ i + 1 }}
              </span>
            </div>
            <p class="font-editorial font-bold text-lg text-[#1C1917] group-hover:text-[#6B4423] transition-colors">{{ cat.name }}</p>
          </div>
          <div class="flex items-center justify-between mt-3 pt-2.5 border-t border-[#F4EFE6]">
            <p class="text-xs text-[#57534E]">
              {{ cat.children?.length ? `${cat.children.length} subkategori` : 'Lihat koleksi' }}
            </p>
            <span class="text-xs font-bold text-[#6B4423] group-hover:translate-x-1 transition-transform">→</span>
          </div>
        </NuxtLink>
      </div>
    </section>

    <!-- Produk Unggulan dengan Animasi Card Lift, Zoom & Sheen -->
    <section>
      <div class="flex items-end justify-between mb-6">
        <div>
          <span class="text-[11px] font-bold uppercase tracking-widest text-[#78716C]">Pilihan Kurasi</span>
          <h2 class="font-editorial text-2xl sm:text-3xl font-bold text-[#1C1917] mt-1">Produk Grosir Unggulan</h2>
        </div>
        <NuxtLink to="/products" class="text-sm font-medium text-[#1C1917] hover:text-[#6B4423] underline underline-offset-4 transition-colors">
          Semua Produk
        </NuxtLink>
      </div>

      <div v-if="products?.data?.length" class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6 sm:gap-7">
        <NuxtLink
          v-for="(item, i) in products.data"
          :key="item.id"
          :to="`/products/${item.slug}`"
          :style="{ animationDelay: `${i * 90}ms` }"
          class="animate-fade-up group bg-white border border-[#E5DDD0] hover:border-[#1C1917] rounded-2xl overflow-hidden shadow-sm hover:shadow-lg transition-all duration-300 hover:-translate-y-1.5 flex flex-col"
        >
          <!-- Gambar Atas + Efek Kilau & Zoom -->
          <div class="aspect-[16/10] bg-[#EAE2D3] flex items-center justify-center text-[#78716C] text-xs font-medium overflow-hidden relative">
            <img
              v-if="item.thumbnail"
              :src="item.thumbnail"
              :alt="item.title"
              class="w-full h-full object-cover group-hover:scale-110 transition-transform duration-700 ease-out"
            />
            <span v-else class="px-4 text-center font-editorial italic text-sm">{{ item.category_name }}</span>

            <!-- Sapuan Kilau Halus saat Hover -->
            <div class="sheen-overlay pointer-events-none absolute inset-0"></div>

            <!-- Badge Rating & Terjual -->
            <div class="absolute top-3 left-3 right-3 flex items-center justify-between pointer-events-none">
              <span class="bg-white/95 backdrop-blur-xs text-[#1C1917] text-[10px] font-bold px-2.5 py-1 rounded-full border border-[#E5DDD0] shadow-2xs">
                ★ {{ item.rating_avg.toFixed(1) }}
              </span>
              <span class="bg-[#1C1917]/85 text-white text-[10px] font-medium px-2.5 py-1 rounded-full">
                {{ item.sold_count }} terjual
              </span>
            </div>
          </div>

          <!-- Konten Kartu -->
          <div class="p-6 flex-1 flex flex-col justify-between space-y-4">
            <div>
              <span class="inline-block bg-[#F4EFE6] text-[#78716C] text-[10px] font-semibold uppercase tracking-wider px-2.5 py-1 rounded-full">
                {{ item.category_name }} · MOQ {{ item.moq }} PCS
              </span>
              <h3 class="font-editorial text-xl font-bold text-[#1C1917] mt-3 line-clamp-2 leading-snug group-hover:text-[#6B4423] transition-colors">
                {{ item.title }}
              </h3>
              <p class="text-sm text-[#57534E] mt-2 line-clamp-2">
                Disediakan oleh {{ item.store_name }} ({{ item.store_city }}) — harga grosir bertingkat tersedia.
              </p>
            </div>

            <div class="pt-3.5 border-t border-[#F4EFE6] flex items-center justify-between gap-2">
              <div>
                <span class="block text-[10px] text-[#78716C]">Harga mulai</span>
                <p class="text-[#1C1917] font-bold text-base">
                  {{ formatHalu(item.min_price) }}
                </p>
              </div>
              <span class="inline-flex items-center gap-1 bg-[#FAF8F5] group-hover:bg-[#1C1917] text-[#1C1917] group-hover:text-white border border-[#DCD3C2] group-hover:border-[#1C1917] text-xs font-semibold px-3.5 py-2 rounded-full transition-all duration-300">
                Borong <span class="group-hover:translate-x-0.5 transition-transform">→</span>
              </span>
            </div>
          </div>
        </NuxtLink>
      </div>
      <div v-else class="bg-white border border-[#E5DDD0] rounded-2xl p-10 text-center text-[#57534E] text-sm">
        Belum ada produk unggulan yang tersedia.
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import type { Banner, Category, ProductSummary } from '~/types/api'

const { request } = useApi()
const { formatHalu } = useFormat()

const { data: banners } = await useAsyncData('home-banners', () =>
  request<Banner[]>('/banners')
)

const { data: categories } = await useAsyncData('home-categories', () =>
  request<Category[]>('/categories')
)

const { data: products } = await useAsyncData('home-featured-products', () =>
  request<ProductSummary[]>('/products', { query: { featured: true, per_page: 12 } })
)

// Spotlight Hero Slider
const spotlightIndex = ref(0)
const spotlightPaused = ref(false)
const spotlightProducts = computed(() => (products.value?.data || []).slice(0, 4))
const activeSpotlight = computed(() => spotlightProducts.value[spotlightIndex.value] || null)

// Etalase Produk Berjalan
const marqueeProducts = computed(() => {
  const list = products.value?.data || []
  if (!list.length) return []
  return [...list, ...list]
})

// Ekstraksi Mitra Grosir Pilihan dari daftar produk
interface FeaturedStoreCard {
  name: string
  city: string
  logoUrl: string
  productCount: number
  totalSold: number
}

const featuredStores = computed<FeaturedStoreCard[]>(() => {
  const list = products.value?.data || []
  const map = new Map<string, FeaturedStoreCard>()

  for (const item of list) {
    if (!item.store_name) continue
    const extra = item as unknown as Record<string, unknown>
    const logo = typeof extra.store_logo_url === 'string' ? extra.store_logo_url : ''
    const existing = map.get(item.store_name)

    if (existing) {
      existing.productCount += 1
      existing.totalSold += item.sold_count || 0
      if (!existing.logoUrl && logo) existing.logoUrl = logo
    } else {
      map.set(item.store_name, {
        name: item.store_name,
        city: item.store_city || 'Indonesia',
        logoUrl: logo,
        productCount: 1,
        totalSold: item.sold_count || 0,
      })
    }
  }

  return Array.from(map.values())
    .sort((a, b) => b.totalSold - a.totalSold)
    .slice(0, 4)
})

let spotlightTimer: ReturnType<typeof setInterval> | null = null

onMounted(() => {
  spotlightTimer = setInterval(() => {
    if (!spotlightPaused.value && spotlightProducts.value.length > 1) {
      spotlightIndex.value = (spotlightIndex.value + 1) % spotlightProducts.value.length
    }
  }, 4200)
})

onUnmounted(() => {
  if (spotlightTimer) clearInterval(spotlightTimer)
})
</script>

<style scoped>
/* Animasi Melayang Halus untuk Kartu Spotlight di Hero */
@keyframes floatSlow {
  0%, 100% {
    transform: translateY(0px);
  }
  50% {
    transform: translateY(-7px);
  }
}
.animate-float {
  animation: floatSlow 5s ease-in-out infinite;
}
.animate-float:hover {
  animation-play-state: paused;
}

/* Animasi Etalase Produk Berjalan (Marquee) */
@keyframes marqueeScroll {
  0% {
    transform: translateX(0);
  }
  100% {
    transform: translateX(-50%);
  }
}
.marquee-track {
  animation: marqueeScroll 32s linear infinite;
}
.marquee-track:hover {
  animation-play-state: paused;
}
.marquee-mask {
  -webkit-mask-image: linear-gradient(to right, transparent, black 3%, black 97%, transparent);
  mask-image: linear-gradient(to right, transparent, black 3%, black 97%, transparent);
}

/* Animasi Muncul Bertahap (Staggered Reveal) */
@keyframes fadeUpCard {
  from {
    opacity: 0;
    transform: translateY(14px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}
.animate-fade-up {
  opacity: 0;
  animation: fadeUpCard 0.55s cubic-bezier(0.22, 1, 0.36, 1) forwards;
}

/* Sapuan Kilau Cahaya Perunggu Halus saat Hover Kartu Produk */
.sheen-overlay {
  background: linear-gradient(
    115deg,
    transparent 25%,
    rgba(255, 255, 255, 0.38) 50%,
    transparent 75%
  );
  transform: translateX(-120%);
  transition: transform 0.75s ease;
}
.group:hover .sheen-overlay {
  transform: translateX(120%);
}
</style>