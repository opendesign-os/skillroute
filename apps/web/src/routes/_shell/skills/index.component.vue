<script setup lang="ts">
import type { Series, Tile } from '@skillroute/components'
import { Activity, Archive, Boxes, FolderTree, Gauge, Power, Search, Shapes, Tags, Upload } from '@lucide/vue'
import { Badges, Board, Chart, columnHelper, DataTable, Donut, Enum, Notice, Page, Panel, Picker, Segments, Strip, useDataTable, useFacets } from '@skillroute/components'
import { useLabel, useOptions } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { router } from '@skillroute/queries'
import { Badge, Button, InputGroup, InputGroupAddon, InputGroupInput, Skeleton } from '@skillroute/shadcn'
import { Link } from '@tanstack/vue-router'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { Meter, Problem, Skill, Starter, Verdict } from '../../../components'
import { useDomains, useMe, useSearchParams, useSkills } from '../../../composables'
import { contains, label, short } from '../../../utils'

type Scope = { tier: models.Tier | 'all'; tab: models.Power }

const { search, update } = useSearchParams('/_shell/skills/')
const { t, n, d, locale } = useI18n()
const display = useLabel()
const domains = useDomains()
const { held } = useMe()
const facets = useFacets()
const catalog = useSkills()
const skills = computed(() => catalog.data.value ?? [])
const measured = computed(() => held('skills.stats.read'))
const usage = router.useGetUsage({ by: 'skill' }, { query: { staleTime: 5 * 60_000, enabled: measured } })
const loads = computed(() => new Map((usage.data.value?.rows ?? []).map((row) => [short(row.key), row.loaded])))

const prefixes = (uri: string) => {
  const parts = short(uri).split('/').slice(0, -1)
  return parts.map((_part, index) => parts.slice(0, index + 1).join('/'))
}

const han = /\p{Script=Han}/u
const preferred = (tags: string[]) => {
  const chinese = locale.value.startsWith('zh')
  return [...tags].sort((first, second) => Number(han.test(second) === chinese) - Number(han.test(first) === chinese))
}

const matches = (skill: models.ingest.Listing, { tier, tab }: Scope) =>
  (tier === 'all' || skill.availability?.tier === tier) && (tab === 'all' || skill.availability?.on === (tab === 'on'))

const column = columnHelper<models.ingest.Listing>()
const columns = computed(() => column.columns([
  column.accessor((row) => short(row.uri), {
    id: 'uri',
    header: () => t('term.skill'),
    cell: ({ row }) => h(Skill, { uri: row.original.uri }),
    filterFn: (row, id, prefix: string) => contains(prefix, row.getValue<string>(id)),
    getUniqueValues: (row) => prefixes(row.uri),
  }),
  column.accessor('description', {
    header: () => t('term.description'),
    cell: ({ getValue }) => h('span', { class: 'block max-w-72 truncate', title: getValue() }, getValue()),
    meta: { muted: true, from: '6xl' },
  }),
  column.accessor('domain', {
    header: () => t('term.domain'),
    cell: ({ getValue }) => (getValue() ? display('domain', getValue()) : '—'),
    filterFn: 'equals',
    enableGlobalFilter: false,
    meta: { from: '4xl' },
  }),
  column.accessor('tags', {
    header: () => t('term.tags'),
    cell: ({ getValue }) => h('span', { class: 'block max-w-56' }, h(Badges, { items: preferred(getValue()).map((tag) => ({ key: tag, label: tag })), limit: 2 })),
    filterFn: 'arrIncludesSome',
    getUniqueValues: (row) => row.tags,
    enableGlobalFilter: false,
    enableSorting: false,
    meta: { from: '5xl' },
  }),
  column.accessor('visibility', {
    header: () => t('term.visibility'),
    cell: ({ row }) =>
      h('span', { class: 'flex gap-1' }, [
        h(Enum, { kind: 'visibility', value: row.original.visibility }),
        row.original.requested ? h(Enum, { kind: 'visibility', value: 'requested', dot: true }) : null,
      ]),
    enableGlobalFilter: false,
  }),
  column.accessor('stable', {
    header: () => t('channel.stable'),
    cell: ({ row }) => (row.original.stable ? label({ id: row.original.stable, label: row.original.label }) : '—'),
    enableGlobalFilter: false,
    meta: { class: 'font-mono text-xs', from: '3xl' },
  }),
  column.accessor('status', {
    header: () => t('term.status'),
    cell: ({ row }) =>
      h('span', { class: 'flex flex-col items-start gap-1' }, [
        h(Enum, { kind: 'status', value: row.original.status, dot: true }),
        row.original.successor ? h('span', { class: 'text-xs whitespace-nowrap text-muted-foreground' }, t('skills.successor', { uri: short(row.original.successor) })) : null,
      ]),
    enableGlobalFilter: false,
    meta: { from: '2xl' },
  }),
  ...(held('skills.stats.read')
    ? [column.accessor((row) => loads.value.get(short(row.uri)) ?? 0, { id: 'loads', header: () => t('skills.loads'), cell: ({ getValue }) => h(Meter, { value: getValue(), total: usage.data.value?.total.loaded ?? 0 }), enableGlobalFilter: false, meta: { align: 'end', from: '3xl' } })]
    : []),
  column.accessor((row) => row.availability?.tier ?? '', {
    id: 'availability',
    header: () => t('term.availability'),
    cell: ({ row }) => h(Verdict, { verdict: row.original.availability, skill: row.original.uri }),
    filterFn: (row, _id, scope: Scope) => matches(row.original, scope),
    enableGlobalFilter: false,
    enableSorting: false,
  }),
]))

