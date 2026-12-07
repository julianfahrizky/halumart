<template>
  <div class="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-8 space-y-6">
    <div v-if="!authStore.isAuthenticated" class="bg-white border border-slate-200 rounded-2xl p-10 text-center space-y-4">
      <h1 class="text-2xl font-extrabold text-slate-900">Profil &amp; Alamat Saya</h1>
      <p class="text-slate-600 text-sm">Silakan masuk terlebih dahulu untuk mengelola profil dan alamat pengiriman.</p>
      <NuxtLink to="/login" class="inline-block bg-orange-600 text-white px-5 py-2.5 rounded-lg font-semibold text-sm">
        Masuk ke Akun
      </NuxtLink>
    </div>

    <template v-else>
      <div class="flex items-center justify-between">
        <h1 class="text-2xl font-extrabold text-slate-900">Profil &amp; Alamat Pengiriman</h1>
        <NuxtLink to="/cart" class="text-xs font-semibold text-orange-600 hover:underline">← Kembali ke Keranjang</NuxtLink>
      </div>

      <p v-if="feedback" class="p-3 rounded-xl text-sm font-medium" :class="isError ? 'bg-red-50 text-red-700 border border-red-200' : 'bg-emerald-50 text-emerald-700 border border-emerald-200'">
        {{ feedback }}
      </p>

      <!-- Profil Akun -->
      <form @submit.prevent="updateProfile" class="bg-white border border-slate-200 rounded-2xl p-6 space-y-4">
        <h2 class="text-base font-bold text-slate-900">Informasi Akun</h2>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label class="block text-xs font-semibold text-slate-600 mb-1">Nama Tampilan</label>
            <input v-model="profileForm.name" type="text" required minlength="2" class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
          </div>
          <div>
            <label class="block text-xs font-semibold text-slate-600 mb-1">Email</label>
            <input :value="authStore.user?.email" type="email" disabled class="w-full px-3 py-2 border border-slate-200 bg-slate-50 text-slate-500 rounded-lg text-sm" />
          </div>
        </div>
        <button type="submit" :disabled="savingProfile" class="bg-slate-900 hover:bg-slate-800 text-white px-4 py-2 rounded-lg text-xs font-bold disabled:opacity-50">
          {{ savingProfile ? 'Menyimpan...' : 'Simpan Profil' }}
        </button>
      </form>

      <!-- Daftar Alamat -->
      <div class="bg-white border border-slate-200 rounded-2xl p-6 space-y-4">
        <div class="flex items-center justify-between">
          <h2 class="text-base font-bold text-slate-900">Alamat Pengiriman Simulasi</h2>
          <button
            type="button"
            @click="openCreate"
            class="bg-orange-600 hover:bg-orange-700 text-white px-4 py-2 rounded-lg text-xs font-bold"
          >
            + Tambah Alamat
          </button>
        </div>

        <div v-if="loading" class="text-sm text-slate-500 py-6 text-center">Memuat alamat...</div>

        <div v-else-if="addresses.length" class="space-y-3">
          <div
            v-for="addr in addresses"
            :key="addr.id"
            class="border rounded-xl p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
            :class="addr.is_default ? 'border-orange-400 bg-orange-50/40' : 'border-slate-200'"
          >
            <div class="space-y-1 text-sm">
              <div class="flex items-center gap-2">
                <span class="font-bold text-slate-900">{{ addr.label }}</span>
                <span v-if="addr.is_default" class="text-[11px] px-2 py-0.5 rounded-full bg-orange-100 text-orange-700 font-semibold">Utama</span>
              </div>
              <p class="font-semibold text-slate-800">{{ addr.recipient }} · {{ addr.phone }}</p>
              <p class="text-xs text-slate-600">{{ addr.address_text }}, {{ addr.city }}</p>
            </div>
            <div class="flex items-center gap-2 shrink-0">
              <button
                v-if="!addr.is_default"
                type="button"
                @click="setDefault(addr)"
                :disabled="actionLoading"
                class="text-xs px-2.5 py-1.5 rounded-lg border border-slate-300 text-slate-700 hover:bg-slate-50 font-semibold"
              >
                Jadikan Utama
              </button>
              <button
                type="button"
                @click="openEdit(addr)"
                :disabled="actionLoading"
                class="text-xs px-2.5 py-1.5 rounded-lg border border-slate-300 text-slate-700 hover:bg-slate-50 font-semibold"
              >
                Edit
              </button>
              <button
                type="button"
                @click="deleteAddress(addr.id)"
                :disabled="actionLoading"
                class="text-xs px-2.5 py-1.5 rounded-lg border border-red-200 text-red-600 hover:bg-red-50 font-semibold"
              >
                Hapus
              </button>
            </div>
          </div>
        </div>

        <div v-else class="text-center py-8 text-sm text-slate-500">
          Belum ada alamat pengiriman tersimpan. Tambahkan alamat untuk mulai checkout.
        </div>
      </div>
    </template>

    <!-- Modal Tambah/Edit Alamat -->
    <div v-if="showModal" class="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4">
      <div class="bg-white rounded-2xl p-6 max-w-md w-full space-y-4">
        <div class="flex items-center justify-between">
          <h3 class="font-bold text-slate-900">{{ editingId ? 'Edit Alamat' : 'Tambah Alamat Baru' }}</h3>
          <button @click="showModal = false" class="text-slate-400 hover:text-slate-600">✕</button>
        </div>
        <form @submit.prevent="saveAddress" class="space-y-3">
          <div>
            <label class="block text-xs font-semibold text-slate-600 mb-1">Label Alamat</label>
            <input v-model="form.label" type="text" required placeholder="Rumah Halu / Kantor Imajinasi" class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-xs font-semibold text-slate-600 mb-1">Nama Penerima</label>
              <input v-model="form.recipient" type="text" required class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            </div>
            <div>
              <label class="block text-xs font-semibold text-slate-600 mb-1">No. Telepon</label>
              <input v-model="form.phone" type="text" required placeholder="081234567890" class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
            </div>
          </div>
          <div>
            <label class="block text-xs font-semibold text-slate-600 mb-1">Kota / Kabupaten</label>
            <input v-model="form.city" type="text" required placeholder="Jakarta Selatan" class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm" />
          </div>
          <div>
            <label class="block text-xs font-semibold text-slate-600 mb-1">Alamat Lengkap</label>
            <textarea v-model="form.address_text" rows="3" required placeholder="Jl. Khayalan No. 99..." class="w-full px-3 py-2 border border-slate-300 rounded-lg text-sm resize-none" />
          </div>
          <label class="flex items-center gap-2 text-xs text-slate-700 cursor-pointer">
            <input v-model="form.is_default" type="checkbox" class="accent-orange-600" />
            <span>Jadikan sebagai alamat utama</span>
          </label>
          <button type="submit" :disabled="actionLoading" class="w-full bg-orange-600 hover:bg-orange-700 text-white py-2.5 rounded-xl font-bold text-sm disabled:opacity-50">
            {{ actionLoading ? 'Menyimpan...' : 'Simpan Alamat' }}
          </button>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { Address, ApiEnvelope, User } from '~/types/api'

