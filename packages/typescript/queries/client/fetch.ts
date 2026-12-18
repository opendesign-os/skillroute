import type { ApiError } from './error'

type Provider = () => Promise<HeadersInit> | HeadersInit

let provider: Provider = () => ({})

export function headers(next: Provider) {
  provider = next
}

export async function send<T>(url: string, init: RequestInit = {}): Promise<T> {
  const merged = new Headers(await provider())
  new Headers(init.headers).forEach((value, key) => merged.set(key, value))
  if (!merged.has('Accept')) merged.set('Accept', 'application/json')
  const response = await fetch(url, { ...init, headers: merged })
  if (!response.ok) {
    const error: ApiError = new Error(response.statusText || String(response.status))
    error.status = response.status
    const body = await response.text()
    try {
      error.info = body ? JSON.parse(body) : undefined
    }
    catch {
      error.info = undefined
    }
    throw error
  }
  if ([204, 205, 304].includes(response.status)) return undefined as T
  const json = (merged.get('Accept') ?? '').includes('json') && (response.headers.get('Content-Type') ?? '').includes('json')
  return (json ? await response.json() : await response.blob()) as T
}
