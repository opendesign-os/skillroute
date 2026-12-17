import { document } from '../clients'
import { logger } from '../logger'
import { register, scopes } from '../repositories'

export const { promise: ready, resolve } = Promise.withResolvers<void>()

export async function prepare() {
  for (;;) {
    const found = await document().catch((error: unknown) => {
      logger.warn(error, 'Reading the registry failed')
      return undefined
    })
    if (found) {
      for (const scope of found.scopes) if (!scopes.includes(scope.name)) scopes.push(scope.name)
      await register(found.clients)
      resolve()
      return
    }
    logger.warn('Waiting for the organization module to publish its registry')
    await new Promise((done) => setTimeout(done, 5000))
  }
}
