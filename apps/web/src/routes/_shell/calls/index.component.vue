<script setup lang="ts">
import type { Series, Tile } from '@skillroute/components'
import type { Component } from 'vue'
import { Activity, Boxes, CalendarRange, CircleCheck, DoorOpen, Layers, PanelRight, ShieldX, TriangleAlert, Users, Workflow } from '@lucide/vue'
import { Board, Chart, columnHelper, DataTable, Donut, drop, Entity, Enum, Notice, Page, Panel, Picker, Query, ratio, refine, rollup, Strip, Titlebar, tokens, useDataTable } from '@skillroute/components'
import { day, hour, minute, useLabel, useOptions, useTime } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { router } from '@skillroute/queries'
import { Alert, AlertDescription, Badge, Button, Item, ItemContent, ItemGroup, ItemTitle, Sheet, SheetContent, Skeleton } from '@skillroute/shadcn'
import { useInfiniteQuery, useMutation } from '@tanstack/vue-query'
import { computed, h, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Export, Facets, Problem, Rhythm, Uri } from '../../../components'
import { useDirectory, useMe, useSearchParams, useTallies } from '../../../composables'
import { basename, digest, download, durations, short } from '../../../utils'

type Call = models.router.Call
type Field = models.router.Facet['field']
type Filters = Pick<models.router.ListCallFacetsParams, Field>
type Format = NonNullable<models.router.ExportCallsParams['format']>
type Choice = 'outcome' | 'method' | 'entrypoint' | 'source'
type Count = models.router.Facet

const fields = models.router.Facet.shape.field.options
const formats = models.router.ExportCallsParams.shape.format.unwrap().options
const outcomes = models.router.Call.shape.outcome.unwrap().options
const choices: Record<Choice, readonly string[]> = {
  outcome: outcomes,
  method: models.router.Call.shape.method.options,
  entrypoint: models.router.Call.shape.entrypoint.unwrap().options,
  source: models.router.Call.shape.source.options,
}
const glyphs: Record<Choice, Component> = { outcome: CircleCheck, method: Workflow, entrypoint: DoorOpen, source: Layers }
const colors: Record<string, string> = { ok: 'var(--good)', not_found: 'var(--chart-muted)', forbidden: 'var(--bad)', error: 'color-mix(in oklab, var(--bad) 55%, transparent)', '': 'var(--chart-3)' }

const { t, n, d } = useI18n()
const display = useLabel()
const time = useTime()
const access = useMe()
const { person, principal, resolve } = useDirectory()
const { search, update } = useSearchParams('/_shell/calls/')
const spans = useOptions('span', models.Span.options)

const filters = computed(() => {
  const found: Partial<Record<Field, string>> = {}
  for (const token of tokens(search.value.q, 'skill_uri')) {
    const field = fields.find((item) => item === token.key)
    if (!field) continue
    const allowed = field in choices ? choices[field as Choice] : undefined
    if (allowed && !allowed.includes(token.value)) continue
    found[field] = field === 'member_id' ? resolve(token.value) : token.value
  }
  return found as Filters
})
const since = computed(() => Math.floor(Date.now() / minute) * minute - durations[search.value.span])
const params = computed(() => ({ ...filters.value, since: new Date(since.value).toISOString() }))
const step = computed(() => {
  const width = durations[search.value.span] + minute
  return width > 7 * day ? day : width > 6 * hour ? hour : minute
})
const daily = computed(() => durations[search.value.span] > 7 * day)
const week = computed(() => {
  const until = Math.floor(Date.now() / minute) * minute + minute
  return { ...filters.value, since: new Date(until - 7 * day).toISOString(), until: new Date(until).toISOString() }
})

