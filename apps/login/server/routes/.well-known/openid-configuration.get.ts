import { oauthProviderOpenIdConfigMetadata } from '@better-auth/oauth-provider'
import { ready } from '../../services'

export default defineEventHandler(async (event) => oauthProviderOpenIdConfigMetadata(await ready)(toWebRequest(event)))
