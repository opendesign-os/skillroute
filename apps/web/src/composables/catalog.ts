import type { Listing } from '@skillroute/models/ingest'
import type { Pair } from '@skillroute/models/router'
import { listSkills } from '@skillroute/queries/ingest'
import { useGetStats } from '@skillroute/queries/router'
import { useQuery } from '@tanstack/vue-query'
import { computed } from 'vue'
import { short } from '../utils'
import { useViewer } from './viewer'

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
      const all: Listing[] = []
      for (let after = ''; ;) {
        const page = await listSkills({ after, limit: 100 })
        all.push(...page.skills)
        if (!page.next) return all
        after = page.next
      }
    },
  })
}

export function useCatalog() {
  const skills = useSkills()
  const stats = useGetStats(undefined, { query: { staleTime: 5 * 60_000 } })
  const { owned, platform } = useViewer()
  const usage = computed(() => new Map((stats.data.value?.skills ?? []).map((item) => [item.uri, item])))
  const usageOf = (uri: string) => {
    const item = usage.value.get(uri)
    return { candidates: item?.candidates ?? 0, recommended: item?.recommended ?? 0, adoption: item?.recommended ? item.loaded / item.recommended : 0 }
  }
  const find = (uri: string) => skills.data.value?.find((skill) => short(skill.uri) === short(uri))
  const writable = (uri: string) => platform.value || owned.value.some((item) => short(uri).startsWith(`${item.prefix}/`))
  const pairs = computed<Pair[]>(() => stats.data.value?.pairs ?? [])
  const diagnoses = computed<Diagnosis[]>(() => {
    const out: Diagnosis[] = []
    for (const skill of skills.data.value ?? []) {
      if (skill.status !== 'active' || !skill.stable || !writable(skill.uri)) continue
      const { candidates, recommended, adoption } = usageOf(skill.uri)
      if (recommended === 0) out.push({ symptom: 'silent', uri: skill.uri, candidates, recommended, adoption })
      const length = [...skill.description].length
      if (length < shortest || !skill.trigger) out.push({ symptom: 'short', uri: skill.uri, length, trigger: skill.trigger, recommended, adoption })
    }
    for (const pair of pairs.value) {
      if (!writable(pair.source) && !writable(pair.target)) continue
      const { recommended, adoption } = usageOf(pair.source)
      if (pair.kind === 'rival') out.push({ symptom: 'rivals', uri: pair.source, other: pair.target, together: pair.weight, recommended, adoption })
      if (pair.kind === 'duplicate') out.push({ symptom: 'duplicates', uri: pair.source, other: pair.target, similarity: pair.weight, recommended, adoption })
    }
    return out
  })
  const covered = computed(() => (skills.data.value ?? []).filter((skill) => usageOf(skill.uri).recommended > 0).length)
  return { skills, stats, pairs, usageOf, find, diagnoses, covered }
}
