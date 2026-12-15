<script setup lang="ts">
import type { Listing } from '@skillroute/models/ingest'
import { FolderTree, Search, Shapes, Tags, Upload } from '@lucide/vue'
import { Badges, columnHelper, DataTable, Enum, Page, Panel, Picker, Strip, useDataTable, useFacets } from '@skillroute/components'
import { Button } from '@skillroute/shadcn/components/button'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@skillroute/shadcn/components/input-group'
import { Link } from '@tanstack/vue-router'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { Uri } from '../../../components'
import { useSearchParams, useSkills } from '../../../composables'
import { short, versionOf, within } from '../../../utils'

const { search, update } = useSearchParams('/_shell/skills/')
const { t, n } = useI18n()
const facets = useFacets()

const catalog = useSkills()
const skills = computed(() => catalog.data.value ?? [])

const prefixes = (uri: string) => {
  const parts = short(uri).split('/').slice(0, -1)
  return parts.map((_part, index) => parts.slice(0, index + 1).join('/'))
}

const column = columnHelper<Listing>()
const columns = column.columns([
  column.accessor((row) => short(row.uri), {
    id: 'uri',
    header: () => t('term.skill'),
    cell: ({ row }) => h(Uri, { uri: row.original.uri }),
    filterFn: (row, id, prefix: string) => within(row.getValue<string>(id), prefix),
    getUniqueValues: (row) => prefixes(row.uri),
  }),
  column.accessor('description', {
    header: () => t('term.description'),
    cell: ({ getValue }) => h('span', { class: 'block max-w-64 truncate', title: getValue() }, getValue()),
    meta: { muted: true, from: '6xl' },
  }),
  column.accessor('domain', { header: () => t('term.domain'), filterFn: 'equals', enableGlobalFilter: false, meta: { from: '4xl' } }),
  column.accessor('tags', {
    header: () => t('term.tags'),
    cell: ({ getValue }) => h(Badges, { items: getValue().map((tag) => ({ key: tag, label: tag })) }),
    filterFn: 'arrIncludesSome',
    getUniqueValues: (row) => row.tags,
    enableGlobalFilter: false,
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
    cell: ({ row }) => (row.original.stable ? versionOf({ id: row.original.stable, label: row.original.label }) : '—'),
    enableGlobalFilter: false,
    meta: { class: 'font-mono text-xs', from: '3xl' },
  }),
  column.accessor('status', {
    header: () => t('term.status'),
    cell: ({ row }) =>
      h('span', { class: 'flex flex-col items-start gap-1' }, [
        h('span', { class: 'flex items-center gap-1.5' }, [
          h(Enum, { kind: 'status', value: row.original.status, dot: true }),
          row.original.listed ? null : h(Enum, { kind: 'status', value: 'unlisted' }),
        ]),
        row.original.successor ? h('span', { class: 'text-xs whitespace-nowrap text-muted-foreground' }, t('status.successor', { uri: short(row.original.successor) })) : null,
      ]),
    enableGlobalFilter: false,
  }),
])

const globalFilter = computed({ get: () => search.value.q, set: (q: string) => update({ q }) })
const columnFilters = computed<Array<{ id: string; value: unknown }>>({
  get: () => {
    const { namespace, domain, tag } = search.value
    return [
      ...(namespace === 'all' ? [] : [{ id: 'uri', value: namespace }]),
      ...(domain === 'all' ? [] : [{ id: 'domain', value: domain }]),
      ...(tag === 'all' ? [] : [{ id: 'tags', value: [tag] }]),
    ]
  },
  set: (filters) => {
    const find = (id: string) => filters.find((filter) => filter.id === id)?.value
    update({
      namespace: (find('uri') as string | undefined) ?? 'all',
      domain: (find('domain') as string | undefined) ?? 'all',
      tag: (find('tags') as string[] | undefined)?.[0] ?? 'all',
    })
  },
})

const table = useDataTable({ name: 'skills', columns, data: skills, globalFilter, columnFilters })

const options = (id: string, all: string) => [{ value: 'all', label: all }, ...facets(table.getColumn(id))]
const namespaces = computed(() => options('uri', t('namespaces.all')))
const domains = computed(() => options('domain', t('skills.domains')))
const tags = computed(() => options('tags', t('skills.tags')))

const rows = computed(() => table.getFilteredRowModel().rows.map((row) => row.original))

const metrics = computed(() => [
  { label: t('skills.metrics.total'), value: n(rows.value.length, 'integer') },
  { label: t('skills.metrics.active'), value: n(rows.value.filter((skill) => skill.status === 'active').length, 'integer') },
  { label: t('skills.metrics.deprecated'), value: n(rows.value.filter((skill) => skill.status === 'deprecated').length, 'integer') },
  { label: t('skills.metrics.requested'), value: n(rows.value.filter((skill) => skill.requested).length, 'integer') },
])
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
      <InputGroup class="h-8 w-56">
        <InputGroupAddon>
          <Search />
        </InputGroupAddon>
        <InputGroupInput v-model="globalFilter" class="text-[13px]" :placeholder="t('skills.search')" :aria-label="t('skills.search')" />
      </InputGroup>
      <Picker :model-value="search.namespace" :options="namespaces" :label="t('term.namespace')" :icon="FolderTree" @update:model-value="(namespace) => update({ namespace })" />
      <Picker :model-value="search.domain" :options="domains" :label="t('term.domain')" :icon="Shapes" @update:model-value="(domain) => update({ domain })" />
      <Picker :model-value="search.tag" :options="tags" :label="t('term.tags')" :icon="Tags" @update:model-value="(tag) => update({ tag })" />
    </template>

    <Strip :items="metrics" />

    <Panel :title="t('skills.list')" :description="t('skills.total', { n: n(rows.length, 'integer') })" flush>
      <DataTable :table="table" />
    </Panel>
  </Page>
</template>
