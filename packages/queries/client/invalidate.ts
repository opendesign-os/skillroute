import type { MutationFunctionContext, QueryKey } from '@tanstack/vue-query'

export const invalidate =
  (...keys: QueryKey[]) =>
  (_data: unknown, _input: unknown, _result: unknown, { client }: MutationFunctionContext) =>
    Promise.all(keys.map((queryKey) => client.invalidateQueries({ queryKey })))