const globalFilter = computed({ get: () => search.value.q, set: (q: string) => update({ q }) })
const columnFilters = computed<Array<{ id: string; value: unknown }>>({
  get: () => {
    const { namespace, domain, tag, tier, tab } = search.value
    return [
      ...(namespace === 'all' ? [] : [{ id: 'uri', value: namespace }]),
      ...(domain === 'all' ? [] : [{ id: 'domain', value: domain }]),
      ...(tag === 'all' ? [] : [{ id: 'tags', value: [tag] }]),
      ...(tier === 'all' && tab === 'all' ? [] : [{ id: 'availability', value: { tier, tab } satisfies Scope }]),
    ]
  },
  set: (filters) => {
    const find = (id: string) => filters.find((filter) => filter.id === id)?.value
    const scope = find('availability') as Scope | undefined
    update({
      namespace: (find('uri') as string | undefined) ?? 'all',
      domain: (find('domain') as string | undefined) ?? 'all',
      tag: (find('tags') as string[] | undefined)?.[0] ?? 'all',
      tier: scope?.tier ?? 'all',
      tab: scope?.tab ?? 'all',
    })
  },
})

const table = useDataTable({ name: 'skills', columns, data: skills, globalFilter, columnFilters })
const count = computed(() => table.getFilteredRowModel().rows.length)

const options = (id: string, all: string, label?: (value: string) => string) => [{ value: 'all', label: all }, ...facets(table.getColumn(id), label)]
const namespaces = computed(() => options('uri', t('skills.namespaces')))
const fields = computed(() => options('domain', t('skills.domains'), (value) => display('domain', value)))
const tags = computed(() => options('tags', t('skills.tags')))
const tiers = useOptions('tier', ['required', 'enabled', 'optional', 'blocked'] as const)
const levels = computed(() => [{ value: 'all' as const, label: t('skills.tiers') }, ...tiers.value])

const tiles = computed<Tile[]>(() => {
  const all = skills.value
  const tally = <T extends string>(values: readonly T[], pick: (skill: models.ingest.Listing) => T | undefined, scope: string) =>
    values.map((value) => {
      const total = all.filter((skill) => pick(skill) === value).length
      return { label: t(`${scope}.${value}`), value: total, detail: n(total, 'integer') }
    })
  const on = all.filter((skill) => skill.availability?.on).length
  const deprecated = all.filter((skill) => skill.status === 'deprecated').length
  const visibility = tally(models.ingest.Listing.shape.visibility.options, (skill) => skill.visibility, 'visibility')
  const found = usage.data.value
  return [
    { label: t('skills.metrics.total'), icon: Boxes, value: n(all.length, 'integer'), detail: t('skills.metrics.totalNote', { public: visibility[0]!.detail, internal: visibility[1]!.detail }), parts: visibility },
    { label: t('skills.metrics.on'), icon: Power, value: n(on, 'integer'), detail: t('skills.metrics.onNote', { off: n(all.length - on, 'integer') }), parts: tally(models.Tier.options, (skill) => skill.availability?.tier, 'tier') },
    { label: t('skills.metrics.deprecated'), icon: Archive, value: n(deprecated, 'integer'), detail: t('skills.metrics.deprecatedNote', { active: n(all.length - deprecated, 'integer') }), parts: tally(models.ingest.Listing.shape.status.options, (skill) => skill.status, 'status') },
    ...(found
      ? [{
          label: t('skills.metrics.loads'),
          icon: Activity,
          value: n(found.total.loaded, 'integer'),
          detail: t('skills.metrics.loadsNote', { recommended: n(found.total.recommended, 'integer') }),
          parts: [
            { label: t('skills.metrics.adopted'), value: found.total.adopted, detail: n(found.total.adopted, 'integer') },
            { label: t('skills.metrics.direct'), value: Math.max(0, found.total.loaded - found.total.adopted), detail: n(Math.max(0, found.total.loaded - found.total.adopted), 'integer') },
          ],
        }]
      : []),
  ]
})