const pages = useInfiniteQuery({
  queryKey: ['router', 'calls', 'pages', params],
  initialPageParam: 0,
  queryFn: ({ pageParam }) => router.listCalls({ ...params.value, after: pageParam || undefined, limit: 50 }),
  getNextPageParam: (page) => page.next || undefined,
})
const calls = computed(() => pages.data.value?.pages.flatMap((page) => page.calls) ?? [])
const facets = router.useListCallFacets(params)
const recent = router.useListCallFacets(week, { query: { enabled: () => !daily.value } })

const histogram = computed(() => facets.data.value?.histogram ?? [])
const { counts, tally, groups } = useTallies(() => facets.data.value?.facets, fields)
const total = computed(() => counts('method').reduce((sum, item) => sum + item.count, 0))
const failed = computed(() => tally('outcome', 'not_found') + tally('outcome', 'forbidden') + tally('outcome', 'error'))
const members = computed(() => counts('member_id').filter((item) => item.value))
const skills = computed(() => counts('skill_uri').filter((item) => item.value))
const edge = computed(() => tally('source', 'edge'))

const buckets = computed(() => {
  const size = step.value
  const table = new Map<number, Map<string, number>>()
  for (const item of histogram.value) {
    const at = Date.parse(item.start)
    table.set(at, (table.get(at) ?? new Map<string, number>()).set(item.outcome, item.count))
  }
  const last = Math.max(Date.now(), ...table.keys())
  const out: Array<{ at: number; counts: Map<string, number> }> = []
  for (let at = Math.floor(since.value / size) * size; at <= last; at += size) out.push({ at, counts: table.get(at) ?? new Map() })
  return out
})
const kinds = computed(() => [...outcomes, ''].filter((outcome) => histogram.value.some((item) => item.outcome === outcome)))
const series = computed<Series[]>(() =>
  kinds.value.map((outcome) => ({
    key: outcome || 'gap',
    label: outcome ? display('outcome', outcome) : display('method', 'gap'),
    color: colors[outcome] ?? 'var(--chart-1)',
    mark: 'bar',
    values: buckets.value.map((bucket) => bucket.counts.get(outcome) ?? 0),
  })),
)
const fine = computed(() => step.value < day)
const labels = computed(() => buckets.value.map((bucket) => d(new Date(bucket.at), fine.value ? 'clock' : 'day')))
const titles = computed(() => buckets.value.map((bucket) => d(new Date(bucket.at), fine.value ? 'time' : 'date')))

const leaders = (items: Count[], caption: (value: string) => string) => {
  const parts = rollup(items.map((item) => ({ label: caption(item.value), value: item.count })), t('ui.other'), 3)
  return parts.length ? parts : [{ label: t('ui.other'), value: 0, color: 'var(--chart-muted)' }]
}

const tiles = computed<Tile[]>(() => [
  {
    label: t('calls.metrics.calls'),
    icon: Activity,
    value: n(total.value, 'integer'),
    detail: edge.value ? t('calls.metrics.edge', { n: edge.value }, edge.value) : t('calls.metrics.callsNote'),
    parts: choices.entrypoint.map((value) => ({ label: display('entrypoint', value), value: tally('entrypoint', value) })),
  },
  {
    label: t('calls.metrics.failed'),
    icon: ShieldX,
    value: n(failed.value, 'integer'),
    detail: t('calls.metrics.failedNote', { share: n(ratio(failed.value, total.value), 'percent') }),
    color: 'var(--bad)',
    parts: (['not_found', 'forbidden', 'error'] as const).map((value) => ({ label: display('outcome', value), value: tally('outcome', value), color: colors[value] })),
  },
  {
    label: t('calls.metrics.members'),
    icon: Users,
    value: n(members.value.length, 'integer'),
    detail: members.value[0] ? t('calls.metrics.top', { name: name(members.value[0].value) }) : t('ui.none'),
    parts: leaders(members.value, name),
  },
  {
    label: t('calls.metrics.skills'),
    icon: Boxes,
    value: n(skills.value.length, 'integer'),
    detail: skills.value[0] ? t('calls.metrics.top', { name: short(skills.value[0].value) }) : t('ui.none'),
    parts: leaders(skills.value, basename),
  },
])

