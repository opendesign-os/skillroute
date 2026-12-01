<script setup lang="ts">
import type { Mode } from '@skillroute/models'
import type { Namespace } from '../../../samples'
import { Building2, KeyRound, ShieldCheck } from '@lucide/vue'
import { columnHelper, DataTable, Metric, Page, Panel, Tag } from '@skillroute/components'
import { Link } from '@tanstack/vue-router'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { modes } from '../../../display'
import { grantsOf, namespaces, policyOf, skills, within } from '../../../samples'

const { t, n } = useI18n()

interface Row extends Namespace {
  skills: number
  grants: number
  review: Mode
  inherited: boolean
}

const rows = computed<Row[]>(() =>
  namespaces.map((namespace) => {
    const policy = policyOf(namespace.prefix)
    return {
      ...namespace,
      skills: skills.filter((skill) => within(skill.uri, namespace.prefix)).length,
      grants: grantsOf(namespace.prefix).filter((grant) => grant.scope !== 'ancestor').length,
      review: policy.review,
      inherited: policy.prefix !== namespace.prefix,
    }
  }),
)

const metrics = computed(() => [
  { label: t('namespaces.metrics.total'), icon: Building2, value: n(rows.value.length, 'integer') },
  { label: t('namespaces.metrics.grants'), icon: KeyRound, value: n(rows.value.reduce((sum, item) => sum + item.grants, 0), 'integer') },
  { label: t('namespaces.metrics.manual'), icon: ShieldCheck, value: n(rows.value.filter((item) => item.review === 'manual').length, 'integer') },
])

const column = columnHelper<Row>()
const columns = column.columns([
  column.accessor('prefix', {
    header: () => t('term.prefix'),
    cell: ({ getValue }) => h(Link, { to: '/namespaces/$namespace', params: { namespace: getValue() }, class: 'font-medium hover:underline' }, () => getValue()),
  }),
  column.accessor('owner', { header: () => t('term.owner'), cell: ({ getValue }) => h(Tag, { tone: getValue() === 'user' ? 'gray' : 'blue' }, () => t(`owner.${getValue()}`)) }),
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
      <DataTable :columns="columns" :data="rows" />
    </Panel>
  </Page>
</template>
