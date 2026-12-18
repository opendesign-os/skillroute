<script setup lang="ts">
import type { Tile } from '@skillroute/components'
import { Play, Route, Timer } from '@lucide/vue'
import { columnHelper, DataTable, Notice, Page, Panel, Picker, Strip, useDataTable } from '@skillroute/components'
import { useOptions } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { router, violations } from '@skillroute/queries'
import { Badge, Field, FieldContent, FieldError, FieldGroup, FieldLabel, Input, InputGroup, InputGroupAddon, InputGroupButton, InputGroupText, InputGroupTextarea, Spinner, Switch } from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { computed, h, reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'
import { Uri } from '../../components'
import { absolute, short } from '../../utils'

const limit = 2000

type Trace = z.input<typeof Trace>

const { t, n } = useI18n()

const Trace = models.router.CreateTraceBody.pick({ os: true, interactive: true })
  .required()
  .extend({
    request: z.string().trim().min(models.router.createTraceBodyRequestMin, { error: () => t('ui.required') }).max(limit, { error: () => t('debug.long') }),
    commands: z.string(),
    active: z.string(),
    explicit: z.string(),
  })

const systems = useOptions('os', ['linux', 'macos', 'windows'])
const texts = [
  { key: 'commands', placeholder: 'git, python3' },
  { key: 'active', placeholder: 'acme/billing/invoices' },
  { key: 'explicit', placeholder: 'acme/devops/rollback' },
] as const

const split = (value: string) => value.split(',').map((item) => item.trim()).filter(Boolean)

const route = reactive(router.useCreateTrace())
const result = computed(() => route.data)

const form = useForm({
  defaultValues: { request: '', os: 'linux', commands: '', active: '', explicit: '', interactive: true } as Trace,
  validators: { onSubmit: Trace },
  onSubmit: ({ value }) =>
    route.mutate(
      { data: { ...value, commands: value.commands.trim() ? split(value.commands) : undefined, active: split(value.active).map(absolute), explicit: split(value.explicit).map(absolute) }, params: { dry_run: true } },
      { onError: (error) => form.setErrorMap({ onSubmit: { fields: Object.fromEntries(Object.entries(violations(error)).map(([name, message]) => [name.split('.')[0], message])) } }) },
    ),
})
const draft = form.useSelector((state) => state.values.request)
const ready = form.useSelector((state) => state.canSubmit)

const run = () => !route.isPending && form.handleSubmit()

const timings = computed(() => result.value?.timings ?? {})
const elapsed = computed(() => Object.values(timings.value).reduce((sum, value) => sum + value, 0))

const outcome = computed<Tile[]>(() => {
  const found = result.value
  if (!found) return []
  const selected = found.candidates.filter((item) => item.selected).length
  const substitutes = found.candidates.filter((item) => !item.selected && item.substitute).length
  const slice = (label: string, value: number) => ({ label, value, detail: n(value, 'integer') })
  return [
    {
      label: t('debug.decision'),
      icon: Route,
      value: t(`choice.${found.decision}`),
      detail: `${t('debug.fallback')} ${found.fallback ? t(`fallback.${found.fallback}`) : t('ui.none')}`,
      mark: 'tally',
      parts: [slice(t('debug.chosen'), selected), slice(t('debug.alternative'), substitutes), slice(t('debug.rest'), found.candidates.length - selected - substitutes)],
    },
    {
      label: t('debug.timings'),
      icon: Timer,
      value: t('debug.ms', { n: n(elapsed.value, 'integer') }),
      detail: t('debug.summary', { n: found.skills.length, ms: n(elapsed.value, 'integer') }),
      parts: Object.entries(timings.value).map(([key, value]) => ({ label: t(`debug.stages.${key}`), value, detail: t('debug.ms', { n: n(value, 'integer') }) })),
    },
  ]
})

const rank = (value: number | undefined) => (value === undefined ? '—' : String(value))

const column = columnHelper<models.router.Candidate>()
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
      h('span', { class: 'flex max-w-80 flex-col gap-0.5 py-1 text-xs' }, [
        h('span', { class: 'text-foreground/80' }, t(`reason.${row.original.reason}`)),
        row.original.question ? h('span', { class: 'text-muted-foreground' }, t('debug.question', { question: row.original.question })) : null,
        row.original.evidence ? h('span', { class: 'text-muted-foreground' }, row.original.evidence) : null,
        ...row.original.requires.map((uri) => h('span', { class: 'text-muted-foreground' }, t('debug.requires', { uri: short(uri) }))),
      ]),
  }),
])

