import type { Language } from '@skillroute/i18n'
import { languages } from '@skillroute/i18n'
import { useStorage } from '@vueuse/core'
import { watchEffect } from 'vue'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'

const locales = { 'zh-CN': z.locales.zhCN, 'en-US': z.locales.en } satisfies Record<Language, unknown>

export function useLanguage() {
  const { locale } = useI18n({ useScope: 'global' })
  const language = useStorage<Language>('skillroute.language', 'zh-CN', localStorage, { writeDefaults: false })
  watchEffect(() => {
    locale.value = language.value
    document.documentElement.lang = language.value
    z.config(locales[language.value]())
  })
  return { language, languages }
}
