import { anchor } from '@skillroute/components'
import type { Messages } from '@skillroute/i18n'
import { datetimeFormats, messages, numberFormats } from '@skillroute/i18n'
import type { ApiError } from '@skillroute/queries'
import { createClient, headers, reason, violations } from '@skillroute/queries'
import { MutationCache, QueryCache, VueQueryPlugin } from '@tanstack/vue-query'
import { Link, RouterProvider } from '@tanstack/vue-router'
import { createApp } from 'vue'
import { createI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { router } from './router'
import { signin, token } from './utils'
import './utils/monaco'
import './styles.css'

declare module 'vue-i18n' {
  export interface DefineLocaleMessage extends Messages {}
}

const i18n = createI18n({ legacy: false, locale: 'zh-CN', fallbackLocale: 'zh-CN', messages, numberFormats, datetimeFormats })

headers(() => {
  const bearer = token()
  return { 'Accept-Language': i18n.global.locale.value, ...(bearer ? { Authorization: `Bearer ${bearer}` } : {}) }
})

const expired = (error: unknown) => (error as ApiError).status === 401 && Boolean(signin())

const queryClient = createClient({
  queryCache: new QueryCache({ onError: expired }),
  mutationCache: new MutationCache({
    onSuccess: (data, variables, _result, mutation) => {
      const success = mutation.meta?.success
      if (!success) return
      const { key, params } = typeof success === 'function' ? success(data, variables) : success
      toast.success(i18n.global.t(key, params ?? {}))
    },
    onError: (error) => {
      if (expired(error) || Object.keys(violations(error)).length) return
      toast.error(reason(error) || i18n.global.t('ui.failed'))
    },
    onSettled: (_data, _error, _variables, _result, mutation, { client }) =>
      Promise.all((mutation.meta?.invalidates ?? []).map((queryKey) => client.invalidateQueries({ queryKey }))),
  }),
})

createApp(RouterProvider, { router })
  .provide(anchor, Link)
  .use(i18n)
  .use(VueQueryPlugin, { queryClient })
  .mount('#app')
