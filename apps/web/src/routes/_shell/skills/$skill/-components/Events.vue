<script setup lang="ts">
import type { Event } from '@skillroute/models'
import { columnHelper, DataTable, Panel, Person, Tag } from '@skillroute/components'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { actions } from '../../../../../display'
import { eventsOf } from '../../../../../samples'

const props = defineProps<{ skill: string }>()

const { t, d } = useI18n()

const events = computed(() => eventsOf(props.skill))

const column = columnHelper<Event>()
const columns = column.columns([
  column.accessor('at', { header: () => t('term.time'), cell: ({ getValue }) => d(new Date(getValue()), 'time'), meta: { muted: true } }),
  column.accessor('actor', { header: () => t('term.actor'), cell: ({ getValue }) => h(Person, { name: getValue() }) }),
  column.accessor('action', { header: () => t('term.action'), cell: ({ getValue }) => h(Tag, { tone: actions[getValue()] ?? 'gray' }, () => t(`action.${getValue()}`)) }),
  column.accessor('version', { header: () => t('term.version'), cell: ({ getValue }) => getValue() || '—', meta: { mono: true } }),
  column.accessor('detail', {
    header: () => t('term.detail'),
    cell: ({ getValue }) =>
      Object.entries(getValue() ?? {})
        .filter(([, value]) => value !== undefined && value !== '')
        .map(([key, value]) => `${key}: ${String(value)}`)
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
