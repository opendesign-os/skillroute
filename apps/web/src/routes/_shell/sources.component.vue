<script setup lang="ts">
import type { Source } from '@skillroute/models/ingest'
import { Copy, FolderTree, GitCommitHorizontal, Plus, RefreshCw, Webhook } from '@lucide/vue'
import { columnHelper, DataTable, Enum, Page, Panel, Picker, Strip, useDataTable, useFacets } from '@skillroute/components'
import { useCopy, useOptions, useTime } from '@skillroute/composables'
import { Binding } from '@skillroute/models/ingest'
import { violations } from '@skillroute/queries'
import { syncSource, useBindSource, useListSources, useUnbindSource } from '@skillroute/queries/ingest'
import { Badge } from '@skillroute/shadcn/components/badge'
import { Button } from '@skillroute/shadcn/components/button'
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@skillroute/shadcn/components/field'
import { Input } from '@skillroute/shadcn/components/input'
import { Spinner } from '@skillroute/shadcn/components/spinner'
import { useForm } from '@tanstack/vue-form'
import { useMutation, useMutationState } from '@tanstack/vue-query'
import { computed, h, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Confirm, Modal } from '../../components'
import { useEmpty, useSearchParams, useViewer } from '../../composables'
import { channels } from '../../utils'

const { search, update } = useSearchParams('/_shell/sources')

const { t, n } = useI18n()
const time = useTime()
const copy = useCopy()
const channelOptions = useOptions('channel', channels)
const empty = useEmpty()
const facets = useFacets()
const { owned } = useViewer()
const list = useListSources()
const sources = computed(() => list.data.value?.sources ?? [])

const prefixes = computed(() => owned.value.map((item) => ({ value: item.prefix, label: item.prefix })))

const binding = ref(false)
const bind = reactive(useBindSource({
  mutation: {
    meta: {
      invalidates: [['sources'], ['events']],
      success: (source: Source) => ({ key: 'sources.done.bind', params: { repo: source.location.repo } }),
    },
  },
}))

const tainted = (repo: string) => /^[a-z][\w+.-]*:\/\/[^/]*@/i.test(repo) || /^[^/@\s]+:[^/@\s]+@/.test(repo)
const required = ({ value }: { value: string | undefined }) => (value?.trim() ? undefined : t('sources.dialog.required'))
const credential = ({ value }: { value: string | undefined }) => (value && tainted(value) ? t('sources.dialog.credential') : undefined)

