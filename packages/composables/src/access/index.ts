import type { Role } from '@skillroute/models'
import type { MaybeRefOrGetter } from 'vue'
import { toValue } from 'vue'

const ranks: Record<Role | 'none', number> = { none: 0, read: 1, write: 2, admin: 3 }

export function useAccess(role: MaybeRefOrGetter<Role | 'none'>) {
  return { can: (need: Role) => ranks[toValue(role)] >= ranks[need] }
}
