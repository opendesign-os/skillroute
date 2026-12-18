import type { Bar } from '@skillroute/components'
import type * as models from '@skillroute/models'
import { useLabel } from '@skillroute/composables'
import { ingest, router } from '@skillroute/queries'
import { useQuery } from '@tanstack/vue-query'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { short } from '../utils'

export type Diagnosis = { uri: string; recommended: number; adoption: number } & (
  | { symptom: 'silent'; candidates: number }
  | { symptom: 'short'; length: number; trigger: boolean }
  | { symptom: 'rivals'; other: string; together: number }
  | { symptom: 'duplicates'; other: string; similarity: number }
)

export const shortest = 40

export function useSkills() {
  return useQuery({
    queryKey: ['skills', 'all'],
    staleTime: 60_000,
    queryFn: async () => {
      const all: models.ingest.Listing[] = []
      for (let after = ''; ;) {
        const page = await ingest.listSkills({ after: after || undefined, limit: 100 })
        all.push(...page.skills)
        if (!page.next) return all
        after = page.next
      }
    },
  })
}

export function useNamespaces() {
  const skills = useSkills()
  return computed(() => {
    const paths = new Set<string>()
    for (const skill of skills.data.value ?? []) {
      const parts = short(skill.uri).split('/').slice(0, -1)
      parts.forEach((_part, index) => paths.add(parts.slice(0, index + 1).join('/')))
    }
    return [...paths].sort()
  })
}

export function useDomains() {
  const { n } = useI18n()
  const display = useLabel()
  return (domains: string[]): Bar[] => {
    const tally = new Map<string, number>()
    for (const domain of domains) tally.set(domain || 'other', (tally.get(domain || 'other') ?? 0) + 1)
    const ranked = [...tally].filter(([key]) => key !== 'other').sort((first, second) => second[1] - first[1])
    const rest = ranked.slice(5).reduce((sum, [, value]) => sum + value, tally.get('other') ?? 0)
    return [...ranked.slice(0, 5), ...(rest ? [['other', rest] as const] : [])].map(([key, value]) => ({ label: display('domain', key), value, detail: n(value, 'integer') }))
  }
}

export function useCatalog() {
  const skills = useSkills()
  const stats = router.useGetStats(undefined, { query: { staleTime: 5 * 60_000 } })
  const tallies = computed(() => new Map((stats.data.value?.skills ?? []).map((item) => [item.uri, item])))
  const usage = (uri: string) => {
    const item = tallies.value.get(uri)
    return { candidates: item?.candidates ?? 0, recommended: item?.recommended ?? 0, adoption: item?.recommended ? item.adopted / item.recommended : 0 }
  }
  const find = (uri: string) => skills.data.value?.find((skill) => short(skill.uri) === short(uri))
  const pairs = computed<models.router.Pair[]>(() => stats.data.value?.pairs ?? [])
  const diagnoses = computed<Diagnosis[]>(() => {
    const out: Diagnosis[] = []
    for (const skill of skills.data.value ?? []) {
      if (skill.status !== 'active' || !skill.stable) continue
      const { candidates, recommended, adoption } = usage(skill.uri)
      if (recommended === 0) out.push({ symptom: 'silent', uri: skill.uri, candidates, recommended, adoption })
      const length = [...skill.description].length
      if (length < shortest || !skill.trigger) out.push({ symptom: 'short', uri: skill.uri, length, trigger: skill.trigger, recommended, adoption })
    }
    for (const pair of pairs.value) {
      const { recommended, adoption } = usage(pair.source)
      if (pair.kind === 'rival') out.push({ symptom: 'rivals', uri: pair.source, other: pair.target, together: pair.weight, recommended, adoption })
      if (pair.kind === 'duplicate') out.push({ symptom: 'duplicates', uri: pair.source, other: pair.target, similarity: pair.weight, recommended, adoption })
    }
    return out
  })
  return { skills, stats, pairs, usage, find, diagnoses }
}
