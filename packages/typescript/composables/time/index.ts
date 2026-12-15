import type { TimeAgoUnit } from '@vueuse/core'
import { createSharedComposable, formatTimeAgoIntl, useIntervalFn, useNow } from '@vueuse/core'
import { useI18n } from 'vue-i18n'

const day = 86_400_000

const units: TimeAgoUnit[] = [
  { name: 'hour', ms: 3_600_000 },
  { name: 'minute', ms: 60_000 },
  { name: 'second', ms: 1_000 },
]

const useClock = createSharedComposable(() => useNow({ scheduler: (callback) => useIntervalFn(callback, 30_000) }))

export function useTime() {
  const { d, locale } = useI18n()
  const now = useClock()
  return (value: string | Date) => {
    const date = new Date(value)
    if (now.value.getTime() - date.getTime() >= day) return d(date, 'time')
    return formatTimeAgoIntl(date, { locale: locale.value, units, insertSpace: false }, now.value)
  }
}
