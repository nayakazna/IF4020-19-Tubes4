const rupiah = new Intl.NumberFormat('id-ID', {
  style: 'currency',
  currency: 'IDR',
  maximumFractionDigits: 0,
})

export function formatRupiah(value: number): string {
  const rounded = Math.round(value)
  return rounded < 0 ? `−${rupiah.format(-rounded)}` : rupiah.format(rounded)
}

export function formatRaw(value: number): string {
  return value.toFixed(9)
}

export function formatBytes(bytes: number): string {
  return `${(bytes / 1024).toFixed(1)} KiB`
}

export function clip(text: string, length: number): string {
  return text.length <= length ? text : `${text.slice(0, length)}…`
}

export function formatDiscount(code: string, rate: number, cut: number): string {
  const parts: string[] = []
  if (rate > 0) parts.push(`${Math.round(rate * 100)}%`)
  if (cut > 0) parts.push(`−${formatRupiah(cut)}`)
  return parts.length ? `${code}: ${parts.join(' ')}` : 'Tanpa diskon'
}
