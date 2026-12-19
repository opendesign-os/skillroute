<script setup lang="ts">
import type { Series, Tile } from '@skillroute/components'
import { Activity, CalendarRange, ChartColumn, Clock, DoorOpen, Info } from '@lucide/vue'
import { Board, Chart, columnHelper, DataTable, Delta, Donut, Entity, Notice, Panel, Picker, ratio, refine, rollup, Ticker, Toolbar, useChange, useDataTable } from '@skillroute/components'
import { useOptions } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { router } from '@skillroute/queries'
import { Badge, Button, Skeleton, Tabs, TabsList, TabsTrigger } from '@skillroute/shadcn'
import { keepPreviousData } from '@tanstack/vue-query'
import { Link, linkOptions } from '@tanstack/vue-router'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDirectory, useMe } from '../composables'
import { basename, dirname, period, short } from '../utils'
import Funnel from './Funnel.vue'
import Meter from './Meter.vue'
import Problem from './Problem.vue'
import Rhythm from './Rhythm.vue'

type Search = Pick<models.UsageSearch, 'span' | 'entrypoint' | 'by'>
type Filter = Pick<models.router.GetUsageParams, 'skill_uri' | 'source'>
type Counts = Pick<models.router.Counts, 'adopted' | 'recommended' | 'helpful' | 'unhelpful'>
type Line = models.router.Row & { adoption: number }

const props = defineProps<{ search: Search; filter: Filter; breakdowns: readonly models.Breakdown[]; hosts?: boolean }>()
const emit = defineEmits<{ update: [patch: Partial<Search>] }>()

const { t, n, d } = useI18n()
const access = useMe()
const spans = useOptions('span', models.UsageSpan.options)
const entrypoints = computed(() => [
  { value: 'all' as const, label: t('usage.entrypoints') },
  ...models.router.GetUsageParams.shape.entrypoint.unwrap().options.map((value) => ({ value, label: t(`entrypoint.${value}`) })),
])

const web = computed(() => props.search.entrypoint === 'web')
const allowed = computed(() => props.breakdowns.filter((option) => (option !== 'member' || access.granted('skills.calls.read')) && (option !== 'harness' || !web.value)))
const by = computed(() => (allowed.value.includes(props.search.by) ? props.search.by : allowed.value[0]!))
const scope = computed(() => ({ ...props.filter, ...(props.search.entrypoint === 'all' ? {} : { entrypoint: props.search.entrypoint }) }))
const params = computed(() => ({ ...period(props.search.span), ...scope.value, by: by.value }))
const options = { query: { enabled: () => Boolean(access.me.value), staleTime: 5 * 60_000, placeholderData: keepPreviousData } }
const usage = router.useGetUsage(params, options)
const daily = router.useGetUsage(() => ({ ...params.value, bucket: 'day' as const }), options)
const harness = router.useGetUsage(() => ({ ...params.value, by: 'harness' as const }), { query: { ...options.query, enabled: () => Boolean(access.me.value && props.hosts && !web.value) } })
const report = computed(() => usage.data.value)

const change = useChange()
const adoption = (counts: Counts) => ratio(counts.adopted, counts.recommended)
const helpfulness = (counts: Counts) => ratio(counts.helpful, counts.helpful + counts.unhelpful)

const tiles = computed<Tile[]>(() => {
  const found = report.value
  if (!found) return []
  const { total, previous, series } = found
  const counted = (key: 'recommended' | 'loaded' | 'members' | 'candidates' | 'read'): Tile => ({
    label: t(`usage.measures.${key}`),
    value: n(total[key], 'integer'),
    change: change(total[key], previous[key]),
    trend: series.map((point) => point[key]),
    mark: key === 'members' ? 'dots' : undefined,
  })
  return [
    counted('recommended'),
    counted('loaded'),
    counted('members'),
    { label: t('usage.measures.adoption'), value: n(adoption(total), 'precise'), change: change(adoption(total), adoption(previous), true), trend: series.map(adoption) },
    counted('candidates'),
    counted('read'),
  ]
})

