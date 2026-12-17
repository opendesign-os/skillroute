import { oauthDeviceAuthorizationClient, oauthProviderClient } from '@better-auth/oauth-provider/client'
import { passkeyClient } from '@better-auth/passkey/client'
import { emailOTPClient, twoFactorClient, usernameClient } from 'better-auth/client/plugins'
import { createAuthClient } from 'better-auth/vue'

export const auth = createAuthClient({
  basePath: '/auth/api',
  plugins: [usernameClient(), emailOTPClient(), twoFactorClient(), passkeyClient(), oauthProviderClient(), oauthDeviceAuthorizationClient()],
})

export function destination() {
  const url = new URL(new URLSearchParams(window.location.search).get('callbackURL') ?? '/', window.location.origin)
  return url.origin === window.location.origin ? url.pathname + url.search : '/'
}

export function proceed(data: object | null) {
  if (!(data && 'redirect' in data && data.redirect)) window.location.assign(destination())
}

export function useReason() {
  const { t, te } = useI18n()
  return (error: object) => {
    const code = 'code' in error ? error.code : 'error' in error ? error.error : undefined
    return typeof code === 'string' && te(`auth.errors.${code}`) ? t(`auth.errors.${code}`) : t('ui.failed')
  }
}

export function useRequest() {
  const reason = useReason()
  const pending = ref(false)
  const failure = ref('')
  async function run<T extends { error: object | null }>(action: () => Promise<T>) {
    failure.value = ''
    pending.value = true
    const result = await action()
    pending.value = false
    if (result.error) failure.value = reason(result.error)
    return result
  }
  return { pending, failure, run }
}
