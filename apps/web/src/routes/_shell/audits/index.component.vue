<script setup lang="ts">
import type { Series, Tile } from '@skillroute/components'
import { Activity, CalendarRange, FileClock, PanelRight, Pencil, Plus, ShieldX, Trash2, Users } from '@lucide/vue'
import { Board, Chart, columnHelper, DataTable, Donut, Entity, Enum, Notice, Page, Panel, Picker, Query, ratio, refine, Strip, Titlebar, tokens, useDataTable } from '@skillroute/components'
import { day, hour, minute, useLabel, useOptions, useTime } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { ingest } from '@skillroute/queries'
import { Avatar, AvatarFallback, Badge, Button, Sheet, SheetContent, Skeleton } from '@skillroute/shadcn'
import { useInfiniteQuery, useMutation } from '@tanstack/vue-query'
import { computed, h, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Export, Facets, Problem, Rhythm } from '../../../components'
import { useDirectory, useMe, useSearchParams, useTallies } from '../../../composables'
import { download, durations } from '../../../utils'

type Audit = models.ingest.Audit
type Filters = Omit<models.ingest.ListAuditsParams, 'order' | 'after' | 'limit'>
type Field = models.ingest.Facet['field']
type Format = NonNullable<models.ingest.ExportAuditsParams['format']>
type Bucket = 'hour' | 'day' | 'week'

const widths: Record<Bucket, number> = { hour, day, week: 7 * day }
const fields = models.ingest.Facet.shape.field.options
const formats = models.ingest.ExportAuditsParams.shape.format.unwrap().options
const principals = models.ingest.Audit.shape.principal_type.options
const kinds = ['create', 'update', 'delete', 'other'] as const
const hues: Record<(typeof kinds)[number], string> = { create: 'var(--good)', update: 'var(--chart-4)', delete: 'var(--chart-3)', other: 'var(--chart-muted)' }
const verbs: Record<Exclude<(typeof kinds)[number], 'other'>, string[]> = { create: ['create', 'add', 'invite', 'grant'], update: ['update', 'move', 'rotate'], delete: ['delete', 'remove', 'revoke'] }
const kind = (action: string) => {
  const verb = action.split('.').at(-1) ?? ''
  return kinds.find((item) => item !== 'other' && verbs[item].includes(verb)) ?? 'other'
}
const floor = (at: number, bucket: Bucket) => (bucket === 'week' ? Math.floor((at - 4 * day) / widths.week) * widths.week + 4 * day : Math.floor(at / widths[bucket]) * widths[bucket])

const { t, n, d } = useI18n()
const display = useLabel()
const time = useTime()
const access = useMe()
const { person, name, principal, resolve } = useDirectory()
const { search, update } = useSearchParams('/_shell/audits/')
const spans = useOptions('span', models.Span.options)

const date = (value: string) => (/^\d{4}-\d{2}-\d{2}$/.test(value) ? new Date(`${value}T00:00:00`) : undefined)
const after = (value: Date | undefined) => (value ? new Date(value.getTime() + day) : undefined)
const range = (value: string): { since?: Date; until?: Date } => {
  const [from = '', to] = value.split('..')
  if (to !== undefined) return { since: date(from), until: after(date(to)) }
  const [, operator = '', rest = ''] = /^(>=|<=|>|<)?(.*)$/.exec(value) ?? []
  const at = date(rest)
  if (operator === '>=') return { since: at }
  if (operator === '>') return { since: after(at) }
  if (operator === '<') return { until: at }
  if (operator === '<=') return { until: after(at) }
  return { since: at, until: after(at) }
}

function parse(query: string) {
  const found: Filters & { created?: { since?: Date; until?: Date } } = {}
  for (const { key: field, value } of tokens(query, 'action')) {
    if (field === 'action') found.action = value.replace(/\.?\*$/, '')
    else if (field === 'actor' || field === 'member') found.member_id = resolve(value)
    else if (field === 'client') found.client = value
    else if (field === 'outcome' && (value === 'success' || value === 'denied')) found.outcome = value
    else if (field === 'created') found.created = range(value)
    else if (field === 'object') {
      const split = value.indexOf(':')
      if (split < 0) found.object_id = value
      else {
        found.object_type = value.slice(0, split) || undefined
        found.object_id = value.slice(split + 1) || undefined
      }
    }
    else if (field === 'principal') {
      const split = value.indexOf(':')
      const known = principals.find((item) => item === (split < 0 ? value : value.slice(0, split)))
      const subject = known ? (split < 0 ? '' : value.slice(split + 1)) : value
      found.principal_type = known ?? 'member'
      if (subject) found.principal_id = found.principal_type === 'member' ? resolve(subject) : subject
    }
  }
  return found
}

