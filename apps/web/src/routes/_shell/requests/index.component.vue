<script setup lang="ts">
import type { Series, Tile } from '@skillroute/components'
import { CalendarClock, Inbox, Send, Shapes } from '@lucide/vue'
import { Board, Chart, columnHelper, DataTable, Donut, Entity, Enum, Notice, Page, Panel, Segments, Strip, useDataTable } from '@skillroute/components'
import { day, useLabel, useOptions, useTime } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { ingest } from '@skillroute/queries'
import { Badge, Button, Skeleton } from '@skillroute/shadcn'
import { useQuery } from '@tanstack/vue-query'
import { linkOptions } from '@tanstack/vue-router'
import { computed, h, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Confirm, Expiry, Problem } from '../../../components'
import { useDirectory, useMe, useSearchParams } from '../../../composables'
import { daily, paginate } from '../../../utils'
import { Decide, useRequestText } from './-components'

type Request = models.ingest.Request
type Status = Request['status']

const { search, update } = useSearchParams('/_shell/requests/')

const { t, n, d } = useI18n()
const display = useLabel()
const time = useTime()
const { name, person } = useDirectory()
const { member, impersonating } = useMe()
const { object, content } = useRequestText()
const tabs = useOptions('requests.tabs', models.RequestsTab.options)

const registry = ingest.useGetRegistry({ query: { staleTime: Infinity } })
const pending = useQuery({
  queryKey: ['requests', 'all', 'pending'],
  queryFn: () => paginate('requests', (after?: number) => ingest.listRequests({ status: 'pending', after, limit: 100 })),
})
const own = useQuery({
  queryKey: computed(() => ['requests', 'all', member.value?.id]),
  enabled: () => Boolean(member.value),
  queryFn: () => paginate('requests', (after?: number) => ingest.listRequests({ member_id: member.value?.id, after, limit: 100 })),
})
const decisions = computed(() => (pending.data.value ?? []).filter((item) => item.member_id !== member.value?.id))
const mine = computed(() => own.data.value ?? [])
const query = computed(() => (search.value.tab === 'decide' ? pending : own))

const segments = computed(() => tabs.value.map((tab) => ({ ...tab, count: tab.value === 'decide' ? decisions.value.length : mine.value.filter((item) => item.status === 'pending').length })))

const waited = (value: string) => Math.max(0, Math.floor((Date.now() - Date.parse(value)) / day))
const days = (value: string) => Math.max(0, Math.ceil((Date.parse(value) - Date.now()) / day))
const kind = (type: string) => display('request', type)

const bands = [['day', 0, 1], ['days', 1, 3], ['older', 3, Infinity]] as const
const tiles = computed<Tile[]>(() => {
  const oldest = Math.max(0, ...decisions.value.map((item) => waited(item.created_at)))
  const soon = decisions.value.filter((item) => days(item.expires_at) <= 2)
  const types = (registry.data.value?.requests ?? []).map((item) => item.name)
  const ages = decisions.value.map((item) => (Date.now() - Date.parse(item.created_at)) / day)
  const statuses = ['pending', 'approved'] as const
  return [
    {
      label: t('requests.metrics.decide'),
      icon: Inbox,
      value: n(decisions.value.length, 'integer'),
      detail: t('requests.metrics.decideNote', { n: oldest }, oldest),
      link: linkOptions({ to: '/requests', search: { tab: 'decide' } }),
      mark: 'columns',
      parts: bands.map(([band, low, high]) => ({ label: t(`requests.metrics.ages.${band}`), value: ages.filter((value) => value >= low && value < high).length })),
    },
    {
      label: t('requests.metrics.mine'),
      icon: Send,
      value: n(mine.value.length, 'integer'),
      detail: t('requests.metrics.mineNote', { n: n(mine.value.filter((item) => item.status === 'pending').length, 'integer') }),
      link: linkOptions({ to: '/requests', search: { tab: 'mine' } }),
      parts: [
        ...statuses.map((status) => ({ label: t(`status.${status}`), value: mine.value.filter((item) => item.status === status).length })),
        { label: t('requests.metrics.rest'), value: mine.value.filter((item) => !(statuses as readonly string[]).includes(item.status)).length },
      ],
    },
    {
      label: t('requests.metrics.expiring'),
      icon: CalendarClock,
      value: n(soon.length, 'integer'),
      detail: t('requests.metrics.expiringNote'),
      link: linkOptions({ to: '/requests', search: { tab: 'decide' } }),
      parts: types.map((type) => ({ label: kind(type), value: soon.filter((item) => item.type === type).length })),
    },
  ]
})

const rows = computed(() => (search.value.tab === 'decide' ? decisions.value : mine.value))

const span = 30
const groups: Array<{ key: string; statuses: Status[]; color: string }> = [
  { key: 'pending', statuses: ['pending'], color: 'var(--chart-4)' },
  { key: 'approved', statuses: ['approved'], color: 'var(--good)' },
  { key: 'rejected', statuses: ['rejected'], color: 'var(--bad)' },
  { key: 'rest', statuses: ['cancelled', 'expired'], color: 'var(--chart-muted)' },
]
const history = computed(() => daily(rows.value, (item) => item.created_at, span))
const labels = computed(() => history.value.dates.map((date) => d(date, 'day')))
const series = computed<Series[]>(() =>
  groups
    .map((group) => ({
      key: group.key,
      label: group.key === 'rest' ? t('requests.metrics.rest') : t(`status.${group.key}`),
      color: group.color,
      mark: 'area' as const,
      values: history.value.buckets.map((list) => list.filter((item) => group.statuses.includes(item.status)).length),
    }))
    .filter((item) => item.values.some(Boolean)),
)

