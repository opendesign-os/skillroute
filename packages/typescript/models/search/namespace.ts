import { z } from 'zod'

export const NamespaceTab = z.enum(['bindings', 'denies', 'review'])
export type NamespaceTab = z.infer<typeof NamespaceTab>

export const NamespaceSearch = z.object({
  tab: NamespaceTab.default('bindings').catch('bindings'),
})
