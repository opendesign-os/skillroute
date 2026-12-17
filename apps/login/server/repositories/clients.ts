import { randomUUID } from 'node:crypto'
import { env } from '../config'
import { logger } from '../logger'
import { oauthClient } from '../schemas'
import { database } from './database'

const standard = ['openid', 'profile', 'email', 'offline_access']

export const scopes = [...standard]

const grants = ['authorization_code', 'refresh_token']

interface Deployment {
  name: string
  applicationType: string
  redirectUris: string[]
  grantTypes: string[]
  postLogoutRedirectUris?: string[]
  enableEndSession?: boolean
}

const settings: Record<string, Deployment> = {
  'skillroute-console': { name: 'skillroute console', applicationType: 'web', redirectUris: [`${env.BETTER_AUTH_URL}/login`], postLogoutRedirectUris: [`${env.BETTER_AUTH_URL}/login`], enableEndSession: true, grantTypes: grants },
  'skillroute-edge': { name: 'skillroute Edge', applicationType: 'native', redirectUris: ['http://127.0.0.1/callback'], grantTypes: [...grants, 'urn:ietf:params:oauth:grant-type:device_code'] },
}

export async function register(clients: { id: string; public: boolean; scopes: string[] }[]) {
  const now = new Date()
  for (const client of clients) {
    const setting = settings[client.id]
    if (!setting) {
      logger.warn({ client: client.id }, 'The registry declares a client without deployment settings')
      continue
    }
    const values = {
      ...setting,
      clientId: client.id,
      tokenEndpointAuthMethod: client.public ? 'none' : 'client_secret_basic',
      responseTypes: ['code'],
      scopes: [...standard, ...client.scopes],
      requirePKCE: true,
      skipConsent: true,
      updatedAt: now,
    }
    await database
      .insert(oauthClient)
      .values({ ...values, id: randomUUID(), createdAt: now })
      .onConflictDoUpdate({ target: oauthClient.clientId, set: values })
  }
}
