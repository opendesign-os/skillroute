import { oauthProviderOpenIdConfigMetadata } from '@better-auth/oauth-provider'
import { auth, ready } from '../../services'

const metadata = oauthProviderOpenIdConfigMetadata(auth)

export default defineEventHandler(async (event) => {
  await ready
  return metadata(toWebRequest(event))
})
