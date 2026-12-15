<script setup lang="ts">
import type * as router from '@skillroute/models/router'
import { Play } from '@lucide/vue'
import { columnHelper, DataTable, Enum, Page, Panel, Picker, useDataTable } from '@skillroute/components'
import { useOptions } from '@skillroute/composables'
import { Badge } from '@skillroute/shadcn/components/badge'
import { Field, FieldContent, FieldGroup, FieldLabel } from '@skillroute/shadcn/components/field'
import { Input } from '@skillroute/shadcn/components/input'
import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupText, InputGroupTextarea } from '@skillroute/shadcn/components/input-group'
import { Spinner } from '@skillroute/shadcn/components/spinner'
import { Switch } from '@skillroute/shadcn/components/switch'
import { useCreateTrace } from '@skillroute/queries/router'
import { computed, h, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Uri } from '../../components'
import { short, uriOf } from '../../utils'

const { t, n } = useI18n()

const limit = 2000
const request = ref('')
const form = reactive({
  os: 'linux',
  commands: '',
  harness: 'claude-code',
  active: '',
  explicit: '',
  interactive: true,
})
const systems = useOptions('os', ['linux', 'macos', 'windows'])
const texts = [
  { key: 'commands', placeholder: '' },
  { key: 'harness', placeholder: '' },
  { key: 'active', placeholder: 'acme/billing/invoices' },
  { key: 'explicit', placeholder: 'acme/devops/rollback' },
] as const

const split = (value: string) => value.split(',').map((item) => item.trim()).filter(Boolean)
const invalid = computed(() => !request.value.trim() || request.value.length > limit)

const route = reactive(useCreateTrace())
const result = computed(() => route.data)

function run() {
  if (invalid.value || route.isPending) return
  const data = { ...form, request: request.value, commands: split(form.commands), active: split(form.active).map(uriOf), explicit: split(form.explicit).map(uriOf) }
  route.mutate({ data, params: { dry_run: true } })
}

const timings = computed(() => result.value?.timings ?? {})
const elapsed = computed(() => Object.values(timings.value).reduce((sum, value) => sum + value, 0))
const stages = computed(() => Object.entries(timings.value).map(([key, value], index) => ({ key, value, share: elapsed.value ? value / elapsed.value : 0, color: `var(--chart-${index + 1})` })))

const rank = (value: number | undefined) => (value === undefined ? '—' : String(value))

const column = columnHelper<router.Candidate>()
const columns = column.columns([
  column.display({ id: 'rank', header: () => t('debug.rank'), cell: ({ row }) => row.index + 1, meta: { muted: true } }),
  column.accessor('uri', {
    header: () => t('term.skill'),
    cell: ({ row }) =>
      h('span', { class: 'flex items-center gap-2' }, [
        h(Uri, { uri: row.original.uri }),
        row.original.selected ? h(Badge, { variant: 'green', dot: true }, () => t('debug.chosen')) : null,
        row.original.substitute ? h(Badge, { variant: 'orange', dot: true }, () => t('debug.alternative')) : null,
      ]),
  }),
  column.accessor('version', { header: () => t('term.version'), meta: { class: 'font-mono text-xs' } }),
  column.accessor((row) => row.ranks.lexicon, { id: 'lexicon', header: () => t('debug.ranks.lexicon'), cell: ({ getValue }) => rank(getValue()), meta: { align: 'end' } }),
  column.accessor((row) => row.ranks.grams, { id: 'grams', header: () => t('debug.ranks.grams'), cell: ({ getValue }) => rank(getValue()), meta: { align: 'end' } }),
  column.accessor((row) => row.ranks.dense, { id: 'dense', header: () => t('debug.ranks.dense'), cell: ({ getValue }) => rank(getValue()), meta: { align: 'end' } }),
  column.accessor('fused', { header: () => t('debug.fused'), cell: ({ getValue }) => getValue().toFixed(3), meta: { align: 'end' } }),
  column.accessor('score', { header: () => t('debug.score'), cell: ({ getValue }) => getValue()?.toFixed(1) ?? '—', meta: { align: 'end' } }),
  column.accessor('probability', {
    header: () => t('debug.probability'),
    cell: ({ getValue }) => h('span', { class: (getValue() ?? 0) >= 0.8 ? 'font-semibold text-good' : '' }, getValue()?.toFixed(2) ?? '—'),
    meta: { align: 'end' },
  }),
  column.accessor('evidence', {
    header: () => t('debug.evidence'),
    cell: ({ row }) =>
      h('ul', { class: 'max-w-80 space-y-0.5 py-1 text-xs' }, [
        h('li', { class: 'text-foreground/80' }, t(`reason.${row.original.reason}`)),
        row.original.question ? h('li', { class: 'text-muted-foreground' }, t('debug.question', { question: row.original.question })) : null,
        row.original.evidence ? h('li', { class: 'text-muted-foreground' }, row.original.evidence) : null,
        ...row.original.requires.map((uri) => h('li', { class: 'text-muted-foreground' }, t('debug.requires', { uri: short(uri) }))),
      ]),
  }),
])

