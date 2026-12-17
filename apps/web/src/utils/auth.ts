import type { User } from 'oidc-client-ts'
import { InMemoryWebStorage, UserManager, WebStorageStateStore } from 'oidc-client-ts'
import { shallowRef } from 'vue'

interface Metadata {
  resource: string
  authorization_servers: string[]
}

export const account = shallowRef<User | null>(null)

const manager = fetch('/.well-known/oauth-protected-resource')
  .then((response) => response.json() as Promise<Metadata>)
  .then(({ resource, authorization_servers: [authority] }) => {
    const manager = new UserManager({
      authority: authority!,
      client_id: 'skillroute-console',
      redirect_uri: `${location.origin}/login`,
      post_logout_redirect_uri: `${location.origin}/login`,
      scope: 'openid profile email offline_access',
      resource,
      userStore: new WebStorageStateStore({ store: new InMemoryWebStorage() }),
      automaticSilentRenew: true,
    })
    manager.events.addUserLoaded((user) => {
      account.value = user
    })
    manager.events.addUserUnloaded(() => {
      account.value = null
    })
    return manager
  })

export const token = () => account.value?.access_token

export const subject = () => account.value?.profile.sub

const here = () => location.pathname + location.search

export const signin = async (target = here(), prompt?: string) => (await manager).signinRedirect({ state: target, prompt })

export const signout = async () => (await manager).signoutRedirect()

export async function finish(): Promise<string> {
  const user = await (await manager).signinRedirectCallback()
  account.value = user
  return typeof user.state === 'string' && user.state.startsWith('/') ? user.state : '/'
}
