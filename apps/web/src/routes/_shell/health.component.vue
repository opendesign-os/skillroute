<script setup lang="ts">
import type { Diagnosis } from '../../composables'
import { columnHelper, DataTable, Page, Panel, Strip } from '@skillroute/components'
import { useOptions } from '@skillroute/composables'
import { Symptom } from '@skillroute/models'
import { Badge } from '@skillroute/shadcn/components/badge'
import { Button } from '@skillroute/shadcn/components/button'
import { Tabs, TabsList, TabsTrigger } from '@skillroute/shadcn/components/tabs'
import { Link } from '@tanstack/vue-router'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { Uri } from '../../components'
import { useCatalog, useEmpty, useSearchParams } from '../../composables'
import { namespaceOf, short } from '../../utils'

const { search, update } = useSearchParams('/_shell/health')

const { t, n } = useI18n()
const empty = useEmpty()
const { skills, stats, diagnoses } = useCatalog()

const tabs = useOptions('health.tabs', Symptom.options)
const counts = computed(() => Object.fromEntries(Symptom.options.map((symptom) => [symptom, diagnoses.value.filter((item) => item.symptom === symptom).length])) as Record<Symptom, number>)

const metrics = computed(() =>
  Symptom.options.map((symptom) => ({
    label: t(`health.tabs.${symptom}`),
    value: n(counts.value[symptom], 'integer'),
    hint: t(`health.rules.${symptom}`),
    detail: t(`health.suggestions.${symptom}`),
  })),
)

const rows = computed(() => diagnoses.value.filter((item) => item.symptom === search.value.tab))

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
  column.display({ id: 'namespace', header: () => t('term.namespace'), cell: ({ row }) => namespaceOf(row.original.uri), meta: { muted: true } }),
  column.display({ id: 'metric', header: () => t('term.metric'), cell: ({ row }) => measure(row.original) }),
  column.display({ id: 'suggestion', header: () => t('term.suggestion'), cell: ({ row }) => t(`health.suggestions.${row.original.symptom}`), meta: { muted: true } }),
  column.display({
    id: 'go',
    cell: ({ row }) => h('span', { class: 'flex justify-end gap-1.5' }, [go(row.original, 'overrides', 'outline'), go(row.original, 'settings', 'ghost')]),
  }),
])
</script>

<template>
  <Page :title="t('health.title')" :description="t('health.description')">
    <Strip :items="metrics" />

    <Panel :title="t(`health.tabs.${search.tab}`)" :description="t(`health.rules.${search.tab}`)" flush>
      <DataTable name="health" :columns="columns" :data="rows">
        <template #filters>
          <Tabs :model-value="search.tab" @update:model-value="(tab) => update({ tab: tab as Symptom })">
            <TabsList class="h-8">
              <TabsTrigger v-for="tab in tabs" :key="tab.value" :value="tab.value" class="px-2.5 text-xs">
                {{ tab.label }}
                <Badge variant="count">{{ n(counts[tab.value], 'integer') }}</Badge>
              </TabsTrigger>
            </TabsList>
          </Tabs>
        </template>
        <template #empty>
          {{ empty(skills, stats) }}
        </template>
      </DataTable>
    </Panel>
  </Page>
</template>
