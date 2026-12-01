import { useClipboard } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'

export function useCopy() {
  const { t } = useI18n()
  const { copy } = useClipboard()
  return (text: string) => copy(text).then(() => toast.success(t('ui.copied')))
}
