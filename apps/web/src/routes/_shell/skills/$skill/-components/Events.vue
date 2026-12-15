<script setup lang="ts">
import type { Event } from '@skillroute/models/ingest'
import { columnHelper, DataTable, Panel, Person } from '@skillroute/components'
import { Badge } from '@skillroute/shadcn/components/badge'
import { listSkillEvents } from '@skillroute/queries/ingest'
import { useQuery } from '@tanstack/vue-query'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { useEmpty } from '../../../../../composables'
import { actions, versionOf } from '../../../../../utils'
import { useSkill } from './skill'

const props = defineProps<{ skill: string }>()

const { t, d } = useI18n()
const empty = useEmpty()
const { key, label } = useSkill(() => props.skill)

const query = useQuery({
  queryKey: ['skills', key, 'events', 'all'],
  queryFn: async () => {
    const all: Event[] = []
    for (let after: number | undefined; ;) {
      const page = await listSkillEvents(key.value, { after, limit: 500 })
      all.push(...page.events)
      if (!page.next) return all
      after = page.next
    }
  },
})
const events = computed(() => query.data.value ?? [])

const text = (value: unknown): string => {
  if (Array.isArray(value)) return value.map(text).join(', ')
  if (typeof value === 'object' && value !== null) return JSON.stringify(value)
  return typeof value === 'string' && value.startsWith('sha256:') ? label(value) : String(value)
}

const column = columnHelper<Event>()
const columns = column.columns([
  column.accessor('at', { header: () => t('term.time'), cell: ({ getValue }) => d(new Date(getValue()), 'time'), meta: { muted: true } }),
  column.accessor('actor', { header: () => t('term.actor'), cell: ({ getValue }) => h(Person, { name: getValue() }) }),
  column.accessor('action', { header: () => t('term.action'), cell: ({ getValue }) => h(Badge, { variant: actions[getValue()] ?? 'gray' }, () => t(`action.${getValue()}`)) }),
  column.accessor('version', { header: () => t('term.version'), cell: ({ row }) => (row.original.version ? versionOf({ id: row.original.version, label: row.original.label }) : '—'), meta: { class: 'font-mono text-xs' } }),
  column.accessor('detail', {
    header: () => t('term.detail'),
    cell: ({ getValue }) =>
      Object.entries(getValue() ?? {})
        .filter(([, value]) => value !== undefined && value !== '')
        .map(([name, value]) => `${name}: ${text(value)}`)
        .join(' · '),
    meta: { muted: true },
  }),
])
</script>

<template>
  <Panel :title="t('skill.tabs.events')" flush>
    <DataTable :columns="columns" :data="events">
      <template #empty>
        {{ empty(query) }}
      </template>
    </DataTable>
  </Panel>
</template>
