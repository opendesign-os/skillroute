<script setup lang="ts">
import { Boxes, FolderTree, Gauge, Search, Shapes, Tags, Upload } from '@lucide/vue'
import { Badges, columnHelper, DataTable, Enum, Notice, Page, Panel, Picker, Segments, useDataTable, useFacets } from '@skillroute/components'
import { useOptions } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { router } from '@skillroute/queries'
import { Button, InputGroup, InputGroupAddon, InputGroupInput } from '@skillroute/shadcn'
import { Link } from '@tanstack/vue-router'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { Problem, Uri, Verdict } from '../../../components'
import { useMe, useSearchParams, useSkills } from '../../../composables'
import { contains, label, short } from '../../../utils'

type Scope = { tier: models.Tier | 'all'; tab: models.Power }

const { search, update } = useSearchParams('/_shell/skills/')
const { t, n } = useI18n()
const { held } = useMe()
const facets = useFacets()
const catalog = useSkills()
const skills = computed(() => catalog.data.value ?? [])
const usage = router.useGetUsage({ by: 'skill' }, { query: { staleTime: 5 * 60_000, enabled: () => held('skills.stats.read') } })
const loads = computed(() => new Map((usage.data.value?.rows ?? []).map((row) => [short(row.key), row.loaded])))

const prefixes = (uri: string) => {
  const parts = short(uri).split('/').slice(0, -1)
  return parts.map((_part, index) => parts.slice(0, index + 1).join('/'))
}

const matches = (skill: models.ingest.Listing, { tier, tab }: Scope) =>
  (tier === 'all' || skill.availability?.tier === tier) && (tab === 'all' || skill.availability?.on === (tab === 'on'))

const column = columnHelper<models.ingest.Listing>()
const columns = computed(() => column.columns([
  column.accessor((row) => short(row.uri), {
    id: 'uri',
    header: () => t('term.skill'),
    cell: ({ row }) =>
      h('span', { class: 'flex min-w-0 items-center gap-1.5' }, [
        h(Uri, { uri: row.original.uri }),
        row.original.listed ? null : h(Enum, { kind: 'status', value: 'unlisted' }),
      ]),
    filterFn: (row, id, prefix: string) => contains(prefix, row.getValue<string>(id)),
    getUniqueValues: (row) => prefixes(row.uri),
  }),
  column.accessor('description', {
    header: () => t('term.description'),
    cell: ({ getValue }) => h('span', { class: 'block max-w-72 truncate', title: getValue() }, getValue()),
    meta: { muted: true, from: '6xl' },
  }),
  column.accessor('domain', { header: () => t('term.domain'), filterFn: 'equals', enableGlobalFilter: false, meta: { from: '4xl' } }),
  column.accessor('tags', {
    header: () => t('term.tags'),
    cell: ({ getValue }) => h(Badges, { items: getValue().map((tag) => ({ key: tag, label: tag })) }),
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
  ...(held('skills.stats.read') ? [column.accessor((row) => loads.value.get(short(row.uri)) ?? 0, { id: 'loads', header: () => t('skills.loads'), cell: ({ getValue }) => n(getValue(), 'integer'), enableGlobalFilter: false, meta: { align: 'end', from: '3xl' } })] : []),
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

const options = (id: string, all: string) => [{ value: 'all', label: all }, ...facets(table.getColumn(id))]
const namespaces = computed(() => options('uri', t('skills.namespaces')))
const domains = computed(() => options('domain', t('skills.domains')))
const tags = computed(() => options('tags', t('skills.tags')))
const tiers = useOptions('tier', ['required', 'enabled', 'optional', 'blocked'] as const)
const levels = computed(() => [{ value: 'all' as const, label: t('skills.tiers') }, ...tiers.value])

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
      <Picker :model-value="search.domain" :options="domains" :label="t('term.domain')" :icon="Shapes" @update:model-value="(domain) => update({ domain })" />
      <Picker :model-value="search.tag" :options="tags" :label="t('term.tags')" :icon="Tags" @update:model-value="(tag) => update({ tag })" />
      <Picker :model-value="search.tier" :options="levels" :label="t('term.tier')" :icon="Gauge" @update:model-value="(tier) => update({ tier })" />
    </template>

    <Panel :title="t(`skills.tabs.${search.tab}`)" :description="t(`skills.notes.${search.tab}`)" flush>
      <DataTable :table="table" :loading="catalog.isPending.value">
        <template #filters>
          <Segments :model-value="search.tab" :options="segments" @update:model-value="(tab) => update({ tab })" />
        </template>
        <template #empty>
          <Problem v-if="catalog.isError.value" :error="catalog.error.value" @retry="catalog.refetch()" />
          <Notice v-else :icon="Boxes" :title="t('skills.first')" :description="t('skills.firstNote')" class="border-0 bg-transparent p-4 shadow-none md:p-4">
            <Button variant="outline" size="sm" as-child>
              <Link to="/upload">
                <Upload />
                {{ t('skills.upload') }}
              </Link>
            </Button>
          </Notice>
        </template>
      </DataTable>
    </Panel>
  </Page>
</template>
