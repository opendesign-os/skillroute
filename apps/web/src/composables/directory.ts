import type * as models from '@skillroute/models'
import { ingest } from '@skillroute/queries'
import { useQuery } from '@tanstack/vue-query'
import { computed } from 'vue'
import { useMe } from './me'

export function useDirectory() {
  const { held } = useMe()
  const members = useQuery({
    queryKey: ['members', 'all'],
    staleTime: 5 * 60_000,
    enabled: () => held('iam.members.read'),
    queryFn: async () => {
      const all: models.ingest.Member[] = []
      for (let after = ''; ;) {
        const page = await ingest.listMembers({ after: after || undefined, limit: 100 })
        all.push(...page.members)
        if (!page.next) return all
        after = page.next
      }
    },
  })
  const groups = ingest.useListGroups(undefined, { query: { staleTime: 5 * 60_000, enabled: () => held('iam.groups.read') } })
  const people = computed(() => new Map((members.data.value ?? []).flatMap((item) => [[item.id, item] as const, ...(item.account_id ? [[item.account_id, item] as const] : [])])))
  const teams = computed(() => new Map((groups.data.value?.groups ?? []).map((item) => [String(item.id), item])))
  const person = (id: string | null | undefined) => (id ? people.value.get(id) : undefined)
  const name = (id: string | null | undefined) => {
    const found = person(id)
    return found ? found.account?.name || found.email : (id ?? '')
  }
  const team = (id: string | number) => teams.value.get(String(id))?.name ?? String(id)
  return { members, groups, person, name, team }
}
