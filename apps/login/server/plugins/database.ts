import { logger } from '../logger'
import { connect } from '../repositories'

export default defineNitroPlugin(() => {
  connect().catch((error: unknown) => {
    logger.fatal(error, 'Database connection failed')
    process.exit(1)
  })
})
