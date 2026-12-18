import { oauthProviderAuthServerMetadata } from '@better-auth/oauth-provider'
import { ready } from '../../services'

export default defineEventHandler(async (event) => oauthProviderAuthServerMetadata(await ready)(toWebRequest(event)))
