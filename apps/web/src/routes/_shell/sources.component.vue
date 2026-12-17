<script setup lang="ts">
import { Copy, FolderTree, GitBranch, GitCommitHorizontal, Plus, RefreshCw, Webhook } from '@lucide/vue'
import { columnHelper, DataTable, Enum, Notice, Page, Panel, Picker, Strip, useDataTable, useFacets } from '@skillroute/components'
import { useCopy, useOptions, useTime } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { ingest, violations } from '@skillroute/queries'
import { Badge, Button, Field, FieldDescription, FieldError, FieldGroup, FieldLabel, Input, Spinner } from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { useMutation, useMutationState } from '@tanstack/vue-query'
import { computed, h, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Confirm, Modal, Problem } from '../../components'
import { useSearchParams } from '../../composables'
import { affected, channels } from '../../utils'

type Source = models.ingest.Source

const { search, update } = useSearchParams('/_shell/sources')

const { t, n } = useI18n()
const time = useTime()
const copy = useCopy()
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
const ready = form.useStore((state) => state.canSubmit)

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
  column.accessor('namespace', { header: () => t('term.namespace'), cell: ({ getValue }) => h('span', { class: 'font-medium' }, getValue()), filterFn: 'equals' }),
  column.accessor((row) => row.location.repo ?? '', { id: 'repo', header: () => t('term.repo'), meta: { class: 'max-w-64 truncate font-mono text-xs' } }),
  column.accessor((row) => row.location.ref ?? '', { id: 'ref', header: () => t('term.branch'), meta: { class: 'font-mono text-xs', from: '3xl' } }),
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

const metrics = computed(() => [
  { label: t('sources.metrics.total'), value: n(rows.value.length, 'integer') },
  { label: t('sources.metrics.ok'), value: n(rows.value.filter((source) => source.synced_at && !source.error).length, 'integer') },
  { label: t('sources.metrics.failed'), value: n(rows.value.filter((source) => source.error).length, 'integer') },
])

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

    <Panel :title="t('sources.list')" :description="t('sources.listNote')" flush>
      <DataTable :table="table" :loading="list.isPending.value">
        <template #empty>
          <Problem v-if="list.isError.value" :error="list.error.value" @retry="list.refetch()" />
          <Notice v-else :icon="GitBranch" :title="t('sources.empty')" :description="t('sources.emptyNote')" class="border-0 bg-transparent p-4 shadow-none md:p-4">
            <Button variant="outline" size="sm" @click="start">
              <Plus />
              {{ t('sources.bind') }}
            </Button>
          </Notice>
        </template>
      </DataTable>
    </Panel>

    <Panel :title="t('sources.webhook.title')" :description="t('sources.webhook.description')">
      <div class="grid gap-4 lg:grid-cols-2">
        <div class="space-y-1.5">
          <p class="text-xs text-muted-foreground">
            {{ t('sources.webhook.url') }}
          </p>
          <div class="flex items-start gap-2 rounded-lg border bg-muted/60 p-3">
            <Webhook class="mt-0.5 size-3.5 shrink-0 text-muted-foreground" aria-hidden="true" />
            <code class="min-w-0 flex-1 font-mono text-xs leading-relaxed break-all">POST {{ webhook }}</code>
            <Button variant="ghost" size="icon-xs" :aria-label="t('ui.copy')" @click="copy(webhook)">
              <Copy />
            </Button>
          </div>
        </div>
        <div class="space-y-1.5">
          <p class="text-xs text-muted-foreground">
            {{ t('sources.webhook.signature') }}
          </p>
          <div class="rounded-lg border bg-muted/60 p-3 text-xs leading-relaxed">
            {{ t('sources.webhook.signatureNote') }}
          </div>
        </div>
      </div>
      <p class="text-xs text-muted-foreground">
        {{ t('sources.webhook.note') }}
      </p>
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
      :description="unbinding ? t('sources.confirmNote', { channel: unbinding.channel ?? '' }) : ''"
      :action="t('sources.unbind')"
      :busy="unbind.isPending"
      @update:open="unbinding = null"
      @confirm="remove"
    />
  </Page>
</template>
