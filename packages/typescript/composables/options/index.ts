import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

export function useOptions<T extends string>(scope: string, values: readonly T[]) {
  const { t } = useI18n()
  return computed(() => values.map((value) => ({ value, label: t(`${scope}.${value}`) })))
}

export function useLabel() {
  const { t, te } = useI18n()
  return (scope: string, value: string) => (te(`${scope}.${value}`) ? t(`${scope}.${value}`) : value)
}
