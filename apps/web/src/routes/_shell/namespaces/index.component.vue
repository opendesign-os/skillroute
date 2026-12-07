<script setup lang="ts">
import type { Namespace } from '@skillroute/models/ingest'
import { Building2, KeyRound, ShieldCheck } from '@lucide/vue'
import { columnHelper, DataTable, Metric, Page, Panel, Tag } from '@skillroute/components'
import { Link } from '@tanstack/vue-router'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { useViewer } from '../../../composables'
import { modes } from '../../../utils'

const { t, n } = useI18n()
const { owned, ready } = useViewer()

const rows = computed(() => owned.value.filter((item) => item.role === 'admin'))

const metrics = computed(() => [
  { label: t('namespaces.metrics.total'), icon: Building2, value: n(rows.value.length, 'integer') },
  { label: t('namespaces.metrics.grants'), icon: KeyRound, value: n(rows.value.reduce((sum, item) => sum + item.grants, 0), 'integer') },
  { label: t('namespaces.metrics.manual'), icon: ShieldCheck, value: n(rows.value.filter((item) => item.review === 'manual').length, 'integer') },
])

const column = columnHelper<Namespace>()
const columns = column.columns([
  column.accessor('prefix', {
    header: () => t('term.prefix'),
    cell: ({ getValue }) => h(Link, { to: '/namespaces/$namespace', params: { namespace: getValue() }, class: 'font-medium hover:underline' }, () => getValue()),
  }),
  column.accessor('skills', { header: () => t('term.skills'), meta: { align: 'end' } }),
  column.accessor('grants', { header: () => t('term.grants'), meta: { align: 'end' } }),
  column.accessor('review', {
    header: () => t('term.review'),
    cell: ({ row }) =>
      h('span', { class: 'flex items-center gap-2' }, [
        h(Tag, { tone: modes[row.original.review], dot: true }, () => t(`mode.${row.original.review}`)),
        row.original.inherited ? h('span', { class: 'text-xs text-muted-foreground' }, t('namespaces.inheritedPolicy')) : null,
      ]),
  }),
])
</script>

<template>
  <Page :title="t('namespaces.title')" :description="t('namespaces.description')">
    <div class="grid gap-4 sm:grid-cols-3">
      <Metric v-for="metric in metrics" :key="metric.label" v-bind="metric" />
    </div>

    <Panel :title="t('namespaces.list')" flush>
      <template #actions>
        <span class="hidden text-xs text-muted-foreground lg:inline">{{ t('namespaces.note') }}</span>
      </template>
      <DataTable :columns="columns" :data="rows">
        <template #empty>
          {{ ready ? t('ui.empty') : t('ui.loading') }}
        </template>
      </DataTable>
    </Panel>
  </Page>
</template>
