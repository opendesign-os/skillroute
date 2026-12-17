import type * as models from '@skillroute/models'
import { ingest, router } from '@skillroute/queries'
import { useQuery } from '@tanstack/vue-query'
import { computed } from 'vue'
import { short } from '../utils'

export type Diagnosis = { uri: string; recommended: number; adoption: number } & (
  | { symptom: 'silent'; candidates: number }
  | { symptom: 'short'; length: number; trigger: boolean }
  | { symptom: 'rivals'; other: string; together: number }
  | { symptom: 'duplicates'; other: string; similarity: number }
)

const shortest = 40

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
