<script setup lang="ts">
import type { Version } from '@skillroute/models/ingest'
import { columnHelper, DataTable, Enum, Panel, Person, useDataTable } from '@skillroute/components'
import { useTime } from '@skillroute/composables'
import { Link } from '@tanstack/vue-router'
import { h } from 'vue'
import { useI18n } from 'vue-i18n'
import { versionOf } from '../../../../../utils'
import { useSkill } from './skill'

const props = defineProps<{ skill: string }>()

const { t } = useI18n()
const time = useTime()
const { path, versions, pointers } = useSkill(() => props.skill)

const column = columnHelper<Version>()
const columns = column.columns([
  column.accessor('label', {
    header: () => t('term.version'),
    cell: ({ row }) =>
      h(
        Link,
        { to: '/skills/$skill/versions/$version', params: { skill: path.value, version: row.original.id }, class: 'font-mono font-medium hover:underline', title: row.original.id },
        () => versionOf(row.original),
      ),
  }),
  column.accessor('state', { header: () => t('term.status'), cell: ({ getValue }) => h(Enum, { kind: 'state', value: getValue(), dot: true }) }),
  column.accessor('source', {
    header: () => t('term.source'),
    cell: ({ getValue }) => (getValue().kind === 'git' ? `${getValue().location?.repo}@${getValue().location?.ref} · ${getValue().revision}` : t('version.zip')),
    meta: { muted: true, class: 'font-mono text-xs' },
  }),
  column.accessor('created_by', { header: () => t('term.author'), cell: ({ getValue }) => h(Person, { name: getValue() }) }),
  column.accessor('created_at', { header: () => t('term.created'), cell: ({ getValue }) => time(getValue()), meta: { muted: true } }),
  column.display({
    id: 'channels',
    header: () => t('term.channels'),
    cell: ({ row }) =>
      h(
        'span',
        { class: 'flex gap-1' },
        pointers.value.filter((pointer) => pointer.version === row.original.id).map((pointer) => h(Enum, { kind: 'channel', value: pointer.name })),
      ),
  }),
])

const table = useDataTable({ columns, data: versions })
</script>

<template>
  <Panel :title="t('skill.tabs.versions')" :description="t('skill.hidden')" flush>
    <DataTable :table="table" />
  </Panel>
</template>
