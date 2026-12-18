<script setup lang="ts">
import type { Tile } from '@skillroute/components'
import type { Component } from 'vue'
import type { Diagnosis } from '../../composables'
import { Copy, HeartPulse, Swords, TextCursorInput, VolumeX } from '@lucide/vue'
import { Badges, Board, columnHelper, DataTable, Donut, Notice, Page, Panel, Segments, Strip, useDataTable } from '@skillroute/components'
import { useOptions } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { Badge, Button, Skeleton } from '@skillroute/shadcn'
import { Link, linkOptions } from '@tanstack/vue-router'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { Meter, Problem, Skill } from '../../components'
import { shortest, useCatalog, useSearchParams } from '../../composables'
import { dirname, short } from '../../utils'

const { search, update } = useSearchParams('/_shell/health')

const { t, n } = useI18n()
const { skills, stats, diagnoses, find } = useCatalog()
const loading = computed(() => skills.isPending.value || stats.isPending.value)

function finding(item: Diagnosis) {
  switch (item.symptom) {
    case 'silent':
      return t('health.metrics.silent', { candidates: n(item.candidates, 'integer') })
    case 'short':
      return t('health.metrics.short', { n: item.length, trigger: t(item.trigger ? 'health.metrics.trigger' : 'health.metrics.notrigger') })
    case 'rivals':
      return t('health.metrics.rivals', { uri: short(item.other), n: n(item.together, 'integer') })
    case 'duplicates':
      return t('health.metrics.duplicates', { uri: short(item.other), similarity: n(item.similarity, 'decimal') })
  }
}

const go = (item: Diagnosis, tab: 'overrides' | 'settings', variant: 'outline' | 'ghost') =>
  h(Button, { variant, size: 'xs', asChild: true }, () => h(Link, { to: '/skills/$skill', params: { skill: short(item.uri) }, search: { tab } }, () => t(`health.go.${tab}`)))

const column = columnHelper<Diagnosis>()
const columns = column.columns([
  column.accessor('uri', { header: () => t('term.skill'), cell: ({ getValue }) => h(Skill, { uri: getValue(), domain: find(getValue())?.domain }) }),
  column.display({ id: 'metric', header: () => t('term.metric'), cell: ({ row }) => h('span', { class: 'block max-w-80 truncate', title: finding(row.original) }, finding(row.original)) }),
  column.accessor('recommended', { header: () => t('health.recommended'), cell: ({ getValue }) => n(getValue(), 'integer'), meta: { align: 'end', from: '3xl' } }),
  column.accessor('adoption', {
    header: () => t('health.adoption'),
    cell: ({ row }) =>
      row.original.recommended
        ? h(Badge, { variant: row.original.adoption >= 0.5 ? 'green' : row.original.adoption > 0 ? 'orange' : 'gray', class: 'tabular-nums' }, () => n(row.original.adoption, 'percent'))
        : h('span', { class: 'text-muted-foreground' }, '—'),
    meta: { align: 'end', from: '3xl' },
  }),
  column.accessor('symptom', { header: () => t('term.suggestion'), cell: ({ getValue }) => t(`health.suggestions.${getValue()}`), filterFn: 'equals', meta: { muted: true } }),
  column.display({
    id: 'go',
    cell: ({ row }) => h('span', { class: 'flex justify-end gap-1.5' }, [go(row.original, 'overrides', 'outline'), go(row.original, 'settings', 'ghost')]),
  }),
])

const columnFilters = computed<Array<{ id: string; value: unknown }>>({
  get: () => [{ id: 'symptom', value: search.value.tab }],
  set: (filters) => {
    const tab = models.Symptom.safeParse(filters.find((filter) => filter.id === 'symptom')?.value)
    if (tab.success) update({ tab: tab.data })
  },
})

const table = useDataTable({ name: 'health', columns, data: diagnoses, columnFilters })

const counts = computed(() => table.getColumn('symptom')?.getFacetedUniqueValues())
const count = (symptom: models.Symptom): number => counts.value?.get(symptom) ?? 0

const tabs = useOptions('health.tabs', models.Symptom.options)
const segments = computed(() => tabs.value.map((tab) => ({ ...tab, count: count(tab.value) })))

type Trait = 'candidate' | 'unseen' | 'length' | 'trigger' | 'both' | 'local' | 'across'

