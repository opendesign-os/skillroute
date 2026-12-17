<script setup lang="ts">
import type { Diagnosis } from '../../composables'
import { HeartPulse } from '@lucide/vue'
import { columnHelper, DataTable, Notice, Page, Panel, Segments, Strip, useDataTable } from '@skillroute/components'
import { useOptions } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { Button } from '@skillroute/shadcn'
import { Link } from '@tanstack/vue-router'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { Problem, Uri } from '../../components'
import { useCatalog, useSearchParams } from '../../composables'
import { dirname, short } from '../../utils'

const { search, update } = useSearchParams('/_shell/health')

const { t, n } = useI18n()
const { skills, stats, diagnoses } = useCatalog()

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

function measure(item: Diagnosis) {
  const usage = item.recommended ? t('health.metrics.usage', { n: n(item.recommended, 'integer'), adoption: n(item.adoption, 'percent') }) : ''
  return [finding(item), usage].filter(Boolean).join(' · ')
}

const go = (item: Diagnosis, tab: 'overrides' | 'settings', variant: 'outline' | 'ghost') =>
  h(Button, { variant, size: 'xs', asChild: true }, () => h(Link, { to: '/skills/$skill', params: { skill: short(item.uri) }, search: { tab } }, () => t(`health.go.${tab}`)))

const column = columnHelper<Diagnosis>()
const columns = column.columns([
  column.accessor('uri', { header: () => t('term.skill'), cell: ({ getValue }) => h(Uri, { uri: getValue() }) }),
  column.display({ id: 'namespace', header: () => t('term.namespace'), cell: ({ row }) => dirname(row.original.uri), meta: { muted: true } }),
  column.display({ id: 'metric', header: () => t('term.metric'), cell: ({ row }) => measure(row.original) }),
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

const metrics = computed(() =>
  models.Symptom.options.map((symptom) => ({
    label: t(`health.tabs.${symptom}`),
    value: n(count(symptom), 'integer'),
    hint: t(`health.rules.${symptom}`),
    detail: t(`health.suggestions.${symptom}`),
  })),
)
</script>

<template>
  <Page :title="t('health.title')" :description="t('health.description')">
    <Strip :items="metrics" />

    <Panel :title="t(`health.tabs.${search.tab}`)" :description="t(`health.rules.${search.tab}`)" flush>
      <DataTable :table="table" :loading="skills.isPending.value || stats.isPending.value">
        <template #filters>
          <Segments :model-value="search.tab" :options="segments" @update:model-value="(tab) => update({ tab })" />
        </template>
        <template #empty>
          <Problem v-if="skills.isError.value || stats.isError.value" :error="skills.error.value ?? stats.error.value" @retry="skills.refetch(); stats.refetch()" />
          <Notice v-else :icon="HeartPulse" :description="t('health.clean')" class="border-0 bg-transparent p-4 shadow-none md:p-4" />
        </template>
      </DataTable>
    </Panel>
  </Page>
</template>
