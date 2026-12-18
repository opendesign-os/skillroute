<script setup lang="ts">
import type { Series } from '@skillroute/components'
import { FlaskConical } from '@lucide/vue'
import { Board, Chart, columnHelper, DataTable, Heatmap, Metric, Notice, Page, Panel, useDataTable } from '@skillroute/components'
import * as models from '@skillroute/models'
import { router } from '@skillroute/queries'
import { Badge, Button, Item, ItemContent, ItemDescription, ItemGroup, ItemMedia, ItemTitle, Skeleton } from '@skillroute/shadcn'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { Problem } from '../../components'
import { useSearchParams } from '../../composables'

type Score = keyof models.router.Scores
type Eval = models.router.Eval

const { search, update } = useSearchParams('/_shell/evals')

const { t, n, d } = useI18n()

const list = router.useListEvals({ limit: 100 })
const runs = computed(() => list.data.value?.evals ?? [])
const chosen = computed(() => search.value.run || runs.value[0]?.id || 0)
const selected = router.useGetEval(chosen, { query: { enabled: () => Boolean(chosen.value) } })
const run = computed(() => selected.data.value)
const baseline = computed(() => run.value?.baseline ?? 0)
const previous = router.useGetEval(baseline, { query: { enabled: () => Boolean(baseline.value) } })
const basis = computed(() => (baseline.value ? previous.data.value : undefined))

const lower = new Set<Score>(['ece', 'cost', 'negative', 'ask', 'latency'])
const fixed = new Set<Score>(['ece', 'cost'])

const format = (score: Score, value: number) => {
  if (score === 'latency') return t('debug.ms', { n: n(value, 'integer') })
  if (fixed.has(score)) return value.toFixed(3)
  return n(value, 'precise')
}

const delta = (current: Eval, score: Score) => {
  if (!basis.value) return undefined
  const change = current.scores[score] - basis.value.scores[score]
  const text = score === 'latency' ? t('debug.ms', { n: n(change, 'signed') }) : n(change, fixed.has(score) ? 'signed' : 'delta')
  const good = lower.has(score) ? change <= 0 : change >= 0
  return { text, direction: change > 0 ? 'up' as const : change < 0 ? 'down' as const : 'flat' as const, tone: change === 0 ? 'neutral' as const : good ? 'good' as const : 'bad' as const }
}

const stages = [
  { key: 'recall', scores: ['recall', 'full'] },
  { key: 'rerank', scores: ['hit', 'ndcg', 'coverage'] },
  { key: 'calibration', scores: ['ece'] },
  { key: 'decision', scores: ['negative', 'cost'] },
  { key: 'e2e', scores: ['success', 'adoption', 'ask', 'latency'] },
] as const

const metrics = computed(() => {
  const current = run.value
  if (!current) return []
  return stages.map((stage) => {
    const [head, ...rest] = stage.scores
    return {
      label: `${t(`evals.stages.${stage.key}`)} · ${t(`evals.metrics.${head}`)}`,
      value: format(head, current.scores[head]),
      change: delta(current, head),
      detail: rest.map((score) => `${t(`evals.metrics.${score}`)} ${format(score, current.scores[score])}`).join(' · '),
    }
  })
})

const reliability = computed(() =>
  (run.value?.reliability ?? []).flatMap((bin, index, bins) => (bin.count ? [{ bucket: ((index + 0.5) / bins.length).toFixed(2), observed: bin.accuracy, ideal: (index + 0.5) / bins.length }] : [])),
)
const curves = computed<Series[]>(() => [
  { key: 'observed', label: t('evals.observed'), color: 'var(--chart-1)', mark: 'line', values: reliability.value.map((bin) => bin.observed) },
  { key: 'ideal', label: t('evals.ideal'), color: 'var(--chart-muted)', mark: 'line', values: reliability.value.map((bin) => bin.ideal) },
])
const buckets = computed(() => reliability.value.map((bin) => bin.bucket))

const tracked = ['recall', 'hit', 'success'] as const
const history = computed(() => [...runs.value].filter((item) => item.dataset === run.value?.dataset).reverse())
const moments = computed(() => history.value.map((item) => d(new Date(item.created_at), 'day')))
const stamps = computed(() => history.value.map((item) => `${d(new Date(item.created_at), 'time')} · ${item.config}`))
const trend = computed<Series[]>(() =>
  tracked.map((score, index) => ({ key: score, label: t(`evals.metrics.${score}`), color: `var(--chart-${index + 1})`, mark: 'line', values: history.value.map((item) => item.scores[score]) })),
)

const gates = computed(() =>
  (run.value?.checks ?? []).map((check) => {
    const score = check.name as Score
    const detail = check.baseline === null ? format(score, check.current) : `${format(score, check.baseline)} → ${format(score, check.current)}`
    return { key: check.name, passed: check.passed, detail }
  }),
)

const choices = computed(() => models.Choice.options.map((choice) => ({ key: choice, label: t(`choice.${choice}`) })))
const count = (expected: string, actual: string) => run.value?.confusion.find((cell) => cell.expected === expected && cell.actual === actual)?.count ?? 0

