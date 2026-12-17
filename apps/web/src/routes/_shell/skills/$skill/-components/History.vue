<script setup lang="ts">
import type * as models from '@skillroute/models'
import { columnHelper, DataTable, Enum, Notice, Panel, useDataTable } from '@skillroute/components'
import { useLabel } from '@skillroute/composables'
import { ingest } from '@skillroute/queries'
import { Button } from '@skillroute/shadcn'
import { useInfiniteQuery } from '@tanstack/vue-query'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { Problem } from '../../../../../components'
import { useDirectory } from '../../../../../composables'
import { useSkill } from './skill'

const props = defineProps<{ skill: string }>()

const { t, d } = useI18n()
const display = useLabel()
const { name } = useDirectory()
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
  column.accessor('created_at', { header: () => t('term.time'), cell: ({ getValue }) => d(new Date(getValue()), 'time'), meta: { muted: true } }),
  column.accessor('member_id', { header: () => t('skill.history.member'), cell: ({ getValue }) => name(getValue()) || '—' }),
  column.display({ id: 'principal', header: () => t('skill.history.principal'), cell: ({ row }) => principal(row.original), meta: { muted: true, from: '4xl' } }),
  column.accessor('action', { header: () => t('skill.history.action'), cell: ({ row }) => h('span', { class: 'flex items-center gap-1.5' }, [h('span', { class: 'font-mono text-xs' }, row.original.action), row.original.outcome === 'denied' ? h(Enum, { kind: 'outcome', value: 'denied' }) : null]) }),
  column.display({ id: 'object', header: () => t('skill.history.object'), cell: ({ row }) => target(row.original), meta: { class: 'font-mono text-xs', from: '3xl' } }),
  column.accessor('details', { header: () => t('skill.history.change'), cell: ({ getValue }) => h('span', { class: 'block max-w-80 truncate font-mono text-xs', title: change(getValue()) }, change(getValue())), meta: { muted: true }, enableSorting: false }),
])

const table = useDataTable({ columns, data: audits })
</script>

<template>
  <Panel :title="t('skill.tabs.history')" :description="t('skill.history.description')" flush>
    <DataTable :table="table" :loading="pages.isPending.value">
      <template #empty>
        <Problem v-if="pages.isError.value" :error="pages.error.value" @retry="pages.refetch()" />
        <Notice v-else :description="t('skill.history.empty')" class="border-0 bg-transparent p-4 shadow-none md:p-4" />
      </template>
    </DataTable>
    <template v-if="pages.hasNextPage.value" #footer>
      <Button variant="outline" size="sm" :disabled="pages.isFetchingNextPage.value" @click="pages.fetchNextPage()">
        {{ t('ui.load') }}
      </Button>
    </template>
  </Panel>
</template>