const parsed = computed(() => parse(search.value.q))
const filters = computed<Filters>(() => {
  const { created, ...rest } = parsed.value
  const now = Math.floor(Date.now() / minute) * minute
  const since = created ? created.since : new Date(now - durations[search.value.span])
  return { ...rest, ...(since ? { since: since.toISOString() } : {}), ...(created?.until ? { until: created.until.toISOString() } : {}) }
})
const extent = computed(() => {
  const end = filters.value.until ? Date.parse(filters.value.until) : Date.now()
  return { start: filters.value.since ? Date.parse(filters.value.since) : end - 90 * day, end }
})
const bucket = computed<Bucket>(() => {
  const width = extent.value.end - extent.value.start
  return width <= 2 * day ? 'hour' : width <= 60 * day ? 'day' : 'week'
})

const pages = useInfiniteQuery({
  queryKey: ['audits', 'list', filters],
  initialPageParam: 0,
  queryFn: ({ pageParam }) => ingest.listAudits({ ...filters.value, after: pageParam || undefined, limit: 50 }),
  getNextPageParam: (page) => page.next || undefined,
})
const audits = computed(() => pages.data.value?.pages.flatMap((page) => page.audits) ?? [])
const facets = ingest.useGetAuditFacets(computed(() => ({ ...filters.value, bucket: bucket.value })))
const hourly = ingest.useGetAuditFacets(computed(() => ({ ...filters.value, bucket: 'hour' as const })))

const histogram = computed(() => facets.data.value?.histogram ?? [])
const { counts, tally, groups } = useTallies(() => facets.data.value?.facets, fields)
const total = computed(() => histogram.value.reduce((sum, item) => sum + item.count, 0))
const denied = computed(() => tally('outcome', 'denied'))
const actors = computed(() => counts('member_id').filter((item) => item.value))
const { person: actor } = useDirectory(() => actors.value.map((item) => item.value))
const top = computed(() => counts('action')[0])

const tiles = computed<Tile[]>(() => {
  const typed = (type: 'member' | 'guest') => actors.value.filter((item) => actor(item.value)?.type === type).length
  const unknown = actors.value.filter((item) => !actor(item.value)).length
  return [
    {
      label: t('audits.metrics.events'),
      icon: Activity,
      value: n(total.value, 'integer'),
      detail: top.value?.value ? t('audits.metrics.top', { action: phrase(top.value.value) }) : t('audits.metrics.eventsNote'),
      parts: principals.map((value) => ({ label: display('principal', value), value: tally('principal_type', value) })),
    },
    {
      label: t('audits.metrics.denied'),
      icon: ShieldX,
      color: 'var(--bad)',
      value: n(denied.value, 'integer'),
      detail: t('audits.metrics.deniedNote', { share: n(ratio(denied.value, total.value), 'percent') }),
      parts: [
        { label: display('outcome', 'success'), value: total.value - denied.value, color: 'var(--good)' },
        { label: display('outcome', 'denied'), value: denied.value, color: 'var(--bad)' },
      ],
    },
    {
      label: t('audits.metrics.actors'),
      icon: Users,
      value: n(actors.value.length, 'integer'),
      detail: actors.value[0] ? t('audits.metrics.actorsNote', { name: actors.value[0].label ?? name(actors.value[0].value) }) : t('ui.none'),
      parts: [
        { label: t('membership.member'), value: typed('member') },
        { label: t('membership.guest'), value: typed('guest') },
        ...(unknown ? [{ label: t('audits.metrics.unknown'), value: unknown }] : []),
      ],
    },
  ]
})

