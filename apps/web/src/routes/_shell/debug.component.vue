<script setup lang="ts">
import type { Candidate } from '@skillroute/models'
import { Copy, Play } from '@lucide/vue'
import { columnHelper, DataTable, Page, Panel, Picker, Tag } from '@skillroute/components'
import { useCopy } from '@skillroute/composables'
import { Button } from '@skillroute/shadcn/components/button'
import { Field, FieldContent, FieldDescription, FieldGroup, FieldLabel } from '@skillroute/shadcn/components/field'
import { Input } from '@skillroute/shadcn/components/input'
import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupText, InputGroupTextarea } from '@skillroute/shadcn/components/input-group'
import { Spinner } from '@skillroute/shadcn/components/spinner'
import { Switch } from '@skillroute/shadcn/components/switch'
import { useMutation } from '@tanstack/vue-query'
import { computed, h, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Uri from '../../components/Uri.vue'
import { decisions, short } from '../../display'
import { candidates, marks, routing } from '../../samples'
import { store } from '../../store'

const { t, n } = useI18n()
const copy = useCopy()

const limit = 2000
const request = ref(t('debug.sample'))
const form = reactive({
  languages: 'python, typescript',
  os: 'linux',
  commands: 'git, docker, kubectl',
  harness: 'claude-code',
  active: '',
  explicit: '',
  interactive: true,
  local: true,
})
const systems = ['linux', 'darwin', 'windows'].map((value) => ({ value, label: value }))
const texts = [
  { key: 'languages', placeholder: '' },
  { key: 'commands', placeholder: '' },
  { key: 'harness', placeholder: '' },
  { key: 'active', placeholder: 'acme/billing/invoices' },
  { key: 'explicit', placeholder: 'acme/devops/rollback' },
] as const

const split = (value: string) => value.split(',').map((item) => item.trim()).filter(Boolean)
const invalid = computed(() => !request.value.trim() || request.value.length > limit)

const route = reactive(useMutation({ mutationFn: store.debug.route }))
const result = computed(() => route.data ?? routing)

function run() {
  if (invalid.value || route.isPending) return
  route.mutate({
    request: request.value,
    context: { ...form, languages: split(form.languages), commands: split(form.commands), active: split(form.active), explicit: split(form.explicit) },
  })
}

const elapsed = computed(() => Object.values(result.value.timings).reduce((sum, value) => sum + value, 0))
const stages = computed(() => Object.entries(result.value.timings).map(([key, value], index) => ({ key, value, share: value / elapsed.value, color: `var(--chart-${index + 1})` })))

const rank = (value: number | null | undefined) => (value === null || value === undefined ? '—' : String(value))

const column = columnHelper<Candidate>()
const columns = column.columns([
  column.display({ id: 'rank', header: () => t('debug.rank'), cell: ({ row }) => row.index + 1, meta: { muted: true } }),
  column.accessor('uri', {
    header: () => t('term.skill'),
    cell: ({ row }) =>
      h('span', { class: 'flex items-center gap-2' }, [
        h(Uri, { uri: row.original.uri }),
        marks[row.original.uri] === 'chosen' ? h(Tag, { tone: 'green', dot: true }, () => t('debug.chosen')) : null,
        marks[row.original.uri] === 'alternative' ? h(Tag, { tone: 'orange', dot: true }, () => t('debug.alternative')) : null,
      ]),
  }),
  column.accessor('version', { header: () => t('term.version'), meta: { mono: true } }),
  column.accessor('ranks.lexicon', { header: 'lexicon', cell: ({ getValue }) => rank(getValue()), meta: { align: 'end' } }),
  column.accessor('ranks.grams', { header: 'grams', cell: ({ getValue }) => rank(getValue()), meta: { align: 'end' } }),
  column.accessor('ranks.dense', { header: 'dense', cell: ({ getValue }) => rank(getValue()), meta: { align: 'end' } }),
  column.accessor('fused', { header: () => t('debug.fused'), cell: ({ getValue }) => getValue().toFixed(3), meta: { align: 'end' } }),
  column.accessor('score', { header: () => t('debug.score'), cell: ({ getValue }) => getValue()?.toFixed(1) ?? '—', meta: { align: 'end' } }),
  column.accessor('p', {
    header: () => t('debug.p'),
    cell: ({ getValue }) => h('span', { class: getValue() >= 0.8 ? 'font-semibold text-good' : '' }, getValue().toFixed(2)),
    meta: { align: 'end' },
  }),
  column.accessor('reasons', {
    header: () => t('debug.evidence'),
    cell: ({ row }) =>
      h('ul', { class: 'max-w-80 space-y-0.5 py-1 text-xs' }, [
        ...row.original.reasons.map((reason) => h('li', { class: 'text-foreground/80' }, reason)),
        ...row.original.evidence.map((item) => h('li', { class: 'text-muted-foreground' }, item)),
        ...row.original.requires.map((uri) => h('li', { class: 'text-muted-foreground' }, t('debug.requires', { uri: short(uri) }))),
      ]),
  }),
])
</script>

<template>
  <Page :title="t('debug.title')" :description="t('debug.description')">
    <div class="grid items-start gap-4 xl:grid-cols-[1.55fr_1fr]">
      <Panel :title="t('debug.request')">
        <InputGroup class="shadow-none">
          <InputGroupTextarea
            v-model="request"
            rows="5"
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
              <Picker id="os" v-model="form.os" :options="systems" size="sm" class="w-full" />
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
          <Field orientation="horizontal">
            <FieldContent>
              <FieldLabel for="local">
                {{ t('debug.local') }}
              </FieldLabel>
              <FieldDescription>{{ t('debug.localNote') }}</FieldDescription>
            </FieldContent>
            <Switch id="local" v-model="form.local" />
          </Field>
        </FieldGroup>
      </Panel>
    </div>

    <Panel :title="t('debug.result')">
      <template #actions>
        <span class="flex items-center gap-2 text-xs text-muted-foreground">
          {{ t('debug.trace') }}
          <code class="font-mono">{{ result.trace }}</code>
          <Button variant="ghost" size="icon-xs" :aria-label="t('ui.copy')" @click="copy(result.trace)">
            <Copy />
          </Button>
        </span>
      </template>
      <div v-if="route.isPending" class="flex items-center justify-center gap-2 py-12 text-muted-foreground">
        <Spinner />
        {{ t('debug.running') }}
      </div>
      <template v-else>
        <div class="grid gap-4 lg:grid-cols-[auto_1fr]">
          <div class="flex items-center gap-3 rounded-lg border px-4 py-3">
            <Tag :tone="decisions[result.decision]" dot>
              {{ t(`decision.${result.decision}`) }}
            </Tag>
            <span class="font-medium">{{ t('debug.summary', { n: result.skills.length, ms: n(elapsed, 'integer') }) }}</span>
            <span class="text-xs text-muted-foreground">{{ t('debug.fallback') }} {{ result.fallback ?? t('ui.none') }}</span>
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
        <template v-if="result.questions.length">
          <p class="text-xs text-muted-foreground">
            {{ t('debug.questions') }}
          </p>
          <ul class="space-y-1">
            <li v-for="question in result.questions" :key="question">
              {{ question }}
            </li>
          </ul>
        </template>
      </template>
    </Panel>

    <Panel v-if="!route.isPending" :title="t('debug.candidates')" flush>
      <template #actions>
        <span class="text-xs text-muted-foreground">{{ t('debug.candidatesNote') }}</span>
      </template>
      <DataTable :columns="columns" :data="candidates" />
    </Panel>
  </Page>
</template>
