<script setup lang="ts">
import type { Change, Series, Tile } from '@skillroute/components'
import type { Component } from 'vue'
import { Activity as Pulse, ArrowDownToLine, ArrowRight, Boxes, Check, ClipboardCheck, Copy, Flag, GitBranch, Globe, HeartPulse, History, KeyRound, MoveRight, Sparkles, Swords, TextCursorInput, ToggleLeft, ToggleRight, Trash2, Undo2, Upload, VolumeX } from '@lucide/vue'
import { Chart, columnHelper, DataTable, Delta, Donut, Notice, Page, Panel, Spark, Strip, Ticker, useDataTable } from '@skillroute/components'
import { useLabel, useTime } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { ingest, router } from '@skillroute/queries'
import { Badge, Button, Item, ItemActions, ItemContent, ItemDescription, ItemGroup, ItemMedia, ItemTitle, Progress, Skeleton, Tabs, TabsList, TabsTrigger } from '@skillroute/shadcn'
import { useQueries } from '@tanstack/vue-query'
import { Link, linkOptions } from '@tanstack/vue-router'
import { useStorage } from '@vueuse/core'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { Meter, Problem, Rhythm, Skill, Starter } from '../../components'
import { useCatalog, useDirectory, useDomains, useMe, useSearchParams } from '../../composables'
import { account, digest, short } from '../../utils'
import { gates, useQueue } from './-components'

const { t, n, d } = useI18n()
const access = useMe()
const { search, update } = useSearchParams('/_shell/')
const { skills, diagnoses, find } = useCatalog()
const domains = useDomains()
const queue = useQueue()

const days = { '7d': 7, '30d': 30, '90d': 90 } as const
const allowed = computed(() => gates.usage!(access))
const params = computed(() => ({
  since: new Date(Date.now() - days[search.value.period] * 86_400_000).toISOString(),
  bucket: search.value.period === '90d' ? ('week' as const) : ('day' as const),
  by: 'skill' as const,
}))
const usage = router.useGetUsage(params, { query: { enabled: allowed, staleTime: 5 * 60_000 } })

const hour = new Date().getHours()
const greeting = computed(() => {
  const profile = account.value?.profile
  return t(`overview.greeting.${hour < 12 ? 'morning' : hour < 18 ? 'afternoon' : 'evening'}`, { name: profile?.name ?? profile?.preferred_username ?? '' })
})
const waiting = computed(() => queue.value.versions.length + queue.value.visibility.length + queue.value.decisions.length)
const description = computed(() => `${d(new Date(), 'date')} · ${t('overview.summary', { n: waiting.value }, waiting.value)}`)

const listings = computed(() => skills.data.value ?? [])

const address = computed(() => access.tenant.value?.address ?? '')
const hidden = useStorage('skillroute.onboarding', false)
const guiding = computed(() => !hidden.value && Boolean(address.value) && access.covers('iam.settings.write', address.value))
const settings = ingest.useListSettings(() => encodeURIComponent(address.value), { query: { enabled: guiding } })
const rules = ingest.useListAvailability({ query: { enabled: guiding } })
const { members } = useDirectory()
const steps = computed(() => [
  { key: 'connect', done: Boolean(usage.data.value && usage.data.value.total.candidates + usage.data.value.total.loaded > 0), link: linkOptions({ to: '/account' }) },
  { key: 'upload', done: listings.value.some((skill) => short(skill.uri).startsWith(`${address.value}/`)), link: linkOptions({ to: '/upload' }) },
  { key: 'review', done: Boolean(settings.data.value?.settings.some((item) => item.name === 'skills.review' && item.node_id === access.tenant.value?.id)), link: linkOptions({ to: '/namespaces' }) },
  { key: 'invite', done: (members.data.value?.length ?? 0) > 1, link: linkOptions({ to: '/members' }) },
  { key: 'availability', done: (rules.data.value?.rules.length ?? 0) > 0, link: linkOptions({ to: '/availability' }) },
] as const)
const finished = computed(() => steps.value.filter((step) => step.done).length)
const current = computed(() => steps.value.findIndex((step) => !step.done))
const onboarding = computed(() => guiding.value && finished.value < steps.value.length)
const count = (symptom: models.Symptom) => diagnoses.value.filter((item) => item.symptom === symptom).length