const results = computed(() => counts('outcome').map((item) => ({ label: item.value ? display('outcome', item.value) : display('method', 'gap'), value: item.count, color: colors[item.value] ?? 'var(--chart-1)' })))
const harnesses = computed(() => rollup(counts('harness').map((item) => ({ label: item.value || t('ui.unreported'), value: item.count })), t('ui.other')))
const rhythm = computed(() =>
  daily.value
    ? buckets.value.map((bucket) => ({ at: `${new Date(bucket.at).toISOString().slice(0, 10)}T00:00:00`, count: [...bucket.counts.values()].reduce((sum, count) => sum + count, 0) }))
    : (recent.data.value?.histogram ?? []).map((item) => ({ at: item.start, count: item.count })),
)
const pulse = computed(() => (daily.value ? facets : recent))

const caption = (field: Field, value: string) => {
  if (!value) return field === 'harness' ? t('ui.unreported') : '—'
  if (field === 'member_id') return name(value)
  if (field === 'skill_uri') return short(value)
  return display(field, value)
}
const qualifier = (field: Field, value: string) => {
  if (field === 'member_id') return `member_id:${person(value)?.email ?? value}`
  if (field === 'skill_uri') return `skill_uri:${short(value)}`
  return `${field}:${value}`
}
const active = (field: Field, value: string) => filters.value[field] === (field === 'member_id' ? value : field === 'skill_uri' ? short(value) : value)

const query = computed({ get: () => search.value.q, set: (q: string) => update({ q }) })
const qualified = (query: string) => query.split(/\s+/).filter((item) => item.indexOf(':') > 0).join(' ')
const add = (field: Field, value: string) => update({ q: refine(field === 'skill_uri' ? qualified(search.value.q) : search.value.q, qualifier(field, value)) })
const choose = (field: Choice, value: string) => update({ q: value === 'all' ? drop(search.value.q, field) : refine(search.value.q, `${field}:${value}`) })
const pickers = computed(() =>
  (Object.keys(choices) as Choice[]).map((field) => ({
    field,
    value: filters.value[field] ?? 'all',
    options: [{ value: 'all', label: t(`calls.all.${field}`) }, ...choices[field].map((value) => ({ value, label: display(field, value), detail: n(tally(field, value), 'integer') }))],
  })),
)

const exporting = useMutation({
  mutationFn: (format: Format): Promise<unknown> => router.exportCalls({ ...params.value, format }),
  meta: { invalidates: [['audits']], success: { key: 'calls.exported' } },
  onSuccess: (result, format) => download(result, `calls.${format}`),
})

const selected = ref<Call | null>(null)
const impersonator = (call: Call) => (call.principal_type === 'member' && call.principal_id && call.member_id && call.principal_id !== call.member_id ? call.principal_id : '')
const { name } = useDirectory(() => [...members.value.map((item) => item.value), ...calls.value.map(impersonator)])
const outcome = (call: Call) =>
  call.outcome
    ? h('span', { class: 'flex flex-wrap items-center gap-1.5' }, [
        h(Enum, { kind: 'outcome', value: call.outcome, dot: true }),
        call.reason ? h('span', { class: 'text-xs whitespace-nowrap text-muted-foreground' }, display('cause', call.reason)) : null,
      ])
    : h('span', { class: 'text-muted-foreground' }, '—')
const source = (call: Call) =>
  h('span', { class: 'flex items-center gap-1' }, [
    h(Enum, { kind: 'source', value: call.source }),
    call.source === 'edge' ? h(Badge, { variant: 'outline', title: t('calls.referenceNote') }, () => t('calls.reference')) : null,
  ])

