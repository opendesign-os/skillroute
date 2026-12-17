import { auth, ready } from '../services'

export default defineEventHandler(async (event) => {
  await ready
  return auth.handler(toWebRequest(event))
})
