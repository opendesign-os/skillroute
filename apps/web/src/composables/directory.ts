import type * as models from '@skillroute/models'
import type { MaybeRefOrGetter } from 'vue'
import { useLabel } from '@skillroute/composables'
import { ingest } from '@skillroute/queries'
import { useQueries, useQuery } from '@tanstack/vue-query'
import { computed, toValue } from 'vue'
import { paginate } from '../utils'
import { useMe } from './me'

export function useDirectory(extra: MaybeRefOrGetter<Array<string | null | undefined>> = []) {
  const { held, member } = useMe()
  const display = useLabel()
  const members = useQuery({
    queryKey: ['members', 'all'],
    staleTime: 5 * 60_000,
    enabled: () => held('iam.members.read'),
    queryFn: () => paginate('members', (after?: string) => ingest.listMembers({ after, limit: 100 })),
  })
  const groups = ingest.useListGroups(undefined, { query: { staleTime: 5 * 60_000, enabled: () => held('iam.groups.read') } })
  const index = (list: models.ingest.Member[]) => list.flatMap((item) => [[item.id, item] as const, ...(item.account_id ? [[item.account_id, item] as const] : [])])
  const known = computed(() => new Map(index(members.data.value ?? [])))
  const missing = computed(() => [...new Set(toValue(extra))].filter((id): id is string => Boolean(id) && !known.value.has(id!)))
  const found = useQueries({ queries: computed(() => missing.value.map((id) => ({ queryKey: ingest.getGetMemberQueryKey(id), queryFn: () => ingest.getMember(id), staleTime: 5 * 60_000, retry: false }))) })
  const people = computed(() => new Map([...known.value, ...index(found.value.flatMap((query) => (query.data ? [query.data] : [])))]))
  const teams = computed(() => new Map((groups.data.value?.groups ?? []).map((item) => [String(item.id), item])))
  const person = (id: string | null | undefined) => (id ? people.value.get(id) : undefined)
  const name = (id: string | null | undefined) => {
    const found = person(id) ?? (id && (member.value?.id === id || member.value?.account_id === id) ? member.value : undefined)
    return found ? found.account?.name || found.email : (id ?? '')
  }
  const team = (id: string | number) => teams.value.get(String(id))?.name ?? String(id)
  const principal = (type: string, id?: string | null) => {
    if (type === 'member') return name(id)
    if (type === 'group' && id) return team(id)
    return id ? `${display('principal', type)} #${id}` : display('principal', type)
  }
  const resolve = (value: string) => {
    const lowered = value.toLowerCase()
    return (members.data.value ?? []).find((item) => item.id === value || item.email === lowered || item.account?.username === value)?.id ?? value
  }
  return { members, groups, person, name, team, principal, resolve }
}
