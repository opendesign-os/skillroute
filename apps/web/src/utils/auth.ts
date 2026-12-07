import type { User } from 'oidc-client-ts'
import { InMemoryWebStorage, UserManager, WebStorageStateStore } from 'oidc-client-ts'
import { shallowRef } from 'vue'

const manager = new UserManager({
  authority: import.meta.env.VITE_OIDC_ISSUER,
  client_id: import.meta.env.VITE_OIDC_CLIENT,
  redirect_uri: `${location.origin}/login`,
  post_logout_redirect_uri: `${location.origin}/login`,
  scope: 'openid profile offline_access',
  userStore: new WebStorageStateStore({ store: new InMemoryWebStorage() }),
  automaticSilentRenew: true,
})

export const account = shallowRef<User | null>(null)

manager.events.addUserLoaded((user) => {
  account.value = user
})
manager.events.addUserUnloaded(() => {
  account.value = null
})

export const token = () => account.value?.access_token

export const here = () => location.pathname + location.search

export const signin = (target = here()) => manager.signinRedirect({ state: target })

export const signout = () => manager.signoutRedirect()

export async function finish(): Promise<string> {
  const user = await manager.signinRedirectCallback()
  account.value = user
  return typeof user.state === 'string' && user.state.startsWith('/') ? user.state : '/'
}
