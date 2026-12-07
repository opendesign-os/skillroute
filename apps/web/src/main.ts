import type { Messages } from '@skillroute/i18n'
import { datetimeFormats, messages, numberFormats } from '@skillroute/i18n'
import type { ApiError } from '@skillroute/queries'
import { authorize, createClient, invalid, reason } from '@skillroute/queries'
import { MutationCache, QueryCache, VueQueryPlugin } from '@tanstack/vue-query'
import { RouterProvider } from '@tanstack/vue-router'
import { createApp } from 'vue'
import { createI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { router } from './router'
import { signin, token } from './utils'
import './styles.css'

declare module 'vue-i18n' {
  export interface DefineLocaleMessage extends Messages {}
}

const i18n = createI18n({ legacy: false, locale: 'zh-CN', fallbackLocale: 'zh-CN', messages, numberFormats, datetimeFormats })

authorize(token)

const expired = (error: unknown) => (error as ApiError).status === 401 && Boolean(signin())

const queryClient = createClient({
  queryCache: new QueryCache({ onError: expired }),
  mutationCache: new MutationCache({
    onError: (error) => {
      if (expired(error) || Object.keys(invalid(error)).length) return
      toast.error(reason(error) || i18n.global.t('ui.failed'))
    },
  }),
})

createApp(RouterProvider, { router })
  .use(i18n)
  .use(VueQueryPlugin, { queryClient })
  .mount('#app')
