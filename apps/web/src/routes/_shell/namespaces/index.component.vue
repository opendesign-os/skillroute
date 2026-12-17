<script setup lang="ts">
import type * as models from '@skillroute/models'
import { FolderTree } from '@lucide/vue'
import { columnHelper, DataTable, Enum, Notice, Page, Panel, Strip, useDataTable } from '@skillroute/components'
import { useLabel } from '@skillroute/composables'
import { ingest } from '@skillroute/queries'
import { Link } from '@tanstack/vue-router'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { Problem } from '../../../components'

const { t, n } = useI18n()
const display = useLabel()

const list = ingest.useListNamespaces()
const rows = computed(() => list.data.value?.namespaces ?? [])

const metrics = computed(() => [
  { label: t('namespaces.metrics.total'), value: n(rows.value.length, 'integer') },
  { label: t('namespaces.metrics.skills'), value: n(rows.value.reduce((sum, item) => sum + item.skills, 0), 'integer') },
  { label: t('namespaces.metrics.manual'), value: n(rows.value.filter((item) => item.review === 'manual').length, 'integer') },
])

const column = columnHelper<models.ingest.Namespace>()
const columns = column.columns([
  column.accessor('path', {
    header: () => t('term.namespace'),
    cell: ({ getValue }) => h(Link, { to: '/skills', search: { namespace: getValue() }, class: 'font-medium hover:underline' }, () => getValue()),
  }),
  column.accessor('name', { header: () => t('term.name'), meta: { muted: true, from: '3xl' } }),
  column.accessor('type', { header: () => t('term.type'), cell: ({ getValue }) => display('node', getValue()), meta: { muted: true } }),
  column.accessor('skills', { header: () => t('term.skills'), meta: { align: 'end' } }),
  column.accessor('review', { header: () => t('term.review'), cell: ({ getValue }) => h(Enum, { kind: 'mode', value: getValue(), dot: true }) }),
])

const table = useDataTable({ columns, data: rows })
</script>

<template>
  <Page :title="t('namespaces.title')" :description="t('namespaces.description')">
    <Strip :items="metrics" />

    <Panel :title="t('namespaces.list')" :description="t('namespaces.note')" flush>
      <DataTable :table="table" :loading="list.isPending.value">
        <template #empty>
          <Problem v-if="list.isError.value" :error="list.error.value" @retry="list.refetch()" />
          <Notice v-else :icon="FolderTree" :description="t('namespaces.empty')" class="border-0 bg-transparent p-4 shadow-none md:p-4" />
        </template>
      </DataTable>
    </Panel>
  </Page>
</template>