const points = computed(() => {
  const size = bucket.value
  const found = new Map(histogram.value.map((item) => [Date.parse(item.created_at), item.count]))
  const start = floor(filters.value.since ? extent.value.start : Math.min(extent.value.end, ...found.keys()), size)
  const out: Array<{ at: number; count: number }> = []
  for (let at = start; at < extent.value.end; at += widths[size]) out.push({ at, count: found.get(at) ?? 0 })
  return out
})
const labels = computed(() => points.value.map((point) => d(new Date(point.at), bucket.value === 'hour' ? 'clock' : 'day')))
const titles = computed(() => points.value.map((point) => (bucket.value === 'week' ? t('audits.week', { date: d(new Date(point.at), 'date') }) : d(new Date(point.at), bucket.value === 'hour' ? 'time' : 'date'))))
const series = computed<Series[]>(() => [{ key: 'events', label: t('audits.metrics.events'), color: 'var(--chart-1)', mark: 'area', values: points.value.map((point) => point.count) }])

const mix = computed(() => {
  const actions = counts('action')
  return kinds.map((value) => ({ label: t(`audits.metrics.kinds.${value}`), value: actions.filter((item) => kind(item.value) === value).reduce((sum, item) => sum + item.count, 0), color: hues[value] })).filter((part) => part.value)
})
const rhythm = computed(() => (hourly.data.value?.histogram ?? []).map((item) => ({ at: item.created_at, count: item.count })))

const qualifiers: Record<Field, (value: string) => string> = {
  action: (value) => `action:${value}`,
  outcome: (value) => `outcome:${value}`,
  principal_type: (value) => `principal:${value}`,
  member_id: (value) => `actor:${person(value)?.email ?? value}`,
  client: (value) => `client:${value}`,
  object_type: (value) => `object:${value}:`,
}
const caption = (field: Field, value: string, label?: string | null) => {
  if (!value) return '—'
  if (field === 'outcome') return display('outcome', value)
  if (field === 'principal_type') return display('principal', value)
  if (field === 'member_id') return label ?? name(value)
  if (field === 'action') return phrase(value)
  if (field === 'object_type') return display('object', value)
  if (field === 'client') return display('client', value)
  return value
}

const add = (field: Field, value: string) => update({ q: refine(search.value.q, qualifiers[field](value)) })

const exporting = useMutation({
  mutationFn: (format: Format): Promise<unknown> => ingest.exportAudits({ ...filters.value, format, limit: 10000 }),
  meta: { invalidates: [['audits']], success: { key: 'audits.exported' } },
  onSuccess: (result, format) => download(result, format === 'csv' ? 'audits.csv' : `audits.${format}.json`),
})

const phrase = (action: string) => display(['action', 'permission'], action)
const target = (audit: Audit) => [audit.object_type ? display('object', audit.object_type) : '', audit.object_id].filter(Boolean).join(' · ') || '—'

const selected = ref<Audit | null>(null)
const details = (audit: Audit) => (audit.details && typeof audit.details === 'object' ? (audit.details as { before?: unknown; after?: unknown; act?: unknown }) : {})
const json = (value: unknown) => (value === undefined || value === null ? '—' : JSON.stringify(value, null, 2))
const caller = (audit: Audit) => audit.principal_name ?? principal(audit.principal_type, audit.principal_id)
const icon = (audit: Audit) => {
  if (audit.outcome === 'denied') return { icon: ShieldX, tone: 'bg-tone-red text-tone-red-foreground' }
  const found = kind(audit.action)
  if (found === 'create') return { icon: Plus, tone: 'bg-tone-green text-tone-green-foreground' }
  if (found === 'delete') return { icon: Trash2, tone: 'bg-tone-orange text-tone-orange-foreground' }
  if (found === 'update') return { icon: Pencil, tone: 'bg-tone-blue text-tone-blue-foreground' }
  return { icon: Activity, tone: 'bg-tone-gray text-tone-gray-foreground' }
}