const column = columnHelper<Call>()
const columns = column.columns([
  column.accessor('created_at', { header: () => t('calls.columns.time'), cell: ({ getValue }) => h('span', { class: 'whitespace-nowrap', title: d(new Date(getValue()), 'time') }, time(getValue())), meta: { muted: true } }),
  column.accessor('member_id', {
    header: () => t('calls.columns.member'),
    cell: ({ row }) =>
      h('span', { class: 'flex min-w-0 items-center gap-1.5' }, [
        row.original.member_id ? h(Entity, { name: name(row.original.member_id), size: 'sm' }) : h('span', { class: 'truncate text-muted-foreground' }, principal(row.original.principal_type, row.original.principal_id)),
        impersonator(row.original) ? h(Badge, { variant: 'orange' }, () => t('calls.impersonated')) : null,
      ]),
  }),
  column.accessor('entrypoint', { header: () => t('calls.columns.entrypoint'), cell: ({ getValue }) => (getValue() ? h(Enum, { kind: 'entrypoint', value: getValue()! }) : '—'), meta: { from: '3xl' } }),
  column.accessor('harness', { header: () => t('calls.columns.harness'), cell: ({ getValue }) => getValue() || '—', meta: { muted: true, from: '4xl' } }),
  column.accessor('client', { header: () => t('calls.columns.client'), cell: ({ getValue }) => (getValue() ? display('client', getValue()!) : '—'), meta: { muted: true, from: '6xl' } }),
  column.accessor('method', { header: () => t('calls.columns.method'), cell: ({ getValue }) => h(Enum, { kind: 'method', value: getValue() }) }),
  column.accessor('skill_uri', {
    header: () => t('calls.columns.skill'),
    cell: ({ getValue }) => {
      const uri = getValue()
      return uri ? h('span', { class: 'flex max-w-72 min-w-0' }, [h(Uri, { uri })]) : h('span', { class: 'text-muted-foreground' }, '—')
    },
  }),
  column.accessor('version_id', { header: () => t('calls.columns.version'), cell: ({ getValue }) => h('span', { title: getValue() ?? '' }, getValue() ? digest(getValue()!) : '—'), meta: { muted: true, class: 'font-mono text-xs', from: '5xl' } }),
  column.accessor('outcome', { header: () => t('calls.columns.outcome'), cell: ({ row }) => outcome(row.original) }),
  column.accessor('count', { header: () => t('calls.columns.count'), cell: ({ getValue }) => n(getValue(), 'integer'), meta: { align: 'end' } }),
  column.accessor('source', { header: () => t('calls.columns.source'), cell: ({ row }) => source(row.original), meta: { from: '3xl' } }),
  column.display({
    id: 'actions',
    cell: ({ row }) => h('span', { class: 'flex justify-end' }, [h(Button, { variant: 'ghost', size: 'icon-xs', 'aria-label': t('calls.open'), title: t('calls.open'), onClick: () => (selected.value = row.original) }, () => h(PanelRight))]),
  }),
])
const table = useDataTable({ name: 'calls', columns, data: calls })
</script>

