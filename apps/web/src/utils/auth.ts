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
      scope: 'openid profile email offline_access iam:admin skills:admin',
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

export const signin = async (target = here()) => (await manager).signinRedirect({ state: target })

export const signout = async () => (await manager).signoutRedirect()

export async function enter(tenant: number) {
  const response = await fetch('/auth/api/tenant', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ tenant: String(tenant) }) })
  if (!response.ok) throw new Error(`Tenant selection failed with status ${response.status}`)
  await signin('/')
}

export async function restore() {
  const response = await fetch('/auth/api/impersonate', { method: 'DELETE' })
  if (!response.ok) throw new Error(`Ending the impersonation failed with status ${response.status}`)
  await signin('/')
}

export async function finish(): Promise<string> {
  const user = await (await manager).signinRedirectCallback()
  account.value = user
  return typeof user.state === 'string' && user.state.startsWith('/') ? user.state : '/'
}