const figures = computed(() => {
  const found = report.value
  if (!found) return []
  const { total, previous } = found
  const intensity = [ratio(total.loaded, total.members), ratio(previous.loaded, previous.members)] as const
  return [
    { key: 'adopted', value: n(total.adopted, 'integer'), change: change(total.adopted, previous.adopted) },
    { key: 'helpful', value: n(helpfulness(total), 'precise'), change: change(helpfulness(total), helpfulness(previous), true) },
    { key: 'rated', value: n(total.helpful + total.unhelpful, 'integer'), change: change(total.helpful + total.unhelpful, previous.helpful + previous.unhelpful) },
    { key: 'intensity', value: n(intensity[0], 'decimal'), change: change(intensity[0], intensity[1]) },
  ] as const
})
const weekly = computed(() => props.search.span === '90d')
const labels = computed(() => (report.value?.series ?? []).map((point) => d(new Date(point.start), 'day')))
const titles = computed(() => (report.value?.series ?? []).map((point) => (weekly.value ? t('usage.week', { date: d(new Date(point.start), 'date') }) : d(new Date(point.start), 'date'))))
const series = computed<Series[]>(() => {
  const points = report.value?.series ?? []
  return [
    { key: 'loaded', label: t('usage.measures.loaded'), color: 'var(--chart-1)', mark: 'area', values: points.map((point) => point.loaded) },
    { key: 'recommended', label: t('usage.measures.recommended'), color: 'color-mix(in oklab, var(--chart-1) 35%, transparent)', mark: 'line', values: points.map((point) => point.recommended) },
  ]
})
const quiet = computed(() => {
  const total = report.value?.total
  return Boolean(total) && total!.candidates + total!.recommended + total!.loaded + total!.read === 0
})

const steps = computed(() => {
  const total = report.value?.total
  if (!total) return []
  return [
    { key: 'candidates', label: t('usage.measures.candidates'), value: total.candidates, tone: '[&>[data-slot=progress-indicator]]:bg-chart-4' },
    { key: 'recommended', label: t('usage.measures.recommended'), value: total.recommended, tone: '[&>[data-slot=progress-indicator]]:bg-chart-2' },
    { key: 'adopted', label: t('usage.measures.adopted'), value: total.adopted, tone: '[&>[data-slot=progress-indicator]]:bg-chart-1' },
    { key: 'helpful', label: t('usage.funnel.helpful'), value: total.helpful, tone: '[&>[data-slot=progress-indicator]]:bg-good' },
  ]
})

const rows = computed<Line[]>(() =>
  [...(report.value?.rows ?? [])].sort((first, second) => second.loaded - first.loaded || second.recommended - first.recommended).map((row) => ({ ...row, adoption: adoption(row) })),
)
const loads = computed(() => rows.value.reduce((sum, row) => sum + row.loaded, 0))
const { name, team } = useDirectory(() => (by.value === 'member' ? rows.value.map((row) => row.key) : []))

const caption = (key: string) => {
  if (by.value === 'skill') return short(key)
  if (by.value === 'harness') return key || t('ui.unreported')
  if (by.value === 'entrypoint') return t(`entrypoint.${key}`)
  if (by.value === 'group') return team(key)
  return name(key)
}

const traceable = computed(() => access.held('skills.calls.read'))
const query = computed(() => {
  const { skill_uri, source, entrypoint } = scope.value
  return [skill_uri && `skill_uri:${short(skill_uri)}`, source && `source:${source}`, entrypoint && `entrypoint:${entrypoint}`].filter(Boolean).join(' ')
})
const calls = (token?: string) => linkOptions({ to: '/calls', search: { q: token ? refine(query.value, token) : query.value, span: props.search.span } })
const target = (key: string) => {
  if (by.value === 'skill') return linkOptions({ to: '/skills/$skill', params: { skill: short(key) }, search: { tab: 'usage', span: props.search.span, entrypoint: props.search.entrypoint } })
  if (!traceable.value) return undefined
  if (by.value === 'harness' && key) return calls(`harness:${key}`)
  if (by.value === 'entrypoint') return calls(`entrypoint:${key}`)
  if (by.value === 'member') return calls(`member_id:${key}`)
  return undefined
}

const mix = computed(() => rollup(rows.value.map((row) => ({ label: by.value === 'skill' ? basename(row.key) : caption(row.key), value: row.loaded })), t('ui.other')))
const harnesses = computed(() => rollup((harness.data.value?.rows ?? []).map((row) => ({ label: row.key || t('ui.unreported'), value: row.loaded })), t('ui.other')))
const calendar = computed(() => (daily.data.value?.series ?? []).map((point) => ({ at: `${point.start.slice(0, 10)}T00:00:00`, count: point.loaded })))

const blank = () => h('span', { class: 'text-muted-foreground' }, '—')

