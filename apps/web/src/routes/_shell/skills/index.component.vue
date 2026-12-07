<script setup lang="ts">
import type { Listing } from '@skillroute/models/ingest'
import { Boxes, CircleCheck, CircleOff, FolderTree, Globe, Search, Shapes, Tags, Upload } from '@lucide/vue'
import { columnHelper, DataTable, Metric, Page, Panel, Picker, Tag } from '@skillroute/components'
import { Button } from '@skillroute/shadcn/components/button'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@skillroute/shadcn/components/input-group'
import { Link } from '@tanstack/vue-router'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { Uri } from '../../../components'
import { useSearchParams, useSkills } from '../../../composables'
import { short, statuses, versionOf, visibilities, within } from '../../../utils'

const { search, update } = useSearchParams('/_shell/skills/')
const keyword = computed({ get: () => search.value.q, set: (q: string) => update({ q }) })
const { t, n } = useI18n()

const catalog = useSkills()
const skills = computed(() => catalog.data.value ?? [])

const choices = (values: string[], all: string) => [{ value: 'all', label: all }, ...[...new Set(values)].filter(Boolean).sort().map((value) => ({ value, label: value }))]

const prefixes = computed(() =>
  skills.value.flatMap((skill) => {
    const parts = short(skill.uri).split('/').slice(0, -1)
    return parts.map((_part, index) => parts.slice(0, index + 1).join('/'))
  }),
)

const namespaces = computed(() => choices(prefixes.value, t('namespaces.all')))
const domains = computed(() => choices(skills.value.map((skill) => skill.domain), t('skills.domains')))
const tags = computed(() => choices(skills.value.flatMap((skill) => skill.tags), t('skills.tags')))

const rows = computed(() => {
  const { q, namespace, domain, tag } = search.value
  const query = q.trim().toLowerCase()
  return skills.value.filter(
    (skill) =>
      (namespace === 'all' || within(skill.uri, namespace))
      && (domain === 'all' || skill.domain === domain)
      && (tag === 'all' || skill.tags.includes(tag))
      && (!query || `${short(skill.uri)} ${skill.description}`.toLowerCase().includes(query)),
  )
})

const metrics = computed(() => [
  { label: t('skills.metrics.total'), icon: Boxes, value: n(rows.value.length, 'integer') },
  { label: t('skills.metrics.active'), icon: CircleCheck, value: n(rows.value.filter((skill) => skill.status === 'active').length, 'integer') },
  { label: t('skills.metrics.deprecated'), icon: CircleOff, value: n(rows.value.filter((skill) => skill.status === 'deprecated').length, 'integer') },
  { label: t('skills.metrics.requested'), icon: Globe, value: n(rows.value.filter((skill) => skill.requested).length, 'integer') },
])

const column = columnHelper<Listing>()
const columns = column.columns([
  column.accessor('uri', { header: () => t('term.skill'), cell: ({ getValue }) => h(Uri, { uri: getValue() }) }),
  column.accessor('description', {
    header: () => t('term.description'),
    cell: ({ getValue }) => h('span', { class: 'block max-w-64 truncate', title: getValue() }, getValue()),
    meta: { muted: true },
  }),
  column.accessor('domain', { header: () => t('term.domain') }),
  column.accessor('tags', {
    header: () => t('term.tags'),
    cell: ({ getValue }) =>
      h('span', { class: 'flex items-center gap-1' }, [
        ...getValue().slice(0, 3).map((tag) => h(Tag, () => tag)),
        getValue().length > 3 ? h('span', { class: 'text-xs text-muted-foreground' }, `+${getValue().length - 3}`) : null,
      ]),
  }),
  column.accessor('visibility', {
    header: () => t('term.visibility'),
    cell: ({ row }) =>
      h('span', { class: 'flex gap-1' }, [
        h(Tag, { tone: visibilities[row.original.visibility] }, () => t(`visibility.${row.original.visibility}`)),
        row.original.requested ? h(Tag, { tone: 'blue', dot: true }, () => t('visibility.requested')) : null,
      ]),
  }),
  column.accessor('stable', { header: () => t('term.stable'), cell: ({ row }) => (row.original.stable ? versionOf({ id: row.original.stable, label: row.original.label }) : '—'), meta: { mono: true } }),
  column.accessor('status', {
    header: () => t('term.status'),
    cell: ({ row }) =>
      h('span', { class: 'flex flex-col items-start gap-1' }, [
        h('span', { class: 'flex items-center gap-1.5' }, [
          h(Tag, { tone: statuses[row.original.status], dot: true }, () => t(`status.${row.original.status}`)),
          row.original.listed ? null : h(Tag, () => t('status.unlisted')),
        ]),
        row.original.successor ? h('span', { class: 'text-xs whitespace-nowrap text-muted-foreground' }, t('status.successor', { uri: short(row.original.successor) })) : null,
      ]),
  }),
])
</script>

<template>
  <Page :title="t('skills.title')" :description="t('skills.description')">
    <template #actions>
      <InputGroup class="h-8 w-52 shadow-none">
        <InputGroupAddon>
          <Search />
        </InputGroupAddon>
        <InputGroupInput v-model="keyword" class="text-[13px]" :placeholder="t('skills.search')" :aria-label="t('skills.search')" />
      </InputGroup>
      <Picker :model-value="search.namespace" :options="namespaces" :label="t('term.namespace')" :icon="FolderTree" size="sm" @update:model-value="(namespace) => namespace && update({ namespace })" />
      <Picker :model-value="search.domain" :options="domains" :label="t('term.domain')" :icon="Shapes" size="sm" @update:model-value="(domain) => domain && update({ domain })" />
      <Picker :model-value="search.tag" :options="tags" :label="t('term.tags')" :icon="Tags" size="sm" @update:model-value="(tag) => tag && update({ tag })" />
      <Button size="sm" as-child>
        <Link to="/upload">
          <Upload />
          {{ t('skills.upload') }}
        </Link>
      </Button>
    </template>

    <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <Metric v-for="metric in metrics" :key="metric.label" v-bind="metric" />
    </div>

    <Panel :title="t('skills.list')" flush>
      <template #actions>
        <span class="text-xs text-muted-foreground">{{ t('skills.total', { n: n(rows.length, 'integer') }) }}</span>
      </template>
      <DataTable :columns="columns" :data="rows" />
    </Panel>
  </Page>
</template>
