import type { TimeAgoUnit } from '@vueuse/core'
import { createSharedComposable, formatTimeAgoIntl, useIntervalFn, useNow } from '@vueuse/core'
import { useI18n } from 'vue-i18n'

const second = 1_000
export const minute = 60 * second
export const hour = 60 * minute
export const day = 24 * hour

const units: TimeAgoUnit[] = [
  { name: 'hour', ms: hour },
  { name: 'minute', ms: minute },
  { name: 'second', ms: second },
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