const tiles = computed<Tile[]>(() => {
  const on = listings.value.filter((skill) => skill.availability?.on).length
  const { versions, visibility, decisions, mine } = queue.value
  return [
    {
      label: t('overview.metrics.skills'),
      icon: Boxes,
      value: n(listings.value.length, 'integer'),
      detail: t('overview.metrics.skillsNote', { on: n(on, 'integer') }),
      link: linkOptions({ to: '/skills' }),
      parts: models.ingest.Listing.shape.visibility.options.map((value) => {
        const total = listings.value.filter((skill) => skill.visibility === value).length
        return { label: t(`visibility.${value}`), value: total, detail: n(total, 'integer') }
      }),
    },
    {
      label: t('overview.metrics.reviews'),
      icon: ClipboardCheck,
      value: n(versions.length + visibility.length, 'integer'),
      detail: t('overview.metrics.reviewsNote', { versions: n(versions.length, 'integer'), visibility: n(visibility.length, 'integer') }),
      link: gates.reviews!(access) ? linkOptions({ to: '/reviews' }) : undefined,
      parts: [
        { label: t('shell.inbox.tabs.versions'), value: versions.length, detail: n(versions.length, 'integer') },
        { label: t('shell.inbox.tabs.visibility'), value: visibility.length, detail: n(visibility.length, 'integer') },
      ],
    },
    {
      label: t('overview.metrics.requests'),
      icon: KeyRound,
      value: n(decisions.length, 'integer'),
      detail: t('overview.metrics.requestsNote', { mine: n(mine.length, 'integer') }),
      link: linkOptions({ to: '/requests' }),
      parts: [
        { label: t('shell.inbox.tabs.decisions'), value: decisions.length, detail: n(decisions.length, 'integer') },
        { label: t('requests.tabs.mine'), value: mine.length, detail: n(mine.length, 'integer') },
      ],
    },
    {
      label: t('overview.metrics.health'),
      icon: HeartPulse,
      value: n(diagnoses.value.length, 'integer'),
      detail: t('overview.metrics.healthNote', { silent: n(count('silent'), 'integer') }),
      link: gates.health!(access) ? linkOptions({ to: '/health' }) : undefined,
      parts: models.Symptom.options.map((symptom) => ({ label: t(`health.tabs.${symptom}`), value: count(symptom), detail: n(count(symptom), 'integer') })),
    },
  ]
})

const report = computed(() => usage.data.value)
const ratio = (part: number, whole: number) => (whole ? part / whole : 0)
const change = (current: number, before: number, rate = false): Change => {
  const delta = current - before
  const text = rate ? n(delta, 'delta') : before ? n(delta / before, 'delta') : n(delta, 'signed')
  return { text, direction: delta > 0 ? 'up' : delta < 0 ? 'down' : 'flat', tone: delta > 0 ? 'good' : delta < 0 ? 'bad' : 'neutral' }
}
const figures = computed(() => {
  const found = report.value
  if (!found) return []
  const { total, previous } = found
  const adoption = [ratio(total.adopted, total.recommended), ratio(previous.adopted, previous.recommended)] as const
  const helpful = [ratio(total.helpful, total.helpful + total.unhelpful), ratio(previous.helpful, previous.helpful + previous.unhelpful)] as const
  const intensity = [ratio(total.loaded, total.members), ratio(previous.loaded, previous.members)] as const
  const reach = [ratio(total.recommended, total.candidates), ratio(previous.recommended, previous.candidates)] as const
  return [
    { key: 'adoption', value: n(adoption[0], 'precise'), change: change(adoption[0], adoption[1], true) },
    { key: 'helpful', value: n(helpful[0], 'precise'), change: change(helpful[0], helpful[1], true) },
    { key: 'intensity', value: n(intensity[0], 'decimal'), change: change(intensity[0], intensity[1]) },
    { key: 'reach', value: n(reach[0], 'precise'), change: change(reach[0], reach[1], true) },
  ]
})

