<script setup lang="ts">
import type * as models from '@skillroute/models'
import type { Series, Tile } from '@skillroute/components'
import { MonitorSmartphone } from '@lucide/vue'
import { Board, Chart, columnHelper, DataTable, Donut, Notice, Panel, Ticker, useDataTable } from '@skillroute/components'
import { router } from '@skillroute/queries'
import { Badge, Skeleton } from '@skillroute/shadcn'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { Entity, Meter, Problem } from '../../../../../components'
import { useSkill } from './skill'

const props = defineProps<{ skill: string }>()

const { t, n, d } = useI18n()
const { path } = useSkill(() => props.skill)

const day = 86_400_000
const since = new Date(Date.now() - 30 * day).toISOString()
const params = (by?: models.router.GetUsageParams['by']) => computed(() => ({ skill_uri: `skill://${path.value}`, since, bucket: 'day' as const, ...(by ? { by } : {}) }))
const overall = router.useGetUsage(params())
const hosts = router.useGetUsage(params('harness'))

type Measure = Exclude<keyof models.router.Counts, 'helpful' | 'unhelpful' | 'candidates'>
const measures: Measure[] = ['recommended', 'adopted', 'loaded', 'read', 'members']

const change = (current: number, previous: number): Tile['change'] => {
  const delta = current - previous
  return { text: n(delta, 'signed'), direction: delta > 0 ? 'up' : delta < 0 ? 'down' : 'flat', tone: delta > 0 ? 'good' : delta < 0 ? 'bad' : 'neutral' }
}

const usage = computed(() => overall.data.value)
const tiles = computed<Tile[]>(() => {
  const found = usage.value
  if (!found) return []
  return measures.map((measure) => ({
    label: t(`skill.usage.${measure}`),
    value: n(found.total[measure], 'integer'),
    change: change(found.total[measure], found.previous[measure]),
    trend: found.series.map((period) => period[measure]),
    mark: measure === 'members' ? 'dots' : undefined,
  }))
})
const labels = computed(() => (usage.value?.series ?? []).map((period) => d(new Date(period.start), 'day')))
const series = computed<Series[]>(() => {
  const periods = usage.value?.series ?? []
  return [
    { key: 'loaded', label: t('skill.usage.loaded'), color: 'var(--chart-1)', mark: 'area', values: periods.map((period) => period.loaded) },
    { key: 'recommended', label: t('skill.usage.recommended'), color: 'color-mix(in oklab, var(--chart-1) 35%, transparent)', mark: 'line', values: periods.map((period) => period.recommended) },
    { key: 'adopted', label: t('skill.usage.adopted'), color: 'var(--chart-3)', mark: 'line', values: periods.map((period) => period.adopted) },
  ]
})
const empty = computed(() => Boolean(usage.value) && usage.value!.total.candidates + usage.value!.total.loaded + usage.value!.total.read === 0)
const harnesses = computed(() => [...(hosts.data.value?.rows ?? [])].sort((first, second) => second.recommended + second.loaded - (first.recommended + first.loaded)))
const host = (key: string) => key || t('skill.usage.unknown')

const mix = computed(() => {
  const ranked = harnesses.value.filter((row) => row.loaded > 0).sort((first, second) => second.loaded - first.loaded)
  const head = ranked.slice(0, 5).map((row) => ({ label: host(row.key), value: row.loaded, detail: n(row.loaded, 'integer') }))
  const rest = ranked.slice(5).reduce((sum, row) => sum + row.loaded, 0)
  return rest ? [...head, { label: t('skill.usage.other'), value: rest, detail: n(rest, 'integer') }] : head
})

const integer = (value: number) => n(value, 'integer')

const column = columnHelper<models.router.Row>()
const columns = column.columns([
  column.accessor('key', { header: () => t('skill.usage.harness'), cell: ({ getValue }) => h(Entity, { name: host(getValue()), class: 'max-w-64' }) }),
  column.accessor('recommended', { header: () => t('skill.usage.recommended'), cell: ({ getValue }) => integer(getValue()), meta: { align: 'end' } }),
  column.accessor('adopted', { header: () => t('skill.usage.adopted'), cell: ({ getValue }) => integer(getValue()), meta: { align: 'end', from: '3xl' } }),
  column.accessor('loaded', { header: () => t('skill.usage.loaded'), cell: ({ getValue }) => h(Meter, { value: getValue(), total: usage.value?.total.loaded ?? 0 }), meta: { align: 'end' } }),
  column.accessor('read', { header: () => t('skill.usage.read'), cell: ({ getValue }) => integer(getValue()), meta: { align: 'end', from: '4xl' } }),
  column.accessor('members', { header: () => t('skill.usage.members'), cell: ({ getValue }) => integer(getValue()), meta: { align: 'end', from: '2xl' } }),
])

const table = useDataTable({ columns, data: harnesses })
</script>

<template>
  <Problem v-if="overall.error.value" :error="overall.error.value" @retry="overall.refetch()" />
  <Skeleton v-else-if="!usage" class="h-64 w-full" />
  <Notice card v-else-if="empty" :description="t('skill.usage.empty')" />
  <div v-else class="flex flex-col gap-4">
    <Ticker :items="tiles" />
    <Board class="2xl:grid-cols-3">
      <Panel class="2xl:col-span-2" :title="t('skill.usage.trend')" :description="t('skill.usage.description')">
        <Chart :labels="labels" :titles="labels" :series="series" :format="integer" :height="220" partial />
      </Panel>
      <Panel :title="t('skill.usage.share')" :description="t('skill.usage.shareNote')">
        <Skeleton v-if="hosts.isPending.value" class="h-64 w-full" />
        <Notice v-else-if="!mix.length" :icon="MonitorSmartphone" :description="t('skill.usage.empty')" class="flex-1" />
        <Donut v-else :parts="mix" pie />
      </Panel>
    </Board>
    <Panel :title="t('skill.usage.harness')" flush>
      <template #badges>
        <Badge v-if="harnesses.length" variant="count">{{ t('skill.count.harness', { n: harnesses.length }, harnesses.length) }}</Badge>
      </template>
      <DataTable :table="table" :loading="hosts.isPending.value">
        <template #empty>
          <Problem v-if="hosts.isError.value" :error="hosts.error.value" @retry="hosts.refetch()" />
          <Notice v-else :icon="MonitorSmartphone" :description="t('skill.usage.empty')" />
        </template>
      </DataTable>
    </Panel>
  </div>
</template>
