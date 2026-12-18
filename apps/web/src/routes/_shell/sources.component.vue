<script setup lang="ts">
import type { Tile } from '@skillroute/components'
import { CircleAlert, FolderTree, GitBranch, GitCommitHorizontal, Plus, RefreshCw } from '@lucide/vue'
import { Board, columnHelper, DataTable, Donut, Enum, Notice, Page, Panel, Picker, Strip, useDataTable, useFacets } from '@skillroute/components'
import { useLabel, useOptions, useTime } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { ingest, violations } from '@skillroute/queries'
import { Badge, Button, Field, FieldDescription, FieldError, FieldGroup, FieldLabel, Input, Item, ItemContent, ItemDescription, Skeleton, Spinner } from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { useMutation, useMutationState } from '@tanstack/vue-query'
import { computed, h, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Confirm, Entity, Modal, Problem, Snippet } from '../../components'
import { useSearchParams } from '../../composables'
import { affected, channels } from '../../utils'

type Source = models.ingest.Source

const { search, update } = useSearchParams('/_shell/sources')

const { t, n } = useI18n()
const time = useTime()
const display = useLabel()
const choices = useOptions('channel', channels)
const facets = useFacets()
const list = ingest.useListSources()
const sources = computed(() => list.data.value?.sources ?? [])
const writable = ingest.useListNamespaces()
const namespaces = computed(() => (writable.data.value?.namespaces ?? []).map((item) => ({ value: item.path, label: item.path })))

const binding = ref(false)
const bind = reactive(ingest.useBindSource({
  mutation: {
    meta: {
      invalidates: [['sources']],
      success: (source: Source) => ({ key: 'sources.done.bind', params: { repo: source.location.repo } }),
    },
  },
}))

const tainted = (repo: string) => /^[a-z][\w+.-]*:\/\/[^/]*@/i.test(repo) || /^[^/@\s]+:[^/@\s]+@/.test(repo)
const required = ({ value }: { value: string | undefined }) => (value?.trim() ? undefined : t('ui.required'))
const credential = ({ value }: { value: string | undefined }) => (value && tainted(value) ? t('sources.dialog.credential') : undefined)

const blank = (namespace: string): models.ingest.BindSourceBody => ({ kind: 'git', namespace, location: { repo: '', ref: 'main', path: '' }, channel: 'stable' })

const form = useForm({
  defaultValues: blank(''),
  validators: { onSubmit: models.ingest.BindSourceBody },
  onSubmit: ({ value }) => {
    const location = Object.fromEntries(Object.entries(value.location).map(([name, text]) => [name, text.trim()]).filter(([, text]) => text))
    bind.mutate(
      { data: { ...value, location } },
      {
        onSuccess: (source) => {
          binding.value = false
          sync.mutate(source)
        },
        onError: (error) => form.setErrorMap({ onSubmit: { fields: violations(error) } }),
      },
    )
  },
})
const ready = form.useSelector((state) => state.canSubmit)

function start() {
  form.reset(blank(search.value.namespace === 'all' ? (namespaces.value[0]?.value ?? '') : search.value.namespace))
  bind.reset()
  binding.value = true
}

const sync = reactive(useMutation({
  mutationKey: ['sources', 'sync'],
  mutationFn: (source: Source) => ingest.syncSource(source.id),
  meta: {
    invalidates: [['sources'], ...affected],
    success: (_result: unknown, source: Source) => ({ key: 'sources.done.sync', params: { repo: source.location.repo } }),
  },
}))
const syncing = useMutationState({ filters: { mutationKey: ['sources', 'sync'], status: 'pending' }, select: (mutation) => (mutation.state.variables as Source).id })

const unbinding = ref<Source | null>(null)
const unbind = reactive(ingest.useUnbindSource({
  mutation: {
    meta: {
      invalidates: [['sources']],
      success: () => ({ key: 'sources.done.unbind', params: { repo: unbinding.value?.location.repo ?? '' } }),
    },
  },
}))

