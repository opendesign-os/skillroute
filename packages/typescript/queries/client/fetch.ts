import type { ApiError } from './error'

type Provider = () => Promise<string | undefined> | string | undefined

let provider: Provider = () => undefined

export function authorize(next: Provider) {
  provider = next
}

export async function request<T>(url: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers)
  const token = await provider()
  if (token) headers.set('Authorization', `Bearer ${token}`)
  if (!headers.has('Accept')) headers.set('Accept', 'application/json')
  const response = await fetch(url, { ...init, headers })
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
  const json = (response.headers.get('Content-Type') ?? '').includes('json')
  return (json ? await response.json() : await response.blob()) as T
}
