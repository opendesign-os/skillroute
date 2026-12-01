import { useI18n } from 'vue-i18n'

export function useAgo(now: () => Date = () => new Date()) {
  const { t, d } = useI18n()
  return (value: string | Date) => {
    const seconds = (now().getTime() - new Date(value).getTime()) / 1000
    if (seconds < 60) return t('ago.second')
    if (seconds < 3600) return t('ago.minute', { n: Math.floor(seconds / 60) })
    if (seconds < 86400) return t('ago.hour', { n: Math.floor(seconds / 3600) })
    return d(new Date(value), 'time')
  }
}
