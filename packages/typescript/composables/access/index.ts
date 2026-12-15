import type { MaybeRefOrGetter } from 'vue'
import { toValue } from 'vue'

const ranks = { none: 0, read: 1, write: 2, admin: 3 }

export function useAccess(role: MaybeRefOrGetter<keyof typeof ranks>) {
  return { can: (need: keyof typeof ranks) => ranks[toValue(role)] >= ranks[need] }
}
