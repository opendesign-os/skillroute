import { ready } from '../services'

export default defineEventHandler(async (event) => {
  const auth = await ready
  return auth.handler(toWebRequest(event))
})
