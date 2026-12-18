<script setup lang="ts">
import type * as models from '@skillroute/models'
import { columnHelper, DataTable, Enum, Panel, Person, useDataTable } from '@skillroute/components'
import { useTime } from '@skillroute/composables'
import { Badge } from '@skillroute/shadcn'
import { Link } from '@tanstack/vue-router'
import { h } from 'vue'
import { useI18n } from 'vue-i18n'
import { Entity } from '../../../../../components'
import { useDirectory } from '../../../../../composables'
import { label } from '../../../../../utils'
import { useSkill } from './skill'

const props = defineProps<{ skill: string }>()

const { t } = useI18n()
const time = useTime()
const { name } = useDirectory()
const { path, versions, pointers } = useSkill(() => props.skill)

const origin = (source: models.ingest.Origin) => (source.kind === 'git' ? `${source.location?.repo}@${source.location?.ref} · ${source.revision?.slice(0, 7)}` : t('version.zip'))

const column = columnHelper<models.ingest.Version>()
const columns = column.columns([
  column.accessor('label', {
    header: () => t('term.version'),
    cell: ({ row }) =>
      h(Link, { to: '/skills/$skill/versions/$version', params: { skill: path.value, version: row.original.id }, class: 'group flex max-w-80 min-w-0 outline-none focus-visible:underline', title: row.original.id }, () =>
        h(Entity, { name: label(row.original), detail: origin(row.original.source) })),
  }),
  column.accessor('state', { header: () => t('term.state'), cell: ({ getValue }) => h(Enum, { kind: 'state', value: getValue(), dot: true }) }),
  column.accessor('created_by', { header: () => t('term.author'), cell: ({ getValue }) => (getValue().includes(':') ? h('span', { class: 'text-muted-foreground' }, getValue()) : h(Person, { name: name(getValue()), class: 'max-w-48' })), meta: { from: '3xl' } }),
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
    <template #badges>
      <Badge v-if="versions.length" variant="count">{{ t('skill.count.versions', { n: versions.length }, versions.length) }}</Badge>
    </template>
    <DataTable :table="table" />
  </Panel>
</template>
