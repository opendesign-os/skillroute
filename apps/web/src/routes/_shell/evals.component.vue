<script setup lang="ts">
import type { Run, Score } from '../../samples'
import { Crosshair, Dot, Flag, ListOrdered, Radar, Split } from '@lucide/vue'
import { Chart, columnHelper, DataTable, Metric, Page, Panel, Tag } from '@skillroute/components'
import { Decision } from '@skillroute/models'
import { Button } from '@skillroute/shadcn/components/button'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@skillroute/shadcn/components/table'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { runs } from '../../samples'
import { useSearchParams } from '../../search'

const { search, update } = useSearchParams('/_shell/evals')

const { t, n, d } = useI18n()

const run = computed(() => runs.find((item) => item.id === search.value.run) ?? runs[0]!)
const basis = computed(() => runs.find((item) => item.passed && item.at < run.value.at))

const lower = new Set<Score>(['ece', 'cost', 'negative', 'ask', 'latency'])
const fixed = new Set<Score>(['ece', 'cost'])

const format = (score: Score, value: number) => {
  if (score === 'latency') return t('debug.ms', { n: n(value, 'integer') })
  if (fixed.has(score)) return value.toFixed(3)
  return n(value, 'precise')
}

const delta = (score: Score) => {
  if (!basis.value) return undefined
  const change = run.value.scores[score] - basis.value.scores[score]
  const text = score === 'latency' ? t('debug.ms', { n: n(change, 'signed') }) : n(change, fixed.has(score) ? 'signed' : 'delta')
  return { text, up: change >= 0, good: lower.has(score) ? change <= 0 : change >= 0, basis: t('evals.basis') }
}

const stages = [
  { key: 'recall', icon: Radar, scores: ['recall', 'full'] },
  { key: 'rerank', icon: ListOrdered, scores: ['hit', 'ndcg', 'coverage'] },
  { key: 'calibration', icon: Crosshair, scores: ['ece'] },
  { key: 'decision', icon: Split, scores: ['negative', 'cost'] },
  { key: 'e2e', icon: Flag, scores: ['success', 'adoption', 'ask', 'latency'] },
] as const

const metrics = computed(() =>
  stages.map((stage) => {
    const [head, ...rest] = stage.scores
    return {
      label: `${t(`evals.stages.${stage.key}`)} · ${t(`evals.metrics.${head}`)}`,
      icon: stage.icon,
      value: format(head, run.value.scores[head]),
      change: delta(head),
      rows: rest.map((score) => ({ label: t(`evals.metrics.${score}`), value: format(score, run.value.scores[score]), icon: Dot })),
    }
  }),
)

const reliability = computed(() => run.value.reliability.map((observed, index) => ({ bucket: ((index + 0.5) / 10).toFixed(2), observed, ideal: (index + 0.5) / 10 })))

const gates = computed(() => {
  const base = basis.value
  if (!base) return []
  const scores = run.value.scores
  const change = (score: Score) => `${format(score, base.scores[score])} → ${format(score, scores[score])}`
  return [
    { key: 'recall', passed: scores.recall >= base.scores.recall, detail: change('recall') },
    { key: 'hit', passed: base.scores.hit - scores.hit <= 0.01, detail: change('hit') },
    { key: 'negative', passed: scores.negative <= base.scores.negative, detail: change('negative') },
    { key: 'latency', passed: scores.latency <= 800, detail: format('latency', scores.latency) },
  ] as const
})

const total = (expected: Decision) => Object.values(run.value.confusion[expected]).reduce((sum, value) => sum + value, 0)

const column = columnHelper<Run>()
const columns = column.columns([
  column.accessor('at', { header: () => t('term.time'), cell: ({ getValue }) => d(new Date(getValue()), 'time'), meta: { muted: true } }),
  column.accessor('config', { header: () => t('evals.config'), meta: { mono: true } }),
  column.accessor('catalog', { header: () => t('evals.catalog'), meta: { muted: true, mono: true } }),
  column.accessor('model', { header: () => t('evals.model'), meta: { mono: true } }),
  column.accessor('passed', { header: () => t('evals.gate'), cell: ({ getValue }) => h(Tag, { tone: getValue() ? 'green' : 'red', dot: true }, () => t(getValue() ? 'evals.passed' : 'evals.failed')) }),
  column.display({
    id: 'open',
    cell: ({ row }) =>
      row.original.id === run.value.id
        ? h(Tag, { tone: 'blue' }, () => t('evals.current'))
        : h(Button, { variant: 'outline', size: 'xs', onClick: () => update({ run: row.original.id }) }, () => t('evals.open')),
  }),
])
</script>

