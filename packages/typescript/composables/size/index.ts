import { useI18n } from 'vue-i18n'

const units = ['byte', 'kilobyte', 'megabyte', 'gigabyte'] as const

export function useSize() {
  const { locale } = useI18n()
  return (bytes: number) => {
    const step = Math.min(units.length - 1, Math.floor(Math.log(Math.max(bytes, 1)) / Math.log(1024)))
    return new Intl.NumberFormat(locale.value, { style: 'unit', unit: units[step], unitDisplay: step ? 'short' : 'narrow', maximumFractionDigits: step ? 1 : 0 }).format(bytes / 1024 ** step)
  }
}
