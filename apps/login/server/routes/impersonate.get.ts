import { auth, ready } from '../services'

export default defineEventHandler(async (event) => {
  await ready
  const target = getRequestURL(event)
  target.pathname = '/auth/api/impersonate'
  return auth.handler(new Request(target, { headers: getRequestHeaders(event) as HeadersInit }))
})