function remove() {
  const source = unbinding.value
  if (source) unbind.mutate({ id: source.id }, { onSuccess: () => (unbinding.value = null) })
}

function status(source: Source) {
  if (syncing.value.includes(source.id)) return h(Badge, { variant: 'blue', dot: true }, () => t('sources.running'))
  if (source.error) return h('span', { class: 'flex items-center gap-2' }, [h(Badge, { variant: 'red', dot: true }, () => t('sources.failed')), h('span', { class: 'max-w-48 truncate text-xs text-muted-foreground', title: source.error }, source.error)])
  if (!source.synced_at) return h(Badge, { variant: 'gray', dot: true }, () => t('sources.waiting'))
  return h(Badge, { variant: 'green', dot: true }, () => t('sources.ok'))
}

const column = columnHelper<Source>()
const columns = column.columns([
  column.accessor('namespace', {
    header: () => t('term.namespace'),
    cell: ({ row }) => h(Entity, { name: row.original.namespace, detail: [row.original.location.repo, row.original.location.ref].filter(Boolean).join(' · '), class: 'max-w-80' }),
    filterFn: 'equals',
  }),
  column.accessor((row) => row.location.path ?? '', { id: 'path', header: () => t('term.path'), cell: ({ getValue }) => getValue() || t('sources.root'), meta: { muted: true, from: '4xl' } }),
  column.accessor('channel', { header: () => t('term.channel'), cell: ({ getValue }) => (getValue() ? h(Enum, { kind: 'channel', value: getValue()! }) : '—'), meta: { from: '3xl' } }),
  column.accessor('synced_at', {
    header: () => t('term.synced'),
    cell: ({ row }) =>
      row.original.synced_at
        ? h('span', { class: 'flex items-center gap-2' }, [
            h(GitCommitHorizontal, { class: 'size-3.5 text-muted-foreground', 'aria-hidden': 'true' }),
            h('span', { class: 'font-mono text-xs' }, row.original.revision?.slice(0, 7)),
            h('span', { class: 'text-xs text-muted-foreground' }, time(row.original.synced_at)),
          ])
        : h('span', { class: 'text-xs text-muted-foreground' }, t('sources.never')),
  }),
  column.accessor('error', { header: () => t('term.status'), cell: ({ row }) => status(row.original), enableSorting: false }),
  column.display({
    id: 'actions',
    cell: ({ row }) =>
      h('span', { class: 'flex justify-end gap-1.5' }, [
        h(Button, { variant: 'outline', size: 'xs', disabled: syncing.value.includes(row.original.id), onClick: () => sync.mutate(row.original) }, () => [
          syncing.value.includes(row.original.id) ? h(Spinner) : h(RefreshCw),
          t('sources.sync'),
        ]),
        h(Button, { variant: 'ghost', size: 'xs', class: 'text-bad hover:text-bad', onClick: () => (unbinding.value = row.original) }, () => t('sources.unbind')),
      ]),
  }),
])

const columnFilters = computed<Array<{ id: string; value: unknown }>>({
  get: () => (search.value.namespace === 'all' ? [] : [{ id: 'namespace', value: search.value.namespace }]),
  set: (filters) => update({ namespace: (filters.find((filter) => filter.id === 'namespace')?.value as string | undefined) ?? 'all' }),
})

const table = useDataTable({ columns, data: sources, columnFilters })

const filters = computed(() => [{ value: 'all', label: t('skills.namespaces') }, ...facets(table.getColumn('namespace'))])
const rows = computed(() => table.getFilteredRowModel().rows.map((row) => row.original))

