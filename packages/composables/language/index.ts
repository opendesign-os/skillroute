import type { Language } from '@skillroute/i18n'
import { languages } from '@skillroute/i18n'
import { useStorage } from '@vueuse/core'
import { watchEffect } from 'vue'
import { useI18n } from 'vue-i18n'

export function useLanguage() {
  const { locale } = useI18n({ useScope: 'global' })
  const language = useStorage<Language>('skillroute.language', 'zh-CN', localStorage, { writeDefaults: false })
  watchEffect(() => {
    locale.value = language.value
    document.documentElement.lang = language.value
  })
  return { language, languages }
}