<template>
  <Page :title="t('evals.title')" :description="t('evals.description')">
    <template #actions>
      <Tag :tone="run.passed ? 'green' : 'red'" dot>
        {{ t(run.passed ? 'evals.passed' : 'evals.failed') }}
      </Tag>
      <span class="text-xs text-muted-foreground">{{ t('evals.summary', { config: run.config, time: d(new Date(run.at), 'time') }) }}</span>
    </template>

    <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-5">
      <Metric v-for="metric in metrics" :key="metric.label" v-bind="metric" />
    </div>

    <div class="grid items-start gap-4 xl:grid-cols-[1.55fr_1fr]">
      <div class="flex min-w-0 flex-col gap-4">
        <Panel :title="t('evals.reliability')">
          <template #actions>
            <span class="text-xs text-muted-foreground">ECE {{ format('ece', run.scores.ece) }}</span>
          </template>
          <Chart
            :data="reliability"
            x="bucket"
            :series="[
              { key: 'observed', label: t('evals.observed'), color: 'var(--chart-1)' },
              { key: 'ideal', label: t('evals.ideal'), color: 'var(--chart-4)' },
            ]"
            :domain="[0, 1]"
            :step="1"
          />
          <p class="text-xs text-muted-foreground">
            {{ t('evals.predicted') }}
          </p>
        </Panel>
        <Panel :title="t('evals.runs')" flush>
          <DataTable :columns="columns" :data="runs" />
        </Panel>
      </div>
      <div class="flex min-w-0 flex-col gap-4">
        <Panel :title="t('evals.gates')">
          <template #actions>
            <span class="text-xs text-muted-foreground">{{ basis ? t('evals.against', { config: basis.config }) : t('evals.nobasis') }}</span>
          </template>
          <ul class="space-y-3">
            <li v-for="gate in gates" :key="gate.key" class="flex items-start gap-3">
              <Tag :tone="gate.passed ? 'green' : 'red'" dot>
                {{ t(gate.passed ? 'evals.passed' : 'evals.failed') }}
              </Tag>
              <span class="min-w-0 flex-1">
                <span class="block">{{ t(`evals.rules.${gate.key}`) }}</span>
                <span class="block font-mono text-xs text-muted-foreground">{{ gate.detail }}</span>
              </span>
            </li>
          </ul>
        </Panel>
        <Panel :title="t('evals.confusion')" flush>
          <Table class="text-[13px]">
            <TableHeader>
              <TableRow class="hover:bg-transparent">
                <TableHead class="h-9 pl-5 text-xs font-normal text-muted-foreground">
                  {{ t('evals.expected') }} \ {{ t('evals.actual') }}
                </TableHead>
                <TableHead v-for="actual in Decision.options" :key="actual" class="h-9 text-right text-xs font-normal text-muted-foreground last:pr-5">
                  {{ t(`decision.${actual}`) }}
                </TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="expected in Decision.options" :key="expected" class="hover:bg-transparent">
                <TableHead class="pl-5 font-medium text-foreground">
                  {{ t(`decision.${expected}`) }}
                </TableHead>
                <TableCell v-for="actual in Decision.options" :key="actual" class="text-right tabular-nums last:pr-5">
                  <span
                    class="inline-block min-w-12 rounded-md px-1.5 py-0.5"
                    :class="actual === expected ? 'bg-good/10 font-semibold text-good' : run.confusion[expected][actual] / total(expected) > 0.1 ? 'bg-bad/10 text-bad' : ''"
                  >
                    {{ n(run.confusion[expected][actual], 'integer') }}
                  </span>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </Panel>
      </div>
    </div>
  </Page>
</template>