const slice = (label: string, value: number, color?: string) => ({ label, value, detail: n(value, 'integer'), color })
const hour = 3_600_000
const ages = [['hour', 0, hour], ['day', hour, 24 * hour], ['older', 24 * hour, Infinity]] as const
const metrics = computed<Tile[]>(() => {
  const failed = rows.value.filter((source) => source.error).length
  const bound = new Set(sources.value.map((source) => source.namespace))
  const spaces = writable.data.value?.namespaces ?? []
  const covered = spaces.filter((item) => bound.has(item.path)).length
  const elapsed = rows.value.flatMap((source) => (source.synced_at ? [Date.now() - Date.parse(source.synced_at)] : []))
  return [
    {
      label: t('sources.metrics.total'),
      icon: GitBranch,
      value: n(rows.value.length, 'integer'),
      detail: t('sources.metrics.totalNote'),
      parts: [
        ...ages.map(([age, low, high]) => slice(t(`sources.metrics.ages.${age}`), elapsed.filter((value) => value >= low && value < high).length)),
        slice(t('sources.never'), rows.value.length - elapsed.length, 'var(--chart-muted)'),
      ],
    },
    {
      label: t('sources.metrics.failed'),
      icon: CircleAlert,
      color: 'var(--bad)',
      value: n(failed, 'integer'),
      detail: t('sources.metrics.failedNote'),
      parts: [
        slice(t('sources.ok'), rows.value.filter((source) => source.synced_at && !source.error).length, 'var(--good)'),
        slice(t('sources.failed'), failed, 'var(--bad)'),
        slice(t('sources.waiting'), rows.value.filter((source) => !source.synced_at && !source.error).length, 'var(--chart-muted)'),
      ],
    },
    {
      label: t('sources.metrics.namespaces'),
      icon: FolderTree,
      value: n(covered, 'integer'),
      detail: t('sources.metrics.namespacesNote'),
      parts: [slice(t('sources.metrics.bound'), covered), slice(t('sources.metrics.unbound'), spaces.length - covered)],
    },
  ]
})

const mix = computed(() => {
  const tally = new Map<string, number>()
  for (const source of rows.value) tally.set(source.channel ?? 'stable', (tally.get(source.channel ?? 'stable') ?? 0) + 1)
  return [...tally].sort((first, second) => second[1] - first[1]).map(([channel, value]) => slice(display('channel', channel), value))
})

const webhook = `${window.location.origin}/webhooks/git`
</script>

