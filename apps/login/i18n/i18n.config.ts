import { datetimeFormats, messages, numberFormats } from '@skillroute/i18n'

export default defineI18nConfig(() => ({ legacy: false, fallbackLocale: 'zh-CN', messages, numberFormats, datetimeFormats }))