const ticker = computed<Tile[]>(() => {
  const found = report.value
  if (!found) return []
  const { total, previous, series: points } = found
  const measures = [
    { key: 'candidates', pick: (counts: models.router.Counts) => counts.candidates },
    { key: 'recommended', pick: (counts: models.router.Counts) => counts.recommended },
    { key: 'adopted', pick: (counts: models.router.Counts) => counts.adopted },
    { key: 'read', pick: (counts: models.router.Counts) => counts.read },
    { key: 'members', pick: (counts: models.router.Counts) => counts.members },
    { key: 'feedback', pick: (counts: models.router.Counts) => counts.helpful + counts.unhelpful },
  ] as const
  return measures.map((measure) => ({
    label: t(`overview.ticker.${measure.key}`),
    value: n(measure.pick(total), 'integer'),
    change: change(measure.pick(total), measure.pick(previous)),
    trend: points.map((point) => measure.pick(point)),
    mark: measure.key === 'members' ? 'dots' : undefined,
  }))
})
const labels = computed(() => (report.value?.series ?? []).map((point) => d(new Date(point.start), 'day')))
const series = computed<Series[]>(() => {
  const points = report.value?.series ?? []
  return [
    { key: 'loaded', label: t('overview.trend.loaded'), color: 'var(--chart-1)', mark: 'area', values: points.map((point) => point.loaded) },
    { key: 'recommended', label: t('overview.trend.recommended'), color: 'color-mix(in oklab, var(--chart-1) 35%, transparent)', mark: 'line', values: points.map((point) => point.recommended) },
  ]
})
const quiet = computed(() => Boolean(report.value) && report.value!.total.candidates + report.value!.total.loaded + report.value!.total.read === 0)

const mix = computed(() => domains(listings.value.map((skill) => skill.domain)))

const leaders = computed(() => [...(report.value?.rows ?? [])].sort((a, b) => b.loaded - a.loaded).slice(0, 6))
const weekly = computed(() => new Date(Date.now() - 7 * 86_400_000).toISOString())
const histories = useQueries({
  queries: computed(() => leaders.value.map((row) => router.getGetUsageQueryOptions({ skill_uri: row.key, since: weekly.value, bucket: 'day' }, { query: { staleTime: 5 * 60_000 } }))),
})
const top = computed(() =>
  leaders.value.map((row, index) => {
    const history = histories.value[index]?.data
    return {
      ...row,
      adoption: ratio(row.adopted, row.recommended),
      week: history ? change(history.total.loaded, history.previous.loaded) : undefined,
      trend: history?.series.map((point) => point.loaded) ?? [],
    }
  }),
)

type Leader = (typeof top.value)[number]
const column = columnHelper<Leader>()
const columns = computed(() =>
  column.columns([
    column.accessor('key', { header: () => t('overview.top.skill'), cell: ({ row }) => h(Skill, { uri: row.original.key, domain: find(row.original.key)?.domain }), enableSorting: false }),
    column.accessor('recommended', { header: () => t('overview.ticker.recommended'), cell: ({ getValue }) => n(getValue(), 'integer'), meta: { align: 'end', from: '3xl' } }),
    column.display({ id: 'week', header: () => t('overview.top.week'), cell: ({ row }) => (row.original.week ? h(Delta, { change: row.original.week }) : '—'), meta: { align: 'end', from: '2xl' } }),
    column.display({ id: 'days', header: () => t('overview.top.days'), cell: ({ row }) => (row.original.trend.length > 1 ? h(Spark, { values: row.original.trend, mark: 'area', height: 24, class: 'w-24' }) : '—'), meta: { from: '3xl' } }),
    column.accessor('adoption', { header: () => t('overview.trend.adoption'), cell: ({ getValue }) => h(Badge, { variant: getValue() >= 0.5 ? 'green' : getValue() > 0 ? 'orange' : 'gray', class: 'tabular-nums' }, () => n(getValue(), 'percent')), meta: { align: 'end' } }),
    column.accessor('loaded', { header: () => t('overview.top.share'), cell: ({ row }) => h(Meter, { value: row.original.loaded, total: report.value?.total.loaded ?? 0 }), meta: { align: 'end' } }),
  ]),
)
const table = useDataTable({ columns, data: top })