const column = columnHelper<Line>()
const columns = computed(() =>
  column.columns([
    column.accessor('key', {
      header: () => t(`usage.heads.${by.value}`),
      cell: ({ row }) => {
        const text = caption(row.original.key)
        const body = by.value === 'member' ? h(Entity, { name: text, size: 'sm' }) : by.value === 'skill' ? h(Entity, { name: basename(row.original.key), detail: dirname(row.original.key) }) : h(Entity, { name: text })
        const link = target(row.original.key)
        return link
          ? h(Link, { ...link, class: 'group flex min-w-0 max-w-80 items-center outline-none after:absolute after:inset-0 focus-visible:underline', title: text }, () => body)
          : h('span', { class: 'flex min-w-0 max-w-80 items-center', title: text }, body)
      },
      enableSorting: false,
    }),
    column.accessor('recommended', { header: () => t('usage.measures.recommended'), cell: ({ getValue }) => n(getValue(), 'integer'), meta: { align: 'end', from: '3xl' } }),
    column.accessor('loaded', { header: () => t('usage.measures.loaded'), cell: ({ getValue }) => h(Meter, { value: getValue(), total: report.value?.total.loaded ?? 0 }), meta: { align: 'end' } }),
    ...(by.value === 'member' ? [] : [column.accessor('members', { header: () => t('usage.measures.members'), cell: ({ getValue }) => n(getValue(), 'integer'), meta: { align: 'end', from: '2xl' } })]),
    column.accessor('adoption', {
      header: () => t('usage.measures.adoption'),
      cell: ({ row }) =>
        row.original.recommended
          ? h(Badge, { variant: row.original.adoption >= 0.5 ? 'green' : row.original.adoption > 0 ? 'orange' : 'gray', class: 'tabular-nums' }, () => n(row.original.adoption, 'percent'))
          : blank(),
      meta: { align: 'end' },
    }),
    column.accessor((row) => row.helpful + row.unhelpful, {
      id: 'feedback',
      header: () => t('usage.measures.feedback'),
      cell: ({ row, getValue }) =>
        getValue()
          ? h('span', { class: 'inline-flex items-center gap-1 tabular-nums' }, [
              h('span', { class: 'text-good' }, n(row.original.helpful, 'integer')),
              h('span', { class: 'text-muted-foreground' }, '/'),
              h('span', { class: 'text-bad' }, n(row.original.unhelpful, 'integer')),
            ])
          : blank(),
      meta: { align: 'end', from: '4xl' },
    }),
  ]),
)
const table = useDataTable({ columns, data: rows, size: 5 })

const stamp = computed(() => (report.value?.as_of ? d(new Date(report.value.as_of), 'time') : ''))
</script>

