export interface Token {
  key: string
  value: string
}

export const tokens = (query: string, fallback: string): Token[] =>
  query
    .split(/\s+/)
    .filter(Boolean)
    .map((token) => {
      const index = token.indexOf(':')
      return index > 0 ? { key: token.slice(0, index), value: token.slice(index + 1) } : { key: fallback, value: token }
    })
    .filter((token) => token.value)

export const drop = (query: string, key: string) =>
  query
    .split(/\s+/)
    .filter((item) => item && !item.startsWith(`${key}:`))
    .join(' ')

export const refine = (query: string, token: string) => [drop(query, token.slice(0, token.indexOf(':'))), token].filter(Boolean).join(' ')