const traced = computed(() => gates.calls!(access))
const time = useTime()
const display = useLabel()
const feed = router.useListEvents({ order: 'desc', limit: 5 }, { query: { staleTime: 60_000 } })
const looks: Record<string, { icon: Component; tone: string }> = {
  channel: { icon: GitBranch, tone: 'bg-tone-green text-tone-green-foreground' },
  yank: { icon: ArrowDownToLine, tone: 'bg-tone-orange text-tone-orange-foreground' },
  revoke: { icon: Undo2, tone: 'bg-tone-red text-tone-red-foreground' },
  delete: { icon: Trash2, tone: 'bg-tone-red text-tone-red-foreground' },
  move: { icon: MoveRight, tone: 'bg-tone-blue text-tone-blue-foreground' },
  visibility: { icon: Globe, tone: 'bg-tone-blue text-tone-blue-foreground' },
  status: { icon: Flag, tone: 'bg-tone-orange text-tone-orange-foreground' },
  derive: { icon: Sparkles, tone: 'bg-tone-gray text-tone-gray-foreground' },
  availability: { icon: ToggleRight, tone: 'bg-tone-green text-tone-green-foreground' },
}
const changes = computed(() =>
  (feed.data.value?.events ?? []).map((event) => ({
    ...event,
    look: looks[event.action] ?? { icon: History, tone: 'bg-tone-gray text-tone-gray-foreground' },
    link: event.uri ? linkOptions({ to: '/skills/$skill', params: { skill: short(event.uri) }, search: { tab: 'history' } }) : linkOptions({ to: '/availability' }),
  })),
)

const span = () => {
  const until = Math.ceil(Date.now() / 60_000) * 60_000
  return { since: new Date(until - 7 * 86_400_000).toISOString(), until: new Date(until).toISOString() }
}
const facets = router.useListCallFacets(span, { query: { enabled: traced, staleTime: 5 * 60_000 } })
const rhythm = computed(() => (facets.data.value?.histogram ?? []).map((item) => ({ at: item.start, count: item.count })))

const glyphs: Record<models.Symptom, Component> = { silent: VolumeX, short: TextCursorInput, rivals: Swords, duplicates: Copy }

const insights = computed(() => {
  const reviews = queue.value.versions.length + queue.value.visibility.length
  const off = listings.value.filter((skill) => skill.availability && !skill.availability.on).length
  return [
    ...(reviews ? [{ key: 'reviews', icon: ClipboardCheck, tone: 'bg-tone-blue text-tone-blue-foreground', title: t('overview.insights.reviews', { n: reviews }, reviews), note: t('overview.insights.reviewsNote'), link: linkOptions({ to: '/reviews' }) }] : []),
    ...(queue.value.decisions.length
      ? [{ key: 'requests', icon: KeyRound, tone: 'bg-tone-green text-tone-green-foreground', title: t('overview.insights.requests', { n: queue.value.decisions.length }, queue.value.decisions.length), note: t('overview.insights.requestsNote'), link: linkOptions({ to: '/requests' }) }]
      : []),
    ...models.Symptom.options
      .filter((symptom) => count(symptom))
      .map((symptom) => ({
        key: symptom,
        icon: glyphs[symptom],
        tone: 'bg-tone-orange text-tone-orange-foreground',
        title: t(`overview.insights.${symptom}`, { n: count(symptom) }, count(symptom)),
        note: t(`health.suggestions.${symptom}`),
        link: linkOptions({ to: '/health', search: { tab: symptom } }),
      })),
    ...(off ? [{ key: 'off', icon: ToggleLeft, tone: 'bg-tone-gray text-tone-gray-foreground', title: t('overview.insights.off', { n: off }, off), note: t('overview.insights.offNote'), link: linkOptions({ to: '/skills', search: { tab: 'off' } }) }] : []),
  ]
})
</script>

