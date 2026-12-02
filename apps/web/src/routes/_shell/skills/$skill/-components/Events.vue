<script setup lang="ts">
import type { Event } from '@skillroute/models/ingest'
import { columnHelper, DataTable, Panel, Person, Tag } from '@skillroute/components'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { actions, eventsOf } from '../../../../../utils'
import { useSkill } from './skill'

const props = defineProps<{ skill: string }>()

const { t, d } = useI18n()
const { label } = useSkill(() => props.skill)

const events = computed(() => eventsOf(props.skill))

const text = (value: unknown): string => {
  if (Array.isArray(value)) return value.map(text).join(', ')
  if (typeof value === 'object' && value !== null) return JSON.stringify(value)
  return typeof value === 'string' && value.startsWith('sha256:') ? label(value) : String(value)
}

const column = columnHelper<Event>()
const columns = column.columns([
  column.accessor('at', { header: () => t('term.time'), cell: ({ getValue }) => d(new Date(getValue()), 'time'), meta: { muted: true } }),
  column.accessor('actor', { header: () => t('term.actor'), cell: ({ getValue }) => h(Person, { name: getValue() }) }),
  column.accessor('action', { header: () => t('term.action'), cell: ({ getValue }) => h(Tag, { tone: actions[getValue()] ?? 'gray' }, () => t(`action.${getValue()}`)) }),
  column.accessor('version', { header: () => t('term.version'), cell: ({ row }) => (row.original.version ? label(row.original.version) : '—'), meta: { mono: true } }),
  column.accessor('detail', {
    header: () => t('term.detail'),
    cell: ({ getValue }) =>
      Object.entries(getValue() ?? {})
        .filter(([, value]) => value !== undefined && value !== '')
        .map(([key, value]) => `${key}: ${text(value)}`)
        .join(' · '),
    meta: { muted: true },
  }),
])
</script>

<template>
  <Panel :title="t('skill.tabs.events')" flush>
    <DataTable :columns="columns" :data="events" />
  </Panel>
</template>