const table = useDataTable({ columns, data: computed(() => result.value?.candidates ?? []) })
</script>

<template>
  <Page :title="t('debug.title')" :description="t('debug.description')">
    <form class="grid items-start gap-4 xl:grid-cols-[1.55fr_1fr]" @submit.prevent="run">
      <Panel :title="t('debug.request')">
        <form.Field v-slot="{ field }" name="request">
          <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
            <InputGroup class="shadow-none">
              <InputGroupTextarea
                :model-value="field.state.value"
                rows="5"
                :placeholder="t('debug.sample')"
                :aria-label="t('debug.request')"
                :aria-invalid="field.state.meta.errors.length > 0 || draft.length > limit"
                @update:model-value="(value: string | number) => field.handleChange(String(value))"
                @blur="field.handleBlur"
                @keydown.meta.enter="run"
                @keydown.ctrl.enter="run"
              />
              <InputGroupAddon align="block-end">
                <InputGroupText class="text-xs" :class="draft.length > limit && 'text-bad'">
                  {{ draft.length > limit ? t('debug.long') : t('debug.shortcut') }}
                </InputGroupText>
                <InputGroupText class="ml-auto text-xs tabular-nums">
                  {{ draft.length }}/{{ limit }}
                </InputGroupText>
                <InputGroupButton type="submit" variant="default" size="sm" :disabled="!ready || route.isPending">
                  <Spinner v-if="route.isPending" />
                  <Play v-else />
                  {{ t('debug.run') }}
                </InputGroupButton>
              </InputGroupAddon>
            </InputGroup>
            <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
          </Field>
        </form.Field>
        <p class="text-xs text-muted-foreground">
          {{ t('debug.identity') }}
        </p>
      </Panel>
      <Panel :title="t('debug.context')">
        <FieldGroup class="gap-4">
          <div class="grid grid-cols-2 gap-3">
            <form.Field v-for="item in texts" :key="item.key" v-slot="{ field }" :name="item.key">
              <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
                <FieldLabel :for="field.name">
                  {{ t(`debug.${item.key}`) }}
                </FieldLabel>
                <Input
                  :id="field.name"
                  :model-value="field.state.value"
                  class="h-8 text-[13px] shadow-none"
                  :placeholder="item.placeholder"
                  :aria-invalid="field.state.meta.errors.length > 0"
                  @update:model-value="(value) => field.handleChange(String(value))"
                  @blur="field.handleBlur"
                />
                <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
              </Field>
            </form.Field>
            <form.Field v-slot="{ field }" name="os">
              <Field>
                <FieldLabel :for="field.name">
                  {{ t('debug.os') }}
                </FieldLabel>
                <Picker :id="field.name" :model-value="field.state.value" :options="systems" :label="t('debug.os')" class="w-full" @update:model-value="field.handleChange" />
              </Field>
            </form.Field>
          </div>
          <form.Field v-slot="{ field }" name="interactive">
            <Field orientation="horizontal">
              <FieldContent>
                <FieldLabel :for="field.name">
                  {{ t('debug.interactive') }}
                </FieldLabel>
              </FieldContent>
              <Switch :id="field.name" :model-value="field.state.value" @update:model-value="field.handleChange" />
            </Field>
          </form.Field>
        </FieldGroup>
      </Panel>
    </form>

    <Panel v-if="route.isPending || !result" :title="t('debug.result')">
      <Notice v-if="route.isPending" :icon="Spinner" :description="t('debug.running')" />
      <Notice v-else :icon="Route" :description="t('debug.idle')" />
    </Panel>
    <template v-else>
      <Strip :items="outcome" />
      <Panel :title="t('debug.candidates')" :description="t('debug.candidatesNote')" flush>
        <DataTable :table="table" />
      </Panel>
    </template>
  </Page>
</template>