const column = columnHelper<Audit>()
const columns = column.columns([
  column.accessor('action', {
    header: () => t('audits.action'),
    cell: ({ row }) => {
      const mark = icon(row.original)
      return h('span', { class: 'flex min-w-0 items-center gap-3' }, [
        h(Avatar, { class: 'size-8', 'aria-hidden': 'true' }, () => h(AvatarFallback, { class: mark.tone }, () => h(mark.icon, { class: 'size-4' }))),
        h('span', { class: 'flex min-w-0 flex-col' }, [
          h('span', { class: 'truncate font-medium', title: row.original.action }, phrase(row.original.action)),
          h('span', { class: 'max-w-72 truncate text-xs text-muted-foreground', title: row.original.object_id ?? '' }, target(row.original)),
        ]),
      ])
    },
  }),
  column.accessor('member_id', {
    header: () => t('audits.member'),
    cell: ({ row }) => (row.original.member_id ? h(Entity, { name: row.original.member_name ?? name(row.original.member_id), size: 'sm' }) : h('span', { class: 'text-muted-foreground' }, '—')),
  }),
  column.display({
    id: 'principal',
    header: () => t('audits.principal'),
    cell: ({ row }) =>
      h('span', { class: 'flex items-center gap-1.5' }, [
        h('span', { class: 'truncate' }, caller(row.original)),
        details(row.original).act ? h(Badge, { variant: 'orange' }, () => t('audits.impersonated')) : null,
      ]),
    meta: { from: '3xl' },
  }),
  column.accessor('client', { header: () => t('audits.client'), cell: ({ getValue }) => (getValue() ? display('client', getValue()!) : '—'), meta: { muted: true, from: '5xl' } }),
  column.accessor('address', { header: () => t('audits.address'), cell: ({ getValue }) => getValue() || '—', meta: { muted: true, class: 'font-mono text-xs', from: '6xl' } }),
  column.accessor('outcome', { header: () => t('audits.outcome'), cell: ({ getValue }) => h(Enum, { kind: 'outcome', value: getValue(), dot: true }) }),
  column.accessor('created_at', { header: () => t('audits.time'), cell: ({ getValue }) => h('span', { title: d(new Date(getValue()), 'time') }, time(getValue())), meta: { muted: true } }),
  column.display({
    id: 'actions',
    cell: ({ row }) => h('span', { class: 'flex justify-end' }, [h(Button, { variant: 'ghost', size: 'icon-xs', 'aria-label': t('audits.open'), title: t('audits.open'), onClick: () => (selected.value = row.original) }, () => h(PanelRight))]),
  }),
])
const table = useDataTable({ name: 'audits', columns, data: audits })
</script>