const form = useForm({
  defaultValues: { kind: 'git', namespace: '', location: { repo: '', ref: 'main', path: '' }, channel: 'stable' } as Binding,
  validators: { onSubmit: Binding },
  onSubmit: ({ value }) => {
    const location = Object.fromEntries(Object.entries(value.location).map(([name, text]) => [name, text.trim()]))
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
  form.reset({ kind: 'git', namespace: search.value.namespace === 'all' ? (owned.value[0]?.prefix ?? '') : search.value.namespace, location: { repo: '', ref: 'main', path: '' }, channel: 'stable' })
  bind.reset()
  binding.value = true
}

const sync = reactive(useMutation({
  mutationKey: ['sources', 'sync'],
  mutationFn: (source: Source) => syncSource(source.id),
  meta: {
    invalidates: [['sources'], ['skills'], ['events'], ['reviews']],
    success: (_result: unknown, source: Source) => ({ key: 'sources.done.sync', params: { repo: source.location.repo } }),
  },
}))
const syncing = useMutationState({ filters: { mutationKey: ['sources', 'sync'], status: 'pending' }, select: (mutation) => (mutation.state.variables as Source).id })

const unbinding = ref<Source | null>(null)
const unbind = reactive(useUnbindSource({
  mutation: {
    meta: {
      invalidates: [['sources'], ['events']],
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
  column.accessor('location.repo', { header: () => t('term.repo'), meta: { class: 'font-mono text-xs' } }),
  column.accessor('location.ref', { header: () => t('term.branch'), meta: { class: 'font-mono text-xs' } }),
  column.accessor('location.path', { header: () => t('term.path'), cell: ({ getValue }) => getValue() || t('sources.root'), meta: { muted: true } }),
  column.accessor('channel', { header: () => t('term.channel'), cell: ({ getValue }) => h(Enum, { kind: 'channel', value: getValue() }) }),
  column.accessor('synced_at', {
    header: () => t('term.synced'),
    cell: ({ row }) =>
      row.original.synced_at
        ? h('span', { class: 'flex items-center gap-2' }, [
            h(GitCommitHorizontal, { class: 'size-3.5 text-muted-foreground', 'aria-hidden': 'true' }),
            h('span', { class: 'font-mono text-xs' }, row.original.revision),
            h('span', { class: 'text-xs text-muted-foreground' }, time(row.original.synced_at)),
          ])
        : h('span', { class: 'text-xs text-muted-foreground' }, t('sources.never')),
  }),
  column.accessor('error', { header: () => t('term.status'), cell: ({ row }) => status(row.original) }),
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

const namespaces = computed(() => [{ value: 'all', label: t('namespaces.all') }, ...facets(table.getColumn('namespace'))])
const rows = computed(() => table.getFilteredRowModel().rows.map((row) => row.original))

const metrics = computed(() => [
  { label: t('sources.metrics.total'), value: n(rows.value.length, 'integer') },
  { label: t('sources.metrics.ok'), value: n(rows.value.filter((source) => !source.error).length, 'integer') },
  { label: t('sources.metrics.failed'), value: n(rows.value.filter((source) => source.error).length, 'integer') },
])

const webhook = `${window.location.origin}/webhooks/git`
</script>

<template>
  <Page :title="t('sources.title')" :description="t('sources.description')">
    <template #actions>
      <Picker :model-value="search.namespace" :options="namespaces" :label="t('term.namespace')" :icon="FolderTree" @update:model-value="(namespace) => namespace && update({ namespace })" />
      <Button size="sm" @click="start">
        <Plus />
        {{ t('sources.bind') }}
      </Button>
    </template>

    <Strip :items="metrics" />

    <Panel :title="t('sources.list')" flush>
      <DataTable :table="table" :message="list.isLoading.value || list.isError.value ? empty(list) : t('sources.empty')">
        <template v-if="list.isSuccess.value" #empty>
          <Button variant="outline" size="sm" @click="start">
            <Plus />
            {{ t('sources.bind') }}
          </Button>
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
            {{ t('sources.webhook.secret') }}
          </p>
          <div class="rounded-lg border bg-muted/60 p-3 text-xs leading-relaxed">
            {{ t('sources.webhook.secretValue') }}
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
        <form.Field v-slot="{ field }" name="namespace">
          <Field>
            <FieldLabel :for="field.name">
              {{ t('term.namespace') }}
            </FieldLabel>
            <Picker :id="field.name" :model-value="field.state.value" :options="prefixes" :label="t('term.namespace')" class="w-full" @update:model-value="field.handleChange" />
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
                :placeholder="t('sources.dialog.ref')"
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
            <Picker :id="field.name" :model-value="field.state.value ?? ''" :options="channelOptions" :label="t('term.channel')" class="w-full" @update:model-value="field.handleChange" />
            <FieldDescription>{{ t('sources.dialog.channel') }}</FieldDescription>
          </Field>
        </form.Field>
      </FieldGroup>
    </Modal>

    <Confirm
      :open="unbinding !== null"
      :title="unbinding ? t('sources.confirm', { repo: unbinding.location.repo, ref: unbinding.location.ref }) : ''"
      :description="unbinding ? t('sources.confirmDetail', { channel: unbinding.channel }) : ''"
      :action="t('sources.unbind')"
      :busy="unbind.isPending"
      @update:open="unbinding = null"
      @confirm="remove"
    />
  </Page>
</template>