<template>
  <Page :title="t('calls.title')" :description="t(access.granted('skills.calls.read') ? 'calls.description' : 'calls.own')">
    <template #actions>
      <Export :formats="formats" :busy="exporting.isPending.value" @select="(format) => exporting.mutate(format)" />
    </template>

    <template #filters>
      <Query v-model="query" :placeholder="t('calls.query')" />
      <Picker
        v-for="picker in pickers"
        :key="picker.field"
        :model-value="picker.value"
        :options="picker.options"
        :label="t(`calls.fields.${picker.field}`)"
        :icon="glyphs[picker.field]"
        @update:model-value="(value) => choose(picker.field, value)"
      />
      <Picker :model-value="search.span" :options="spans" :label="t('term.span')" :icon="CalendarRange" @update:model-value="(span) => update({ span })" />
    </template>

    <Problem v-if="facets.isError.value" :error="facets.error.value" class="rounded-xl bg-card shadow-card" @retry="facets.refetch()" />
    <template v-else>
      <Skeleton v-if="facets.isPending.value" class="h-28 w-full rounded-xl" />
      <Strip v-else :items="tiles" />

      <Board class="xl:grid-cols-3">
        <Panel class="xl:col-span-2" :title="t('calls.trend.title')" :description="t('calls.trend.description')">
          <template #badges>
            <Badge variant="count">{{ n(total, 'integer') }}</Badge>
          </template>
          <Skeleton v-if="facets.isPending.value" class="h-52 w-full" />
          <Chart v-else-if="histogram.length" :labels="labels" :titles="titles" :series="series" :format="(value: number) => n(value, 'integer')" :height="200" partial />
          <Notice v-else :icon="Activity" :description="t('calls.quiet')" class="flex-1" />
        </Panel>

        <Panel :title="t('calls.outcomes.title')" :description="t('calls.outcomes.description')">
          <Skeleton v-if="facets.isPending.value" class="h-52 w-full" />
          <Donut v-else-if="results.length" :parts="results" pie />
          <Notice v-else :icon="CircleCheck" :description="t('calls.quiet')" class="flex-1" />
        </Panel>

        <Panel class="xl:col-span-2" :title="t('calls.rhythm.title')" :description="t(daily ? 'calls.rhythm.daily' : 'calls.rhythm.hourly')">
          <Skeleton v-if="pulse.isPending.value" class="h-64 w-full" />
          <Problem v-else-if="pulse.isError.value" :error="pulse.error.value" @retry="pulse.refetch()" />
          <Notice v-else-if="!rhythm.length" :icon="Activity" :description="t('calls.quiet')" class="flex-1" />
          <Rhythm v-else class="h-64" :items="rhythm" :grain="daily ? 'day' : 'hour'" :measure="t('calls.rhythm.measure')" />
        </Panel>

        <Panel :title="t('calls.harness.title')" :description="t('calls.harness.description')">
          <Notice v-if="filters.entrypoint === 'web'" :icon="DoorOpen" :description="t('calls.harness.web')" class="flex-1" />
          <Skeleton v-else-if="facets.isPending.value" class="h-52 w-full" />
          <Donut v-else-if="harnesses.length" :parts="harnesses" :label="n(total, 'compact')" :caption="t('calls.harness.caption')" />
          <Notice v-else :icon="Activity" :description="t('calls.quiet')" class="flex-1" />
        </Panel>
      </Board>

      <Panel :title="t('calls.facets.title')" :description="t('calls.facets.description')">
        <Skeleton v-if="facets.isPending.value" class="h-24 w-full" />
        <Facets v-else-if="groups.length" :groups="groups" scope="calls.fields" :caption="caption" :active="active" @select="add" />
        <Notice v-else :description="t('calls.quiet')" />
      </Panel>
    </template>

    <Panel :title="t('calls.list.title')" :description="t('calls.list.description')" flush>
      <template #badges>
        <Badge variant="count">{{ pages.hasNextPage.value ? t('ui.over', { n: n(calls.length, 'integer') }) : n(calls.length, 'integer') }}</Badge>
      </template>
      <DataTable :table="table" :loading="pages.isPending.value" :more="pages.hasNextPage.value ? pages.fetchNextPage : undefined">
        <template #empty>
          <Problem v-if="pages.isError.value" :error="pages.error.value" @retry="pages.refetch()" />
          <Notice v-else-if="search.q" :icon="Activity" :description="t('ui.filtered')">
            <Button variant="outline" size="sm" @click="update({ q: '' })">
              {{ t('ui.clear') }}
            </Button>
          </Notice>
          <Notice v-else :icon="Activity" :description="t('calls.empty')" />
        </template>
      </DataTable>
    </Panel>

    <Sheet :open="selected !== null" @update:open="(open) => !open && (selected = null)">
      <SheetContent class="w-full gap-0 sm:max-w-xl" :show-close-button="false">
        <Titlebar :description="selected ? d(new Date(selected.created_at), 'time') : ''">
          <template #title>
            <Enum v-if="selected" kind="method" :value="selected.method" />
            <span class="truncate font-mono">{{ selected?.skill_uri ? short(selected.skill_uri) : '' }}</span>
          </template>
        </Titlebar>
        <div v-if="selected" class="flex-1 space-y-5 overflow-y-auto p-4">
          <dl class="grid grid-cols-[7rem_1fr] gap-x-3 gap-y-2 text-[13px]">
            <dt class="text-muted-foreground">{{ t('calls.columns.outcome') }}</dt>
            <dd><component :is="outcome(selected)" /></dd>
            <dt class="text-muted-foreground">{{ t('calls.columns.member') }}</dt>
            <dd>{{ selected.member_id ? name(selected.member_id) : '—' }}</dd>
            <dt class="text-muted-foreground">{{ t('calls.principal') }}</dt>
            <dd>{{ principal(selected.principal_type, selected.principal_id) }}</dd>
            <dt class="text-muted-foreground">{{ t('calls.impersonator') }}</dt>
            <dd class="flex items-center gap-1.5">
              <template v-if="impersonator(selected)">
                {{ name(impersonator(selected)) }}
                <Badge variant="orange">{{ t('calls.impersonated') }}</Badge>
              </template>
              <template v-else>—</template>
            </dd>
            <dt class="text-muted-foreground">{{ t('calls.columns.entrypoint') }}</dt>
            <dd>
              <Enum v-if="selected.entrypoint" kind="entrypoint" :value="selected.entrypoint" />
              <template v-else>—</template>
            </dd>
            <dt class="text-muted-foreground">{{ t('calls.columns.harness') }}</dt>
            <dd>{{ selected.harness || '—' }}</dd>
            <dt class="text-muted-foreground">{{ t('calls.columns.client') }}</dt>
            <dd>{{ selected.client ? display('client', selected.client) : '—' }}</dd>
            <dt class="text-muted-foreground">{{ t('calls.columns.skill') }}</dt>
            <dd class="min-w-0">
              <Uri v-if="selected.skill_uri" :uri="selected.skill_uri" />
              <template v-else>—</template>
            </dd>
            <dt class="text-muted-foreground">{{ t('calls.columns.version') }}</dt>
            <dd class="font-mono text-xs break-all">{{ selected.version_id || '—' }}</dd>
            <dt class="text-muted-foreground">{{ t('calls.columns.count') }}</dt>
            <dd class="tabular-nums">{{ n(selected.count, 'integer') }}</dd>
            <dt class="text-muted-foreground">{{ t('calls.columns.source') }}</dt>
            <dd><component :is="source(selected)" /></dd>
            <dt class="text-muted-foreground">{{ t('calls.trace') }}</dt>
            <dd class="font-mono text-xs break-all">{{ selected.trace_id || '—' }}</dd>
          </dl>
          <Alert v-if="selected.source === 'edge'" variant="warning">
            <TriangleAlert />
            <AlertDescription class="text-xs">{{ t('calls.referenceNote') }}</AlertDescription>
          </Alert>
          <div class="grid gap-1.5">
            <span class="flex items-center gap-1.5 text-xs text-muted-foreground">
              {{ t('calls.paths') }}
              <Badge variant="count">{{ n(selected.paths.length, 'integer') }}</Badge>
            </span>
            <ItemGroup v-if="selected.paths.length" class="gap-1">
              <Item v-for="path in selected.paths" :key="path" variant="muted" size="sm" class="px-3 py-1.5">
                <ItemContent class="min-w-0">
                  <ItemTitle class="block w-full truncate font-mono text-xs font-normal" :title="path">{{ path }}</ItemTitle>
                </ItemContent>
              </Item>
            </ItemGroup>
            <p v-else class="text-[13px] text-muted-foreground">{{ t('calls.nopaths') }}</p>
          </div>
        </div>
      </SheetContent>
    </Sheet>
  </Page>
</template>
