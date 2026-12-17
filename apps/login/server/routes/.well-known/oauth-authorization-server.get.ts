import { oauthProviderAuthServerMetadata } from '@better-auth/oauth-provider'
import { auth, ready } from '../../services'

const metadata = oauthProviderAuthServerMetadata(auth)

export default defineEventHandler(async (event) => {
  await ready
  return metadata(toWebRequest(event))
})
