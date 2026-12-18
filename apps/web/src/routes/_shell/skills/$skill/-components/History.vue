<script setup lang="ts">
import type * as models from '@skillroute/models'
import { columnHelper, DataTable, Enum, Notice, Panel, Person, useDataTable } from '@skillroute/components'
import { useLabel, useTime } from '@skillroute/composables'
import { ingest } from '@skillroute/queries'
import { Badge } from '@skillroute/shadcn'
import { useInfiniteQuery } from '@tanstack/vue-query'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { Problem } from '../../../../../components'
import { useDirectory } from '../../../../../composables'
import { useSkill } from './skill'

const props = defineProps<{ skill: string }>()

const { t, d } = useI18n()
const display = useLabel()
const time = useTime()
const { name, person } = useDirectory()
const { key, caption } = useSkill(() => props.skill)

const pages = useInfiniteQuery({
  queryKey: ['skills', key, 'audits'],
  initialPageParam: 0,
  queryFn: ({ pageParam }) => ingest.listSkillAudits(key.value, { after: pageParam || undefined, limit: 50 }),
  getNextPageParam: (page) => page.next || undefined,
})
const audits = computed(() => pages.data.value?.pages.flatMap((page) => page.audits) ?? [])

const principal = (audit: models.ingest.Audit) => (audit.principal_type === 'member' ? name(audit.principal_id) : `${display('principal', audit.principal_type)} ${audit.principal_id ?? ''}`.trim())
const change = (value: unknown) => {
  const found = (value ?? {}) as { before?: unknown; after?: unknown }
  const text = (part: unknown) => (part === undefined || part === null ? '—' : typeof part === 'object' ? JSON.stringify(part) : String(part))
  return found.before === undefined && found.after === undefined ? text(value) : `${text(found.before)} → ${text(found.after)}`
}
const target = (audit: models.ingest.Audit) => (audit.object_type === 'version' && audit.object_id ? caption(audit.object_id) : (audit.object_id ?? ''))

const column = columnHelper<models.ingest.Audit>()
const columns = column.columns([
  column.accessor('created_at', { header: () => t('term.time'), cell: ({ getValue }) => h('span', { class: 'whitespace-nowrap', title: d(new Date(getValue()), 'time') }, time(getValue())), meta: { muted: true } }),
  column.accessor('member_id', {
    header: () => t('skill.history.member'),
    cell: ({ getValue }) => (getValue() ? h(Person, { name: name(getValue()), detail: person(getValue())?.email, class: 'max-w-56' }) : h('span', { class: 'text-muted-foreground' }, '—')),
  }),
  column.display({ id: 'principal', header: () => t('skill.history.principal'), cell: ({ row }) => principal(row.original), meta: { muted: true, from: '4xl' } }),
  column.accessor('action', {
    header: () => t('skill.history.action'),
    cell: ({ row }) =>
      h('span', { class: 'flex items-center gap-1.5' }, [
        h('span', { title: row.original.action }, display(['action', 'permission'], row.original.action)),
        row.original.outcome === 'denied' ? h(Enum, { kind: 'outcome', value: 'denied' }) : null,
      ]),
  }),
  column.display({
    id: 'object',
    header: () => t('skill.history.object'),
    cell: ({ row }) =>
      h('span', { class: 'flex min-w-0 items-center gap-1.5' }, [
        row.original.object_type ? h('span', { class: 'text-muted-foreground' }, display('object', row.original.object_type)) : null,
        h('span', { class: 'truncate font-mono text-xs', title: row.original.object_id ?? undefined }, target(row.original)),
      ]),
    meta: { from: '3xl' },
  }),
  column.accessor('details', { header: () => t('skill.history.change'), cell: ({ getValue }) => h('span', { class: 'block max-w-80 truncate font-mono text-xs', title: change(getValue()) }, change(getValue())), meta: { muted: true }, enableSorting: false }),
])

const table = useDataTable({ columns, data: audits })
</script>

<template>
  <Panel :title="t('skill.tabs.history')" :description="t('skill.history.description')" flush>
    <template #badges>
      <Badge v-if="audits.length" variant="count">{{ t('skill.count.history', { n: audits.length }, audits.length) }}</Badge>
    </template>
    <DataTable :table="table" :loading="pages.isPending.value" :more="pages.hasNextPage.value ? pages.fetchNextPage : undefined">
      <template #empty>
        <Problem v-if="pages.isError.value" :error="pages.error.value" @retry="pages.refetch()" />
        <Notice v-else :description="t('skill.history.empty')" />
      </template>
    </DataTable>
  </Panel>
</template>