const table = useDataTable({ columns, data: computed(() => result.value?.candidates ?? []) })
</script>

<template>
  <Page :title="t('debug.title')" :description="t('debug.description')">
    <div class="grid items-start gap-4 xl:grid-cols-[1.55fr_1fr]">
      <Panel :title="t('debug.request')">
        <InputGroup class="shadow-none">
          <InputGroupTextarea
            v-model="request"
            rows="5"
            :placeholder="t('debug.sample')"
            :aria-label="t('debug.request')"
            :aria-invalid="request.length > limit"
            @keydown.meta.enter="run"
            @keydown.ctrl.enter="run"
          />
          <InputGroupAddon align="block-end">
            <InputGroupText class="text-xs" :class="request.length > limit && 'text-bad'">
              {{ request.length > limit ? t('debug.long') : t('debug.shortcut') }}
            </InputGroupText>
            <InputGroupText class="ml-auto text-xs tabular-nums">
              {{ request.length }}/{{ limit }}
            </InputGroupText>
            <InputGroupButton variant="default" size="sm" :disabled="invalid || route.isPending" @click="run">
              <Spinner v-if="route.isPending" />
              <Play v-else />
              {{ t('debug.run') }}
            </InputGroupButton>
          </InputGroupAddon>
        </InputGroup>
        <p class="text-xs text-muted-foreground">
          {{ t('debug.identity') }}
        </p>
      </Panel>
      <Panel :title="t('debug.context')">
        <FieldGroup class="gap-4">
          <div class="grid grid-cols-2 gap-3">
            <Field v-for="item in texts" :key="item.key">
              <FieldLabel :for="item.key">
                {{ t(`debug.${item.key}`) }}
              </FieldLabel>
              <Input :id="item.key" v-model="form[item.key]" class="h-8 text-[13px] shadow-none" :placeholder="item.placeholder" />
            </Field>
            <Field>
              <FieldLabel for="os">
                {{ t('debug.os') }}
              </FieldLabel>
              <Picker id="os" v-model="form.os" :options="systems" :label="t('debug.os')" class="w-full" />
            </Field>
          </div>
          <Field orientation="horizontal">
            <FieldContent>
              <FieldLabel for="interactive">
                {{ t('debug.interactive') }}
              </FieldLabel>
            </FieldContent>
            <Switch id="interactive" v-model="form.interactive" />
          </Field>
        </FieldGroup>
      </Panel>
    </div>

    <Panel :title="t('debug.result')">
      <div v-if="route.isPending" class="flex items-center justify-center gap-2 py-12 text-muted-foreground">
        <Spinner />
        {{ t('debug.running') }}
      </div>
      <p v-else-if="!result" class="py-12 text-center text-muted-foreground">
        {{ t('debug.idle') }}
      </p>
      <template v-else>
        <div class="grid gap-4 lg:grid-cols-[auto_1fr]">
          <div class="flex items-center gap-3 rounded-lg border px-4 py-3">
            <Enum kind="choice" :value="result.decision" dot />
            <span class="font-medium">{{ t('debug.summary', { n: result.skills.length, ms: n(elapsed, 'integer') }) }}</span>
            <span class="text-xs text-muted-foreground">{{ t('debug.fallback') }} {{ result.fallback ? t(`fallback.${result.fallback}`) : t('ui.none') }}</span>
          </div>
          <div class="space-y-2">
            <p class="text-xs text-muted-foreground">
              {{ t('debug.timings') }}
            </p>
            <div class="flex h-2.5 overflow-hidden rounded-full bg-muted" aria-hidden="true">
              <span v-for="stage in stages" :key="stage.key" class="h-full" :style="{ width: `${stage.share * 100}%`, background: stage.color }" />
            </div>
            <ul class="flex flex-wrap gap-x-4 gap-y-1 text-xs">
              <li v-for="stage in stages" :key="stage.key" class="flex items-center gap-1.5">
                <span class="size-2 rounded-[2px]" :style="{ background: stage.color }" aria-hidden="true" />
                <span class="text-muted-foreground">{{ t(`debug.stages.${stage.key}`) }}</span>
                <span class="tabular-nums">{{ t('debug.ms', { n: n(stage.value, 'integer') }) }}</span>
              </li>
            </ul>
          </div>
        </div>
      </template>
    </Panel>

    <Panel v-if="!route.isPending && result" :title="t('debug.candidates')" :description="t('debug.candidatesNote')" flush>
      <DataTable :table="table" />
    </Panel>
  </Page>
</template>
