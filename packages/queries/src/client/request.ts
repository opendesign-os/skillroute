import type { ErrorDetail } from '@skillroute/models'
import type { Endpoint, Input, Key, Output } from '@skillroute/schemas'
import { ErrorModel } from '@skillroute/models'
import { api } from '@skillroute/schemas'

export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly title: string,
    readonly detail: string,
    readonly errors: ErrorDetail[] = [],
  ) {
    super(detail)
  }
}

export const invalid = (error: unknown): Record<string, string> =>
  error instanceof ApiError ? Object.fromEntries(error.errors.flatMap((item) => (item.location ? [[item.location, item.message]] : []))) : {}

const bases = { ingest: '', encoder: '/encoder' }

export function configure(options: Partial<typeof bases>) {
  Object.assign(bases, options)
}

const media = { json: 'application/json', zip: 'application/zip' }

type Args<K extends Key> = Input<K> extends void ? [] : [input: Input<K>]

function scalar(value: unknown) {
  return typeof value === 'string' || typeof value === 'number' || typeof value === 'boolean'
}

function prepare(endpoint: Endpoint, input: Record<string, unknown>) {
  const rest = { ...input }
  const path = endpoint.path.replace(/:(\w+)/g, (_, name: string) => {
    const value = rest[name]
    delete rest[name]
    return encodeURIComponent(String(value))
  })
  const url = bases[endpoint.service] + path
  if (endpoint.body === 'json') return { url, body: JSON.stringify(rest) }
  const query = new URLSearchParams(
    Object.entries(rest).flatMap(([name, value]) => (scalar(value) ? [[name, String(value)]] : [])),
  ).toString()
  return {
    url: query ? `${url}?${query}` : url,
    body: Object.values(rest).find((value): value is Blob => value instanceof Blob),
  }
}

function failure(response: Response, data: unknown) {
  const problem = ErrorModel.safeParse(data)
  if (!problem.success) {
    const text = response.statusText || `HTTP ${response.status}`
    return new ApiError(response.status, text, text)
  }
  const { title, detail, errors } = problem.data
  return new ApiError(response.status, title, detail, errors)
}

export async function request<K extends Key>(key: K, ...args: Args<K>): Promise<Output<K>> {
  const endpoint: Endpoint = api[key]
  const { url, body } = prepare(endpoint, (endpoint.input.parse(args[0]) ?? {}) as Record<string, unknown>)
  const response = await fetch(url, {
    method: endpoint.method,
    credentials: 'same-origin',
    headers: { Accept: 'application/json', ...(endpoint.body && { 'Content-Type': media[endpoint.body] }) },
    body,
  })
  const data: unknown = response.status === 204 ? undefined : await response.json().catch(() => undefined)
  if (!response.ok) throw failure(response, data)
  return endpoint.output.parse(data) as Output<K>
}