const mix = computed(() => {
  const tally = new Map<string, number>()
  for (const item of rows.value) tally.set(item.type, (tally.get(item.type) ?? 0) + 1)
  return [...tally].sort((first, second) => second[1] - first[1]).map(([type, value]) => ({ label: kind(type), value }))
})

const deciding = ref<Request | null>(null)
const withdrawing = ref<Request | null>(null)
const cancel = reactive(ingest.useCancelRequest({ mutation: { meta: { invalidates: [['requests']], success: { key: 'requests.cancelled' } } } }))

function withdraw() {
  const found = withdrawing.value
  if (found) cancel.mutate({ request: found.id, data: {} }, { onSuccess: () => (withdrawing.value = null) })
}

const column = columnHelper<Request>()
const columns = computed(() =>
  column.columns([
    ...(search.value.tab === 'decide' ? [column.accessor('member_id', { header: () => t('requests.member'), cell: ({ getValue }) => h(Entity, { name: name(getValue()), detail: person(getValue())?.email, class: 'max-w-56' }) })] : []),
    column.accessor('type', { header: () => t('term.type'), cell: ({ getValue }) => kind(getValue()) }),
    column.display({ id: 'object', header: () => t('requests.object'), cell: ({ row }) => h('span', { class: 'font-medium' }, object(row.original)) }),
    column.display({ id: 'content', header: () => t('requests.content'), cell: ({ row }) => content(row.original) || '—', meta: { from: '3xl' } }),
    column.accessor('reason', { header: () => t('requests.reason'), cell: ({ getValue }) => h('span', { class: 'block max-w-64 truncate', title: getValue() }, getValue() || '—'), meta: { muted: true, from: '4xl' } }),
    column.accessor('created_at', { header: () => t('term.submitted'), cell: ({ getValue }) => time(getValue()), meta: { muted: true } }),
    column.accessor('status', {
      header: () => t('term.status'),
      cell: ({ row }) =>
        h('span', { class: 'flex flex-col items-start gap-1' }, [
          h(Enum, { kind: 'status', value: row.original.status, dot: true }),
          row.original.status === 'pending' ? h(Expiry, { start: row.original.created_at, end: row.original.expires_at, label: t('requests.expires', { n: days(row.original.expires_at) }) }) : null,
          row.original.comment ? h('span', { class: 'max-w-48 truncate text-xs text-muted-foreground', title: row.original.comment }, row.original.comment) : null,
        ]),
    }),
    column.display({
      id: 'actions',
      cell: ({ row }) =>
        h('span', { class: 'flex justify-end' }, [
          search.value.tab === 'decide'
            ? h(Button, { variant: 'outline', size: 'xs', disabled: impersonating.value, onClick: () => (deciding.value = row.original) }, () => t('requests.decide'))
            : row.original.status === 'pending'
              ? h(Button, { variant: 'ghost', size: 'xs', onClick: () => (withdrawing.value = row.original) }, () => t('requests.withdraw'))
              : null,
        ]),
    }),
  ]),
)

const table = useDataTable({ columns, data: rows })
</script>

<template>
  <Page :title="t('requests.title')" :description="t('requests.description')">
    <Strip :items="tiles" />

    <Board class="xl:grid-cols-3">
      <Panel class="xl:col-span-2" :title="t(`requests.trend.${search.tab}`)" :description="t(`requests.trend.notes.${search.tab}`, { n: span })">
        <Skeleton v-if="query.isPending.value" class="h-60 w-full" />
        <Notice v-else-if="!series.length" :icon="Inbox" :description="t('requests.trend.empty', { n: span })" class="flex-1" />
        <Chart v-else :labels="labels" :titles="labels" :series="series" :format="(value) => n(value, 'integer')" :height="220" />
      </Panel>
      <Panel :title="t('requests.mix.title')" :description="t(`requests.mix.notes.${search.tab}`)">
        <Skeleton v-if="query.isPending.value" class="h-60 w-full" />
        <Notice v-else-if="!mix.length" :icon="Shapes" :description="t(`requests.empty.${search.tab}`)" class="flex-1" />
        <Donut v-else :parts="mix" pie />
      </Panel>
    </Board>

    <Panel :title="t(`requests.tabs.${search.tab}`)" :description="impersonating && search.tab === 'decide' ? t('requests.impersonating') : t(`requests.notes.${search.tab}`)" flush>
      <template #badges>
        <Badge v-if="rows.length" variant="count">{{ t('requests.count', { n: rows.length }, rows.length) }}</Badge>
      </template>
      <DataTable :table="table" :loading="query.isPending.value">
        <template #filters>
          <Segments :model-value="search.tab" :options="segments" @update:model-value="(tab) => update({ tab })" />
        </template>
        <template #empty>
          <Problem v-if="query.isError.value" :error="query.error.value" @retry="query.refetch()" />
          <Notice v-else :icon="Inbox" :description="t(`requests.empty.${search.tab}`)" />
        </template>
      </DataTable>
    </Panel>

    <Decide v-model:request="deciding" />
    <Confirm
      :open="withdrawing !== null"
      :title="t('requests.withdrawTitle')"
      :description="t('requests.withdrawNote')"
      :action="t('requests.withdraw')"
      :busy="cancel.isPending"
      @update:open="withdrawing = null"
      @confirm="withdraw"
    />
  </Page>
</template>
