import { logger } from '../logger'
import { prepare } from '../services'

export default defineNitroPlugin(() => {
  prepare().catch((error: unknown) => {
    logger.fatal(error, 'Registering the OAuth clients failed')
    process.exit(1)
  })
})