const points = computed(() => usage.data.value?.series ?? [])
const labels = computed(() => points.value.map((point) => d(new Date(point.start), 'day')))
const series = computed<Series[]>(() => [
  { key: 'loaded', label: t('skills.trend.loaded'), color: 'var(--chart-1)', mark: 'area', values: points.value.map((point) => point.loaded) },
  { key: 'recommended', label: t('skills.trend.recommended'), color: 'color-mix(in oklab, var(--chart-1) 35%, transparent)', mark: 'line', values: points.value.map((point) => point.recommended) },
])
const quiet = computed(() => points.value.every((point) => point.loaded + point.recommended === 0))

const mix = computed(() => domains(table.getFilteredRowModel().rows.map((row) => row.original.domain)))

const tabs = useOptions('skills.tabs', models.Power.options)
const segments = computed(() => {
  const rows = (table.getColumn('availability')?.getFacetedRowModel().rows ?? []).map((row) => row.original)
  return tabs.value.map((tab) => ({ ...tab, count: rows.filter((skill) => matches(skill, { tier: search.value.tier, tab: tab.value })).length }))
})
</script>

<template>
  <Page :title="t('skills.title')" :description="t('skills.description')">
    <template #actions>
      <Button size="sm" as-child>
        <Link to="/upload">
          <Upload />
          {{ t('skills.upload') }}
        </Link>
      </Button>
    </template>

    <template #filters>
      <InputGroup class="h-8 w-60">
        <InputGroupAddon>
          <Search />
        </InputGroupAddon>
        <InputGroupInput v-model="globalFilter" class="text-[13px]" :placeholder="t('skills.search')" :aria-label="t('skills.search')" />
      </InputGroup>
      <Picker :model-value="search.namespace" :options="namespaces" :label="t('term.namespace')" :icon="FolderTree" @update:model-value="(namespace) => update({ namespace })" />
      <Picker :model-value="search.domain" :options="fields" :label="t('term.domain')" :icon="Shapes" @update:model-value="(domain) => update({ domain })" />
      <Picker :model-value="search.tag" :options="tags" :label="t('term.tags')" :icon="Tags" @update:model-value="(tag) => update({ tag })" />
      <Picker :model-value="search.tier" :options="levels" :label="t('term.tier')" :icon="Gauge" @update:model-value="(tier) => update({ tier })" />
    </template>

    <Strip v-if="skills.length" :items="tiles" />

    <Board v-if="skills.length" class="xl:grid-cols-3">
      <Panel v-if="measured" class="xl:col-span-2" :title="t('skills.trend.title')" :description="t('skills.trend.description')">
        <Problem v-if="usage.isError.value" :error="usage.error.value" @retry="usage.refetch()" />
        <Skeleton v-else-if="!usage.data.value" class="h-60 w-full" />
        <Notice v-else-if="quiet" :icon="Activity" :description="t('skills.trend.empty')" class="flex-1" />
        <Chart v-else :labels="labels" :titles="labels" :series="series" :format="(value) => n(value, 'integer')" :height="220" partial />
      </Panel>
      <Panel :class="measured ? undefined : 'xl:col-span-3'" :title="t('skills.mix.title')" :description="t('skills.mix.description')">
        <Notice v-if="!mix.length" :icon="Shapes" :description="t('skills.mix.empty')" class="flex-1" />
        <Donut v-else :parts="mix" pie />
      </Panel>
    </Board>

    <Panel :title="t(`skills.tabs.${search.tab}`)" :description="t(`skills.notes.${search.tab}`)" flush>
      <template #badges>
        <Badge v-if="count" variant="count">{{ t('skills.count', { n: count }, count) }}</Badge>
      </template>
      <DataTable :table="table" :loading="catalog.isPending.value">
        <template #filters>
          <Segments :model-value="search.tab" :options="segments" @update:model-value="(tab) => update({ tab })" />
        </template>
        <template #empty>
          <Problem v-if="catalog.isError.value" :error="catalog.error.value" @retry="catalog.refetch()" />
          <Starter v-else />
        </template>
      </DataTable>
    </Panel>
  </Page>
</template>