<template>
  <div class="@container flex flex-col gap-4">
    <Toolbar>
      <Picker :model-value="search.span" :options="spans" :label="t('term.span')" :icon="CalendarRange" @update:model-value="(span) => emit('update', { span })" />
      <slot name="filters" />
      <Picker :model-value="search.entrypoint" :options="entrypoints" :label="t('term.entrypoint')" :icon="DoorOpen" @update:model-value="(entrypoint) => emit('update', { entrypoint })" />
      <div class="ml-auto flex items-center gap-3">
        <span v-if="stamp" class="inline-flex items-center gap-1.5 text-xs text-muted-foreground">
          <Clock class="size-3.5" aria-hidden="true" />
          {{ t('usage.asOf', { time: stamp }) }}
        </span>
        <Button v-if="traceable" variant="outline" size="sm" as-child>
          <Link v-bind="calls()">
            <Activity />
            {{ t('usage.calls') }}
          </Link>
        </Button>
      </div>
    </Toolbar>

    <Problem v-if="usage.isError.value && !report" :error="usage.error.value" class="rounded-xl bg-card shadow-card" @retry="usage.refetch()" />
    <template v-else>
      <Skeleton v-if="!report" class="h-16 w-full rounded-xl" />
      <Ticker v-else :items="tiles" />

      <Board class="@4xl:grid-cols-3">
        <Panel class="@4xl:col-span-2" :title="t('usage.trend.title')" :description="t('usage.trend.description')">
          <Skeleton v-if="!report" class="h-72 w-full" />
          <template v-else>
            <div class="flex flex-wrap items-end gap-x-3 gap-y-1">
              <div>
                <p class="text-xs text-muted-foreground">
                  {{ t('usage.measures.loaded') }}
                </p>
                <p class="text-[32px] leading-tight font-semibold tracking-tight tabular-nums">
                  {{ n(report.total.loaded, 'integer') }}
                </p>
              </div>
              <Delta :change="change(report.total.loaded, report.previous.loaded)" :title="t('ui.compare')" class="mb-2" />
            </div>
            <dl class="grid grid-cols-2 gap-y-3 border-y py-3 @2xl:grid-cols-4 @2xl:divide-x">
              <div v-for="figure in figures" :key="figure.key" class="min-w-0 px-0 @2xl:px-4 @2xl:first:pl-0">
                <dt class="truncate text-xs text-muted-foreground">
                  {{ t(`usage.measures.${figure.key}`) }}
                </dt>
                <dd class="mt-1 flex items-center gap-2">
                  <span class="text-lg font-semibold tabular-nums">{{ figure.value }}</span>
                  <Delta :change="figure.change" :title="t('ui.compare')" />
                </dd>
              </div>
            </dl>
            <Notice v-if="quiet" :icon="ChartColumn" :description="t('usage.quiet')" />
            <Chart v-else :labels="labels" :titles="titles" :series="series" :format="(value: number) => n(value, 'integer')" :height="220" partial />
          </template>
        </Panel>

        <Panel :title="t('usage.funnel.title')" :description="t('usage.funnel.description')">
          <Skeleton v-if="!report" class="h-72 w-full" />
          <Notice v-else-if="quiet" :icon="ChartColumn" :description="t('usage.quiet')" class="flex-1" />
          <Funnel v-else :steps="steps" />
        </Panel>

        <Panel class="@4xl:col-span-2" :title="t('usage.weekdays.title')" :description="t('usage.weekdays.description')">
          <Problem v-if="daily.isError.value && !daily.data.value" :error="daily.error.value" @retry="daily.refetch()" />
          <Skeleton v-else-if="!daily.data.value" class="h-64 w-full" />
          <Notice v-else-if="quiet || !calendar.length" :icon="ChartColumn" :description="t('usage.quiet')" class="flex-1" />
          <Rhythm v-else class="h-64" :items="calendar" grain="day" :measure="t('usage.measures.loaded')" />
        </Panel>

        <Panel v-if="hosts" :title="t('usage.hosts.title')" :description="t('usage.hosts.description')">
          <Notice v-if="web" :icon="DoorOpen" :description="t('usage.hosts.web')" class="flex-1" />
          <Problem v-else-if="harness.isError.value && !harness.data.value" :error="harness.error.value" @retry="harness.refetch()" />
          <Skeleton v-else-if="!harness.data.value" class="h-64 w-full" />
          <Notice v-else-if="!harnesses.length" :icon="ChartColumn" :description="t('usage.quiet')" class="flex-1" />
          <Donut v-else :parts="harnesses" pie />
        </Panel>

        <Panel :class="hosts ? '@4xl:col-span-2' : 'order-last @4xl:col-span-3'" :title="t('usage.breakdown.title')" :description="t(`usage.breakdown.notes.${by}`)" flush>
          <template #badges>
            <Badge variant="count">{{ n(rows.length, 'integer') }}</Badge>
          </template>
          <template #actions>
            <Tabs :model-value="by" @update:model-value="(value) => emit('update', { by: value as models.Breakdown })">
              <TabsList class="h-8">
                <TabsTrigger v-for="option in allowed" :key="option" :value="option" class="px-2.5 text-xs">
                  {{ t(`usage.by.${option}`) }}
                </TabsTrigger>
              </TabsList>
            </Tabs>
          </template>
          <div class="[&_tbody_tr]:relative">
            <DataTable :table="table" :loading="!report">
              <template #empty>
                <Problem v-if="usage.isError.value" :error="usage.error.value" @retry="usage.refetch()" />
                <Notice v-else :icon="ChartColumn" :description="t(by === 'group' ? 'usage.breakdown.groups' : 'usage.quiet')" />
              </template>
            </DataTable>
          </div>
        </Panel>

        <Panel :title="t('usage.mix.title')" :description="t(`usage.mix.notes.${by}`)">
          <Skeleton v-if="!report" class="h-60 w-full" />
          <Notice v-else-if="!mix.length" :icon="ChartColumn" :description="t('usage.quiet')" />
          <Donut v-else :parts="mix" :label="n(loads, 'compact')" :caption="t('usage.mix.caption')" />
        </Panel>
      </Board>

      <footer class="flex items-start gap-2 px-1 text-xs text-muted-foreground">
        <Info class="mt-px size-3.5 shrink-0" aria-hidden="true" />
        <p>
          {{ t('usage.basis') }}
          {{ stamp ? t('usage.asOfNote', { time: stamp }) : t('usage.pending') }}
        </p>
      </footer>
    </template>
  </div>
</template>
