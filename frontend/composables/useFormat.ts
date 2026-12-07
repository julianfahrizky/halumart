export function useFormat() {
  const formatHalu = (amount: number | undefined | null): string => {
    const val = typeof amount === 'number' ? amount : 0
    return `Rp Halu ${new Intl.NumberFormat('id-ID').format(val)}`
  }

  const formatDateWIB = (iso: string): string => {
    return new Intl.DateTimeFormat('id-ID', {
      dateStyle: 'medium',
      timeStyle: 'short',
      timeZone: 'Asia/Jakarta',
    }).format(new Date(iso))
  }

  return { formatHalu, formatDateWIB }
}