<template>
  <Page :title="t('sources.title')" :description="t('sources.description')">
    <template #actions>
      <Button size="sm" @click="start">
        <Plus />
        {{ t('sources.bind') }}
      </Button>
    </template>

    <template #filters>
      <Picker :model-value="search.namespace" :options="filters" :label="t('term.namespace')" :icon="FolderTree" @update:model-value="(namespace) => update({ namespace })" />
    </template>

    <Strip :items="metrics" />

    <Board class="xl:grid-cols-3">
      <Panel class="xl:col-span-2" :title="t('sources.webhook.title')" :description="t('sources.webhook.description')">
        <div class="grid gap-4 lg:grid-cols-2">
          <Snippet :label="t('sources.webhook.url')" :value="webhook" />
          <div class="space-y-1.5">
            <p class="text-xs text-muted-foreground">
              {{ t('sources.webhook.signature') }}
            </p>
            <Item variant="muted" size="sm" class="border-border p-3">
              <ItemContent>
                <ItemDescription class="line-clamp-none text-xs leading-relaxed text-foreground">
                  {{ t('sources.webhook.signatureNote') }}
                </ItemDescription>
              </ItemContent>
            </Item>
          </div>
        </div>
        <p class="text-xs text-muted-foreground">
          {{ t('sources.webhook.note') }}
        </p>
      </Panel>

      <Panel :title="t('sources.mix.title')" :description="t('sources.mix.description')">
        <Skeleton v-if="list.isPending.value" class="h-60 w-full" />
        <Notice v-else-if="!mix.length" :icon="GitBranch" :description="t('sources.empty')" class="flex-1" />
        <Donut v-else :parts="mix" pie />
      </Panel>
    </Board>

    <Panel :title="t('sources.list')" :description="t('sources.listNote')" flush>
      <template #badges>
        <Badge v-if="rows.length" variant="count">{{ t('sources.count', { n: rows.length }, rows.length) }}</Badge>
      </template>
      <DataTable :table="table" :loading="list.isPending.value">
        <template #empty>
          <Problem v-if="list.isError.value" :error="list.error.value" @retry="list.refetch()" />
          <Notice v-else :icon="GitBranch" :title="t('sources.empty')" :description="t('sources.emptyNote')">
            <Button variant="outline" size="sm" @click="start">
              <Plus />
              {{ t('sources.bind') }}
            </Button>
          </Notice>
        </template>
      </DataTable>
    </Panel>

    <Modal
      v-model:open="binding"
      :title="t('sources.dialog.title')"
      :description="t('sources.dialog.description')"
      :action="t('sources.bind')"
      :busy="bind.isPending"
      :disabled="!ready"
      @submit="form.handleSubmit()"
    >
      <FieldGroup>
        <form.Field v-slot="{ field }" name="namespace" :validators="{ onSubmit: required }">
          <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
            <FieldLabel :for="field.name">
              {{ t('term.namespace') }}
            </FieldLabel>
            <Picker :id="field.name" :model-value="field.state.value" :options="namespaces" :label="t('term.namespace')" class="w-full" @update:model-value="field.handleChange" />
            <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
          </Field>
        </form.Field>
        <form.Field v-slot="{ field }" name="location.repo" :validators="{ onChange: credential, onSubmit: required }">
          <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
            <FieldLabel :for="field.name">
              {{ t('term.repo') }}
            </FieldLabel>
            <Input
              :id="field.name"
              :model-value="field.state.value"
              class="font-mono shadow-none"
              :placeholder="t('sources.dialog.repo')"
              :aria-invalid="field.state.meta.errors.length > 0"
              @update:model-value="(value) => field.handleChange(String(value))"
              @blur="field.handleBlur"
            />
            <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
            <FieldDescription v-else>
              {{ t('sources.dialog.allowed') }}
            </FieldDescription>
          </Field>
        </form.Field>
        <div class="grid grid-cols-2 gap-4">
          <form.Field v-slot="{ field }" name="location.ref" :validators="{ onSubmit: required }">
            <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
              <FieldLabel :for="field.name">
                {{ t('term.branch') }}
              </FieldLabel>
              <Input
                :id="field.name"
                :model-value="field.state.value"
                class="font-mono shadow-none"
                :aria-invalid="field.state.meta.errors.length > 0"
                @update:model-value="(value) => field.handleChange(String(value))"
                @blur="field.handleBlur"
              />
              <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
            </Field>
          </form.Field>
          <form.Field v-slot="{ field }" name="location.path">
            <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
              <FieldLabel :for="field.name">
                {{ t('term.path') }}
              </FieldLabel>
              <Input
                :id="field.name"
                :model-value="field.state.value"
                class="font-mono shadow-none"
                :placeholder="t('sources.dialog.path')"
                @update:model-value="(value) => field.handleChange(String(value))"
                @blur="field.handleBlur"
              />
              <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
            </Field>
          </form.Field>
        </div>
        <form.Field v-slot="{ field }" name="channel">
          <Field>
            <FieldLabel :for="field.name">
              {{ t('term.channel') }}
            </FieldLabel>
            <Picker :id="field.name" :model-value="field.state.value ?? 'stable'" :options="choices" :label="t('term.channel')" class="w-full" @update:model-value="field.handleChange" />
            <FieldDescription>{{ t('sources.dialog.channel') }}</FieldDescription>
          </Field>
        </form.Field>
      </FieldGroup>
    </Modal>

    <Confirm
      :open="unbinding !== null"
      :title="unbinding ? t('sources.confirm', { repo: unbinding.location.repo ?? '', ref: unbinding.location.ref ?? '' }) : ''"
      :description="unbinding ? t('sources.confirmNote', { channel: display('channel', unbinding.channel ?? 'stable') }) : ''"
      :action="t('sources.unbind')"
      :busy="unbind.isPending"
      @update:open="unbinding = null"
      @confirm="remove"
    />
  </Page>
</template>
