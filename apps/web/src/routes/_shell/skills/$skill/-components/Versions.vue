<script setup lang="ts">
import type * as models from '@skillroute/models'
import { columnHelper, DataTable, Enum, Panel, useDataTable } from '@skillroute/components'
import { useTime } from '@skillroute/composables'
import { Link } from '@tanstack/vue-router'
import { h } from 'vue'
import { useI18n } from 'vue-i18n'
import { label } from '../../../../../utils'
import { useSkill } from './skill'

const props = defineProps<{ skill: string }>()

const { t } = useI18n()
const time = useTime()
const { path, versions, pointers } = useSkill(() => props.skill)

const origin = (source: models.ingest.Origin) => (source.kind === 'git' ? `${source.location?.repo}@${source.location?.ref} · ${source.revision?.slice(0, 7)}` : t('version.zip'))

const column = columnHelper<models.ingest.Version>()
const columns = column.columns([
  column.accessor('label', {
    header: () => t('term.version'),
    cell: ({ row }) =>
      h(Link, { to: '/skills/$skill/versions/$version', params: { skill: path.value, version: row.original.id }, class: 'font-mono font-medium hover:underline', title: row.original.id }, () => label(row.original)),
  }),
  column.accessor('state', { header: () => t('term.state'), cell: ({ getValue }) => h(Enum, { kind: 'state', value: getValue(), dot: true }) }),
  column.accessor('source', { header: () => t('term.source'), cell: ({ getValue }) => origin(getValue()), enableSorting: false, meta: { muted: true, class: 'font-mono text-xs', from: '4xl' } }),
  column.accessor('created_by', { header: () => t('term.author'), meta: { muted: true, class: 'max-w-40 truncate', from: '3xl' } }),
  column.accessor('created_at', { header: () => t('term.created'), cell: ({ getValue }) => time(getValue()), meta: { muted: true } }),
  column.display({
    id: 'channels',
    header: () => t('term.channels'),
    cell: ({ row }) =>
      h('span', { class: 'flex gap-1' }, pointers.value.filter((pointer) => pointer.version === row.original.id).map((pointer) => h(Enum, { kind: 'channel', value: pointer.name }))),
  }),
])

const table = useDataTable({ columns, data: versions })
</script>

<template>
  <Panel :title="t('skill.tabs.versions')" :description="t('skill.hidden')" flush>
    <DataTable :table="table" />
  </Panel>
</template>