const column = columnHelper<Eval>()
const columns = column.columns([
  column.accessor('created_at', { header: () => t('term.time'), cell: ({ getValue }) => d(new Date(getValue()), 'time'), meta: { muted: true } }),
  column.accessor('dataset', { header: () => t('evals.dataset') }),
  column.accessor('config', { header: () => t('evals.config'), meta: { class: 'font-mono text-xs' } }),
  column.accessor('catalog', { header: () => t('evals.catalog'), meta: { muted: true, class: 'font-mono text-xs', from: '4xl' } }),
  column.accessor('model', { header: () => t('evals.model'), cell: ({ getValue }) => getValue() || '—', meta: { class: 'font-mono text-xs', from: '3xl' } }),
  column.accessor('passed', { header: () => t('evals.gate'), cell: ({ getValue }) => h(Badge, { variant: getValue() ? 'green' : 'red', dot: true }, () => t(getValue() ? 'evals.passed' : 'evals.failed')) }),
  column.display({
    id: 'open',
    cell: ({ row }) =>
      row.original.id === chosen.value
        ? h(Badge, { variant: 'blue' }, () => t('evals.current'))
        : h(Button, { variant: 'outline', size: 'xs', onClick: () => update({ run: row.original.id }) }, () => t('evals.open')),
  }),
])

const table = useDataTable({ columns, data: runs })
</script>

<template>
  <Page :title="t('evals.title')" :description="t('evals.description')">
    <template v-if="run" #actions>
      <Badge :variant="run.passed ? 'green' : 'red'" dot>
        {{ t(run.passed ? 'evals.passed' : 'evals.failed') }}
      </Badge>
      <span class="text-xs text-muted-foreground">{{ t('evals.summary', { dataset: run.dataset, cases: n(run.cases, 'integer'), config: run.config, time: d(new Date(run.created_at), 'time') }) }}</span>
    </template>

    <Problem v-if="!run && (list.isError.value || selected.isError.value)" :error="list.error.value ?? selected.error.value" class="rounded-xl bg-card shadow-card" @retry="list.refetch()" />
    <Notice card v-else-if="list.isSuccess.value && !runs.length" :icon="FlaskConical" :description="t('evals.empty')" />
    <Skeleton v-else-if="!run" class="h-64 w-full rounded-xl" />

    <template v-else>
      <Board class="sm:grid-cols-2 xl:grid-cols-5">
        <Metric v-for="metric in metrics" :key="metric.label" v-bind="metric" />
      </Board>

      <div class="grid items-start gap-4 xl:grid-cols-[1.55fr_1fr]">
        <div class="flex min-w-0 flex-col gap-4">
          <Panel :title="t('evals.reliability')" :description="`${t('evals.metrics.ece')} ${format('ece', run.scores.ece)}`" :message="reliability.length ? undefined : t('evals.uncalibrated')">
            <Chart :labels="buckets" :titles="buckets" :series="curves" :format="(value: number) => value.toFixed(2)" :height="220" />
            <p class="text-xs text-muted-foreground">
              {{ t('evals.predicted') }}
            </p>
            <p v-if="run.calibration" class="font-mono text-xs text-muted-foreground">
              {{ t('evals.calibration', { a: run.calibration.a.toFixed(3), b: run.calibration.b.toFixed(3) }) }}
            </p>
          </Panel>
          <Panel :title="t('evals.trend.title')" :description="t('evals.trend.description', { dataset: run.dataset })" :message="history.length > 1 ? undefined : t('evals.trend.single')">
            <Chart :labels="moments" :titles="stamps" :series="trend" :format="(value: number) => n(value, 'precise')" :height="220" />
          </Panel>
          <Panel :title="t('evals.runs')" flush>
            <DataTable :table="table" />
          </Panel>
        </div>
        <div class="flex min-w-0 flex-col gap-4">
          <Panel :title="t('evals.gates')" :description="basis ? t('evals.against', { config: basis.config }) : run.baseline ? '' : t('evals.nobasis')">
            <ItemGroup class="-mx-2 gap-0.5">
              <Item v-for="gate in gates" :key="gate.key" size="sm" class="items-start px-2 py-2">
                <ItemMedia>
                  <Badge :variant="gate.passed ? 'green' : 'red'" dot>
                    {{ t(gate.passed ? 'evals.passed' : 'evals.failed') }}
                  </Badge>
                </ItemMedia>
                <ItemContent class="min-w-0 gap-0.5">
                  <ItemTitle class="font-normal">
                    {{ t(`evals.rules.${gate.key}`) }}
                  </ItemTitle>
                  <ItemDescription class="font-mono text-xs">
                    {{ gate.detail }}
                  </ItemDescription>
                </ItemContent>
              </Item>
            </ItemGroup>
          </Panel>
          <Panel :title="t('evals.confusion')" :description="t('evals.axes', { rows: t('evals.expected'), columns: t('evals.actual') })">
            <Heatmap class="h-60" :rows="choices" :columns="choices" :value="count" :format="(value) => n(value, 'integer')" :measure="t('evals.cases')" />
          </Panel>
        </div>
      </div>
    </template>
  </Page>
</template>