<template>
  <Page :title="greeting" :description="description">
    <template #actions>
      <Tabs v-if="allowed" :model-value="search.period" @update:model-value="(period) => update({ period: period as models.Period })">
        <TabsList class="h-8">
          <TabsTrigger v-for="period in models.Period.options" :key="period" :value="period" class="px-2.5 text-xs data-[state=active]:bg-primary data-[state=active]:text-primary-foreground">
            {{ t(`overview.periods.${period}`) }}
          </TabsTrigger>
        </TabsList>
      </Tabs>
      <Button v-if="gates.upload!(access)" size="sm" as-child>
        <Link to="/upload">
          <Upload />
          {{ t('shell.quick.upload') }}
        </Link>
      </Button>
    </template>
    <Problem v-if="skills.isError.value" :error="skills.error.value" class="rounded-xl bg-card shadow-card" @retry="skills.refetch()" />
    <Starter v-else-if="skills.isSuccess.value && !listings.length" card />
    <template v-else>
      <Panel v-if="onboarding" :title="t('overview.start.title')" :description="t('overview.start.description')">
        <template #badges>
          <Badge variant="green" class="tabular-nums">{{ finished }}/{{ steps.length }}</Badge>
        </template>
        <template #actions>
          <Button variant="ghost" size="xs" class="text-muted-foreground" @click="hidden = true">
            {{ t('overview.start.hide') }}
          </Button>
        </template>
        <Progress :model-value="(finished / steps.length) * 100" class="h-1.5 [&>[data-slot=progress-indicator]]:bg-good" :aria-label="t('overview.start.title')" />
        <ItemGroup class="grid gap-2 sm:grid-cols-2 xl:grid-cols-5">
          <Item v-for="(step, index) in steps" :key="step.key" variant="outline" size="sm" class="items-start" :class="step.done && 'bg-tone-green/40'" as-child>
            <Link v-bind="step.link">
              <ItemMedia class="grid size-6 place-items-center rounded-full text-xs font-semibold" :class="step.done ? 'bg-good text-white' : 'bg-muted text-muted-foreground'">
                <Check v-if="step.done" class="size-3.5" />
                <template v-else>{{ index + 1 }}</template>
              </ItemMedia>
              <ItemContent class="gap-0.5">
                <ItemTitle class="text-[13px]" :class="step.done && 'text-muted-foreground line-through'">{{ t(`overview.start.steps.${step.key}.title`) }}</ItemTitle>
                <ItemDescription class="text-xs">{{ t(`overview.start.steps.${step.key}.note`) }}</ItemDescription>
                <Badge v-if="index === current" variant="blue" dot class="mt-1">{{ t('overview.start.now') }}</Badge>
              </ItemContent>
            </Link>
          </Item>
        </ItemGroup>
      </Panel>

      <Ticker v-if="allowed && ticker.length" :items="ticker" />
      <Strip :items="tiles" />

      <div class="grid gap-4 xl:grid-cols-3">
        <Panel v-if="allowed" class="xl:col-span-2" :title="t('overview.trend.title')" :description="t('overview.trend.description')">
          <Problem v-if="usage.error.value" :error="usage.error.value" @retry="usage.refetch()" />
          <Skeleton v-else-if="!report" class="h-72 w-full" />
          <template v-else>
            <div class="flex flex-wrap items-end gap-x-3 gap-y-1">
              <div>
                <p class="text-xs text-muted-foreground">
                  {{ t('overview.trend.loaded') }}
                </p>
                <p class="text-[32px] leading-tight font-semibold tracking-tight tabular-nums">
                  {{ n(report.total.loaded, 'integer') }}
                </p>
              </div>
              <Delta :change="change(report.total.loaded, report.previous.loaded)" class="mb-2" />
            </div>
            <dl class="grid grid-cols-2 gap-y-3 border-y py-3 md:grid-cols-4 md:divide-x">
              <div v-for="figure in figures" :key="figure.key" class="min-w-0 px-0 md:px-4 md:first:pl-0">
                <dt class="truncate text-xs text-muted-foreground">
                  {{ t(`overview.trend.${figure.key}`) }}
                </dt>
                <dd class="mt-1 flex items-center gap-2">
                  <span class="text-lg font-semibold tabular-nums">{{ figure.value }}</span>
                  <Delta :change="figure.change" />
                </dd>
              </div>
            </dl>
            <Notice v-if="quiet" :description="t('overview.trend.empty')" />
            <Chart v-else :labels="labels" :titles="labels" :series="series" :format="(value) => n(value, 'integer')" :height="220" partial />
          </template>
        </Panel>

        <Panel :title="t('overview.mix.title')" :description="t('overview.mix.description')">
          <Skeleton v-if="!skills.data.value" class="h-72 w-full" />
          <Donut v-else :parts="mix" :label="n(listings.length, 'integer')" :caption="t('overview.mix.caption')" />
        </Panel>

        <Panel v-if="allowed" class="xl:col-span-2" :title="t('overview.top.title')" :description="t('overview.top.description')" flush>
          <template #badges>
            <Badge v-if="top.length" variant="count">{{ t('overview.top.count', { n: top.length }, top.length) }}</Badge>
          </template>
          <template #actions>
            <Button variant="ghost" size="xs" class="text-muted-foreground" as-child>
              <Link to="/usage">
                {{ t('overview.top.all') }}
                <ArrowRight />
              </Link>
            </Button>
          </template>
          <DataTable :table="table" :loading="!report">
            <template #empty>
              <Notice :description="t('overview.trend.empty')" />
            </template>
          </DataTable>
        </Panel>

        <Panel :title="t('overview.insights.title')" :description="t('overview.insights.description')">
          <template #badges>
            <Badge v-if="insights.length" variant="count">{{ n(insights.length, 'integer') }}</Badge>
          </template>
          <Notice v-if="!insights.length" :icon="HeartPulse" :description="t('overview.insights.fine')" />
          <ItemGroup v-else class="gap-2.5">
            <Item v-for="item in insights" :key="item.key" variant="outline" size="sm" class="group items-start" as-child>
              <Link v-bind="item.link">
                <ItemMedia variant="icon" class="size-8 rounded-lg border-0" :class="item.tone">
                  <component :is="item.icon" />
                </ItemMedia>
                <ItemContent class="gap-0.5">
                  <ItemTitle class="text-[13px]">{{ item.title }}</ItemTitle>
                  <ItemDescription class="text-xs">{{ item.note }}</ItemDescription>
                </ItemContent>
                <ItemActions class="self-center text-xs font-medium">
                  {{ t('overview.insights.open') }}
                  <ArrowRight class="size-3 transition-transform group-hover:translate-x-0.5" />
                </ItemActions>
              </Link>
            </Item>
          </ItemGroup>
        </Panel>

        <Panel v-if="traced" class="xl:col-span-2" :title="t('overview.activity.title')" :description="t('overview.activity.description')">
          <template #badges>
            <Badge variant="count"><Pulse class="size-3" />{{ n((facets.data.value?.histogram ?? []).reduce((sum, item) => sum + item.count, 0), 'integer') }}</Badge>
          </template>
          <Skeleton v-if="facets.isPending.value" class="h-56 w-full" />
          <Rhythm v-else class="h-64" :items="rhythm" :measure="t('overview.activity.measure')" />
        </Panel>

        <Panel :class="!traced && 'xl:col-span-3'" :title="t('overview.changes.title')" :description="t('overview.changes.description')">
          <Skeleton v-if="feed.isPending.value" class="h-56 w-full" />
          <Notice v-else-if="!changes.length" :icon="History" :description="t('overview.changes.empty')" />
          <ItemGroup v-else class="gap-0.5">
            <Item v-for="change in changes" :key="change.id" size="sm" class="px-2 py-2" as-child>
              <Link v-bind="change.link">
                <ItemMedia variant="icon" class="size-8 rounded-lg border-0" :class="change.look.tone">
                  <component :is="change.look.icon" />
                </ItemMedia>
                <ItemContent class="min-w-0 gap-0.5">
                  <ItemTitle class="w-full truncate text-[13px]">{{ display('change', change.action) }}</ItemTitle>
                  <ItemDescription class="truncate text-xs">{{ change.uri ? [short(change.uri), change.version && digest(change.version)].filter(Boolean).join(' · ') : t('overview.changes.tenant') }}</ItemDescription>
                </ItemContent>
                <ItemActions class="shrink-0 text-xs text-muted-foreground">{{ time(change.created_at) }}</ItemActions>
              </Link>
            </Item>
          </ItemGroup>
        </Panel>
      </div>
    </template>
  </Page>
</template>