const glyphs: Record<models.Symptom, Component> = { silent: VolumeX, short: TextCursorInput, rivals: Swords, duplicates: Copy }
const traits: Record<models.Symptom, Trait[]> = { silent: ['candidate', 'unseen'], short: ['length', 'trigger', 'both'], rivals: ['local', 'across'], duplicates: ['local', 'across'] }

function trait(item: Diagnosis): Trait {
  switch (item.symptom) {
    case 'silent':
      return item.candidates ? 'candidate' : 'unseen'
    case 'short':
      return item.length >= shortest ? 'trigger' : item.trigger ? 'length' : 'both'
    case 'rivals':
    case 'duplicates':
      return dirname(item.uri) === dirname(item.other) ? 'local' : 'across'
  }
}

const metrics = computed<Tile[]>(() =>
  models.Symptom.options.map((symptom) => ({
    label: t(`health.tabs.${symptom}`),
    icon: glyphs[symptom],
    value: loading.value ? undefined : n(count(symptom), 'integer'),
    hint: t(`health.rules.${symptom}`),
    detail: t(`health.suggestions.${symptom}`),
    link: linkOptions({ to: '/health', search: { tab: symptom } }),
    parts: traits[symptom].map((value) => {
      const total = diagnoses.value.filter((item) => item.symptom === symptom && trait(item) === value).length
      return { label: t(`health.metrics.parts.${value}`), value: total, detail: n(total, 'integer') }
    }),
  })),
)

const mix = computed(() => models.Symptom.options.map((symptom) => ({ label: t(`health.tabs.${symptom}`), value: count(symptom), detail: n(count(symptom), 'integer') })))
const found = computed(() => mix.value.some((part) => part.value))

const worst = computed(() => {
  const groups = new Map<string, Diagnosis[]>()
  for (const item of diagnoses.value) groups.set(short(item.uri), [...(groups.get(short(item.uri)) ?? []), item])
  return [...groups.values()]
    .map((items) => ({ uri: items[0]!.uri, count: items.length, symptoms: models.Symptom.options.filter((symptom) => items.some((item) => item.symptom === symptom)) }))
    .sort((first, second) => second.count - first.count)
    .slice(0, 6)
})
const rank = columnHelper<(typeof worst.value)[number]>()
const ranks = rank.columns([
  rank.accessor('uri', { header: () => t('term.skill'), cell: ({ getValue }) => h(Skill, { uri: getValue(), domain: find(getValue())?.domain }), enableSorting: false }),
  rank.accessor('symptoms', { header: () => t('term.type'), cell: ({ getValue }) => h(Badges, { items: getValue().map((symptom) => ({ key: symptom, label: t(`health.tabs.${symptom}`) })), variant: 'orange' }), enableSorting: false }),
  rank.accessor('count', { header: () => t('term.findings'), cell: ({ getValue }) => h(Meter, { value: getValue(), total: diagnoses.value.length }), meta: { align: 'end' } }),
])
const leaderboard = useDataTable({ columns: ranks, data: worst })
</script>

<template>
  <Page :title="t('health.title')" :description="t('health.description')">
    <Strip :items="metrics" />

    <Board class="xl:grid-cols-3">
      <Panel class="xl:col-span-2" :title="t('health.top.title')" :description="t('health.top.description')" flush>
        <DataTable :table="leaderboard" :loading="loading">
          <template #empty>
            <Notice :icon="HeartPulse" :description="t('health.clean')" />
          </template>
        </DataTable>
      </Panel>
      <Panel :title="t('health.mix.title')" :description="t('health.mix.description')">
        <Skeleton v-if="loading" class="h-60 w-full" />
        <Notice v-else-if="!found" :icon="HeartPulse" :description="t('health.clean')" class="flex-1" />
        <Donut v-else :parts="mix" pie />
      </Panel>
    </Board>

    <Panel :title="t(`health.tabs.${search.tab}`)" :description="t(`health.rules.${search.tab}`)" flush>
      <template #badges>
        <Badge v-if="count(search.tab)" variant="count">{{ t('health.count', { n: count(search.tab) }, count(search.tab)) }}</Badge>
      </template>
      <DataTable :table="table" :loading="loading">
        <template #filters>
          <Segments :model-value="search.tab" :options="segments" @update:model-value="(tab) => update({ tab })" />
        </template>
        <template #empty>
          <Problem v-if="skills.isError.value || stats.isError.value" :error="skills.error.value ?? stats.error.value" @retry="skills.refetch(); stats.refetch()" />
          <Notice v-else :icon="HeartPulse" :description="t('health.clean')" />
        </template>
      </DataTable>
    </Panel>
  </Page>
</template>
