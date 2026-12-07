import type { Event } from '@skillroute/models/ingest'
import { listEvents, useListEvents } from '@skillroute/queries/ingest'
import { useQuery } from '@tanstack/vue-query'

const day = 86400000

export const useRecent = () => useListEvents({ limit: 20 }, { query: { staleTime: 30_000 } })

export function useFeed(days: number) {
  return useQuery({
    queryKey: ['events', 'days', days],
    staleTime: 60_000,
    queryFn: async () => {
      const since = Date.now() - days * day
      const all: Event[] = []
      for (let after: number | undefined; ;) {
        const page = await listEvents({ after, limit: 500 })
        all.push(...page.events.filter((event) => Date.parse(event.at) >= since))
        const last = page.events.at(-1)
        if (!page.next || !last || Date.parse(last.at) < since) return all
        after = page.next
      }
    },
  })
}
