import { document } from '../clients'
import { logger } from '../logger'
import { register, standard } from '../repositories'
import type { Auth } from './auth'
import { configure } from './auth'

export const { promise: ready, resolve } = Promise.withResolvers<Auth>()

export async function prepare() {
  for (;;) {
    const found = await document().catch((error: unknown) => {
      logger.warn(error, 'Reading the registry failed')
      return undefined
    })
    if (found) {
      await register(found.clients)
      resolve(configure([...standard, ...found.scopes.map((scope) => scope.name)]))
      return
    }
    logger.warn('Waiting for the organization module to publish its registry')
    await new Promise((done) => setTimeout(done, 5000))
  }
}