const authStore = useAuthStore()
const { request } = useApi()

const loading = ref(true)
const actionLoading = ref(false)
const savingProfile = ref(false)
const addresses = ref<Address[]>([])
const feedback = ref('')
const isError = ref(false)

const profileForm = reactive({ name: authStore.user?.name || '' })

const showModal = ref(false)
const editingId = ref<string | null>(null)
const form = reactive({
  label: 'Rumah Halu',
  recipient: '',
  phone: '',
  city: '',
  address_text: '',
  is_default: true,
})

watch(
  () => authStore.user,
  (u) => {
    if (u) profileForm.name = u.name
  },
  { immediate: true }
)

onMounted(async () => {
  if (authStore.isAuthenticated) {
    await fetchAddresses()
  } else {
    loading.value = false
  }
})

function setFeedback(msg: string, err = false) {
  feedback.value = msg
  isError.value = err
}

async function fetchAddresses() {
  loading.value = true
  try {
    const res = await request<Address[]>('/me/addresses')
    addresses.value = res.data || []
  } catch {
    addresses.value = []
  } finally {
    loading.value = false
  }
}

async function updateProfile() {
  savingProfile.value = true
  feedback.value = ''
  try {
    const res = await request<User>('/me', {
      method: 'PUT',
      body: { name: profileForm.name },
    })
    authStore.user = res.data
    setFeedback('Profil berhasil diperbarui!')
  } catch (e: unknown) {
    const apiErr = e as ApiEnvelope<null>
    setFeedback(apiErr.error?.message || 'Gagal memperbarui profil.', true)
  } finally {
    savingProfile.value = false
  }
}

function openCreate() {
  editingId.value = null
  Object.assign(form, {
    label: 'Rumah Halu',
    recipient: authStore.user?.name || '',
    phone: '',
    city: '',
    address_text: '',
    is_default: addresses.value.length === 0,
  })
  showModal.value = true
}

function openEdit(addr: Address) {
  editingId.value = addr.id
  Object.assign(form, {
    label: addr.label,
    recipient: addr.recipient,
    phone: addr.phone,
    city: addr.city,
    address_text: addr.address_text,
    is_default: addr.is_default,
  })
  showModal.value = true
}

async function saveAddress() {
  actionLoading.value = true
  feedback.value = ''
  try {
    if (editingId.value) {
      await request<Address>(`/me/addresses/${editingId.value}`, {
        method: 'PUT',
        body: { ...form },
      })
      setFeedback('Alamat berhasil diperbarui!')
    } else {
      await request<Address>('/me/addresses', {
        method: 'POST',
        body: { ...form },
      })
      setFeedback('Alamat baru berhasil ditambahkan!')
    }
    showModal.value = false
    await fetchAddresses()
  } catch (e: unknown) {
    const apiErr = e as ApiEnvelope<null>
    setFeedback(apiErr.error?.message || 'Gagal menyimpan alamat.', true)
  } finally {
    actionLoading.value = false
  }
}

async function setDefault(addr: Address) {
  actionLoading.value = true
  try {
    await request<Address>(`/me/addresses/${addr.id}`, {
      method: 'PUT',
      body: {
        label: addr.label,
        recipient: addr.recipient,
        phone: addr.phone,
        city: addr.city,
        address_text: addr.address_text,
        is_default: true,
      },
    })
    setFeedback('Alamat utama berhasil diubah.')
    await fetchAddresses()
  } catch (e: unknown) {
    const apiErr = e as ApiEnvelope<null>
    setFeedback(apiErr.error?.message || 'Gagal mengubah alamat utama.', true)
  } finally {
    actionLoading.value = false
  }
}

async function deleteAddress(id: string) {
  actionLoading.value = true
  try {
    await request(`/me/addresses/${id}`, { method: 'DELETE' })
    addresses.value = addresses.value.filter((a) => a.id !== id)
    setFeedback('Alamat berhasil dihapus.')
  } catch (e: unknown) {
    const apiErr = e as ApiEnvelope<null>
    setFeedback(apiErr.error?.message || 'Gagal menghapus alamat.', true)
  } finally {
    actionLoading.value = false
  }
}
</script>