<template>
  <Page :title="t('audits.title')" :description="t(access.granted('iam.audits.read') ? 'audits.description' : 'audits.own')">
    <template #actions>
      <Export :formats="formats" :busy="exporting.isPending.value" @select="(format) => exporting.mutate(format)" />
    </template>

    <template #filters>
      <Query :model-value="search.q" :placeholder="t('audits.query')" @update:model-value="(q) => update({ q })" />
      <Picker :model-value="search.span" :options="spans" :label="t('term.span')" :icon="CalendarRange" :disabled="Boolean(parsed.created)" @update:model-value="(span) => update({ span })" />
    </template>

    <Problem v-if="facets.isError.value" :error="facets.error.value" class="rounded-xl bg-card shadow-card" @retry="facets.refetch()" />
    <template v-else>
      <Skeleton v-if="facets.isPending.value" class="h-28 w-full rounded-xl" />
      <Strip v-else :items="tiles" />

      <Board class="xl:grid-cols-3">
        <Panel class="xl:col-span-2" :title="t('audits.trend')" :description="t('audits.trendNote')">
          <template #badges>
            <Badge variant="count">{{ n(total, 'integer') }}</Badge>
          </template>
          <Skeleton v-if="facets.isPending.value" class="h-48 w-full" />
          <Chart v-else-if="histogram.length" :labels="labels" :titles="titles" :series="series" :format="(value: number) => n(value, 'integer')" :height="180" :partial="!filters.until" />
          <Notice v-else :icon="FileClock" :description="t('audits.quiet')" class="flex-1" />
        </Panel>

        <Panel :title="t('audits.kinds.title')" :description="t('audits.kinds.description')">
          <Skeleton v-if="facets.isPending.value" class="h-48 w-full" />
          <Donut v-else-if="mix.length" :parts="mix" pie />
          <Notice v-else :icon="FileClock" :description="t('audits.quiet')" class="flex-1" />
        </Panel>

        <Panel class="xl:col-span-2" :title="t('audits.rhythm.title')" :description="t('audits.rhythm.description')">
          <Problem v-if="hourly.isError.value" :error="hourly.error.value" @retry="hourly.refetch()" />
          <Skeleton v-else-if="hourly.isPending.value" class="h-64 w-full" />
          <Rhythm v-else-if="rhythm.length" class="h-64" :items="rhythm" :measure="t('audits.rhythm.measure')" />
          <Notice v-else :icon="FileClock" :description="t('audits.quiet')" class="flex-1" />
        </Panel>

        <Panel :title="t('audits.facets')" :description="t('audits.facetsNote')">
          <Skeleton v-if="facets.isPending.value" class="h-48 w-full" />
          <Facets v-else-if="groups.length" :groups="groups" scope="audits.fields" :caption="caption" @select="add" />
          <Notice v-else :description="t('audits.quiet')" class="flex-1" />
        </Panel>
      </Board>
    </template>

    <Panel :title="t('audits.list')" :description="t('audits.note')" flush>
      <template #actions>
        <Badge variant="count">{{ pages.hasNextPage.value ? t('ui.over', { n: n(audits.length, 'integer') }) : n(audits.length, 'integer') }}</Badge>
      </template>
      <DataTable :table="table" :loading="pages.isPending.value" :more="pages.hasNextPage.value ? pages.fetchNextPage : undefined">
        <template #empty>
          <Problem v-if="pages.isError.value" :error="pages.error.value" @retry="pages.refetch()" />
          <Notice v-else-if="search.q" :icon="FileClock" :description="t('ui.filtered')">
            <Button variant="outline" size="sm" @click="update({ q: '' })">
              {{ t('ui.clear') }}
            </Button>
          </Notice>
          <Notice v-else :icon="FileClock" :description="t('audits.empty')" />
        </template>
      </DataTable>
    </Panel>

    <Sheet :open="selected !== null" @update:open="(open) => !open && (selected = null)">
      <SheetContent class="w-full gap-0 sm:max-w-xl" :show-close-button="false">
        <Titlebar :title="selected ? phrase(selected.action) : ''" :description="selected ? d(new Date(selected.created_at), 'time') : ''" />
        <div v-if="selected" class="flex-1 space-y-5 overflow-y-auto p-4">
          <dl class="grid grid-cols-[7rem_1fr] gap-x-3 gap-y-2 text-[13px]">
            <dt class="text-muted-foreground">{{ t('audits.outcome') }}</dt>
            <dd><Enum kind="outcome" :value="selected.outcome" dot /></dd>
            <dt class="text-muted-foreground">{{ t('audits.member') }}</dt>
            <dd>{{ selected.member_id ? (selected.member_name ?? name(selected.member_id)) : '—' }}</dd>
            <dt class="text-muted-foreground">{{ t('audits.principal') }}</dt>
            <dd class="flex items-center gap-1.5">
              {{ caller(selected) }}
              <Badge v-if="details(selected).act" variant="orange">{{ t('audits.impersonated') }}</Badge>
            </dd>
            <dt class="text-muted-foreground">{{ t('audits.client') }}</dt>
            <dd>{{ selected.client ? display('client', selected.client) : '—' }}</dd>
            <dt class="text-muted-foreground">{{ t('audits.address') }}</dt>
            <dd class="font-mono text-xs">{{ selected.address || '—' }}</dd>
            <dt class="text-muted-foreground">{{ t('audits.object') }}</dt>
            <dd class="text-xs break-all">{{ target(selected) }}</dd>
            <template v-if="details(selected).act">
              <dt class="text-muted-foreground">{{ t('audits.act') }}</dt>
              <dd><pre class="font-mono text-xs break-all whitespace-pre-wrap">{{ json(details(selected).act) }}</pre></dd>
            </template>
          </dl>
          <div class="grid gap-3 sm:grid-cols-2">
            <div class="grid content-start gap-1">
              <span class="text-xs text-muted-foreground">{{ t('audits.before') }}</span>
              <pre class="max-h-96 overflow-auto rounded-md border bg-tone-red/40 p-3 font-mono text-xs whitespace-pre-wrap">{{ json(details(selected).before) }}</pre>
            </div>
            <div class="grid content-start gap-1">
              <span class="text-xs text-muted-foreground">{{ t('audits.after') }}</span>
              <pre class="max-h-96 overflow-auto rounded-md border bg-tone-green/40 p-3 font-mono text-xs whitespace-pre-wrap">{{ json(details(selected).after) }}</pre>
            </div>
          </div>
        </div>
      </SheetContent>
    </Sheet>
  </Page>
</template>
