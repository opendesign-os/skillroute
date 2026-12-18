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

const signature = ['sig', 'exp', 'ba_iat', 'ba_param', 'ba_pl']

export async function renew() {
  const query = new URLSearchParams(window.location.search)
  if (!query.has('sig') || Number(query.get('exp')) * 1000 > Date.now() + 30_000) return
  for (const name of signature) query.delete(name)
  const response = await fetch(`/auth/api/oauth2/authorize?${query}`, { headers: { accept: 'application/json' } })
  const data = (await response.json().catch(() => ({}))) as { url?: string }
  if (response.ok && data.url) window.history.replaceState(window.history.state, '', data.url)
}

export function useReason() {
  const { t, te } = useI18n()
  return (error: object) => {
    const code = 'code' in error ? error.code : 'error' in error ? error.error : undefined
    if (typeof code === 'string' && te(`auth.errors.${code}`)) return t(`auth.errors.${code}`)
    const status = 'status' in error && typeof error.status === 'number' ? error.status : 0
    if (!status) return t('auth.errors.offline')
    if (status === 429) return t('auth.errors.busy')
    return t(status >= 500 ? 'auth.errors.server' : 'auth.errors.unknown')
  }
}

export function useRequest() {
  const reason = useReason()
  const pending = ref(false)
  const failure = ref('')
  async function run<T extends { error: object | null }>(action: () => Promise<T>) {
    failure.value = ''
    pending.value = true
    await renew().catch(() => undefined)
    const result = await action()
    pending.value = false
    if (result.error) failure.value = reason(result.error)
    return result
  }
  return { pending, failure, run }
}
