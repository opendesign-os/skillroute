import { reason } from '@skillroute/queries'
import type { Ref } from 'vue'
import { useI18n } from 'vue-i18n'

interface State {
  isLoading: Ref<boolean>
  isError: Ref<boolean>
  error: Ref<unknown>
}

export function useEmpty() {
  const { t } = useI18n()
  return (...queries: State[]) => {
    const failed = queries.find((query) => query.isError.value)
    if (failed) return t('ui.unavailable', { reason: reason(failed.error.value) })
    if (queries.some((query) => query.isLoading.value)) return t('ui.loading')
    return t('ui.empty')
  }
}
