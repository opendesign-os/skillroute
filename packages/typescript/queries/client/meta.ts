import type { QueryKey } from '@tanstack/vue-query'

export interface Message {
  key: string
  params?: Record<string, unknown>
}

export type MutationMeta = {
  invalidates?: QueryKey[]
  success?: Message | ((data: any, variables: any) => Message)
}

declare module '@tanstack/vue-query' {
  interface Register {
    mutationMeta: MutationMeta
  }
}
