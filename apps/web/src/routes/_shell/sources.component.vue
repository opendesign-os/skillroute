<script setup lang="ts">
import type { Source } from '@skillroute/models/ingest'
import { CircleAlert, CircleCheck, Copy, FolderTree, GitBranch, GitCommitHorizontal, Plus, RefreshCw, Webhook } from '@lucide/vue'
import { columnHelper, DataTable, Metric, Page, Panel, Picker, Tag } from '@skillroute/components'
import { useAgo, useCopy } from '@skillroute/composables'
import { invalid, invalidate } from '@skillroute/queries'
import { syncSource, useBindSource, useListSources, useUnbindSource } from '@skillroute/queries/ingest'
import { Button } from '@skillroute/shadcn/components/button'
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@skillroute/shadcn/components/field'
import { Input } from '@skillroute/shadcn/components/input'
import { Spinner } from '@skillroute/shadcn/components/spinner'
import { useMutation, useMutationState } from '@tanstack/vue-query'
import { computed, h, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { Confirm, Modal } from '../../components'
import { useEmpty, useSearchParams, useViewer } from '../../composables'
import { channelOptions } from '../../utils'

const { search, update } = useSearchParams('/_shell/sources')

const { t, n } = useI18n()
const ago = useAgo()
const copy = useCopy()
const empty = useEmpty()
const { owned } = useViewer()
const list = useListSources()
const sources = computed(() => list.data.value?.sources ?? [])
const changed = invalidate(['sources'], ['events'])

const namespaces = computed(() => [
  { value: 'all', label: t('namespaces.all') },
  ...[...new Set(sources.value.map((source) => source.namespace))].sort().map((value) => ({ value, label: value })),
])
const prefixes = computed(() => owned.value.map((item) => ({ value: item.prefix, label: item.prefix })))

const rows = computed(() => sources.value.filter((source) => search.value.namespace === 'all' || source.namespace === search.value.namespace))

const metrics = computed(() => [
  { label: t('sources.metrics.total'), icon: GitBranch, value: n(rows.value.length, 'integer') },
  { label: t('sources.metrics.ok'), icon: CircleCheck, value: n(rows.value.filter((source) => !source.error).length, 'integer') },
  { label: t('sources.metrics.failed'), icon: CircleAlert, value: n(rows.value.filter((source) => source.error).length, 'integer') },
])

const binding = ref(false)
const form = ref({ namespace: '', repo: '', ref: '', path: '', channel: '' })
const touched = ref(false)
const bind = reactive(useBindSource({ mutation: { onSuccess: changed } }))

watch(() => form.value.repo, () => bind.error && bind.reset())

const tainted = computed(() => /^[a-z][\w+.-]*:\/\/[^/]*@/i.test(form.value.repo) || /^[^/@\s]+:[^/@\s]+@/.test(form.value.repo))
const problems = computed(() => ({
  repo: tainted.value ? t('sources.dialog.credential') : touched.value && !form.value.repo.trim() ? t('sources.dialog.required') : invalid(bind.error)['body.location.repo'] ?? '',
  ref: touched.value && !form.value.ref.trim() ? t('sources.dialog.required') : '',
}))

function start() {
  form.value = { namespace: search.value.namespace === 'all' ? (owned.value[0]?.prefix ?? '') : search.value.namespace, repo: '', ref: 'main', path: '', channel: 'stable' }
  touched.value = false
  bind.reset()
  binding.value = true
}

function submit() {
  touched.value = true
  if (problems.value.repo || problems.value.ref) return
  const { namespace, repo, ref, path, channel } = form.value
  bind.mutate(
    { data: { kind: 'git', namespace, location: { repo: repo.trim(), ref: ref.trim(), path: path.trim() }, channel } },
    {
      onSuccess: (source) => {
        toast.success(t('sources.done.bind', { repo: source.location.repo }))
        binding.value = false
        sync.mutate(source)
      },
    },
  )
}

const sync = reactive(useMutation({
  mutationKey: ['sources', 'sync'],
  mutationFn: (source: Source) => syncSource(source.id),
  onSuccess: (_result, source) => toast.success(t('sources.done.sync', { repo: source.location.repo })),
  onSettled: (_result, _error, _source, _context, { client }) =>
    Promise.all([['sources'], ['skills'], ['events'], ['reviews']].map((queryKey) => client.invalidateQueries({ queryKey }))),
}))
const syncing = useMutationState({ filters: { mutationKey: ['sources', 'sync'], status: 'pending' }, select: (mutation) => (mutation.state.variables as Source).id })

const unbinding = ref<Source | null>(null)
const unbind = reactive(useUnbindSource({ mutation: { onSuccess: changed } }))

function remove() {
  const source = unbinding.value
  if (!source) return
  unbind.mutate({ id: source.id }, {
    onSuccess: () => {
      toast.success(t('sources.done.unbind', { repo: source.location.repo }))
      unbinding.value = null
    },
  })
}

function status(source: Source) {
  if (syncing.value.includes(source.id)) return h(Tag, { tone: 'blue', dot: true }, () => t('sources.running'))
  if (source.error) return h('span', { class: 'flex items-center gap-2' }, [h(Tag, { tone: 'red', dot: true }, () => t('sources.failed')), h('span', { class: 'max-w-48 truncate text-xs text-muted-foreground', title: source.error }, source.error)])
  if (!source.synced_at) return h(Tag, { dot: true }, () => t('sources.waiting'))
  return h(Tag, { tone: 'green', dot: true }, () => t('sources.ok'))
}

const column = columnHelper<Source>()
const columns = column.columns([
  column.accessor('namespace', { header: () => t('term.namespace'), cell: ({ getValue }) => h('span', { class: 'font-medium' }, getValue()) }),
  column.accessor('location.repo', { header: () => t('term.repo'), meta: { mono: true } }),
  column.accessor('location.ref', { header: () => t('term.branch'), meta: { mono: true } }),
  column.accessor('location.path', { header: () => t('term.path'), cell: ({ getValue }) => getValue() || t('sources.root'), meta: { muted: true } }),
  column.accessor('channel', { header: () => t('term.channel'), cell: ({ getValue }) => h(Tag, { tone: 'blue' }, () => getValue()) }),
  column.accessor('synced_at', {
    header: () => t('term.synced'),
    cell: ({ row }) =>
      row.original.synced_at
        ? h('span', { class: 'flex items-center gap-2' }, [
            h(GitCommitHorizontal, { class: 'size-3.5 text-muted-foreground', 'aria-hidden': 'true' }),
            h('span', { class: 'font-mono text-xs' }, row.original.revision),
            h('span', { class: 'text-xs text-muted-foreground' }, ago(row.original.synced_at)),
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

const webhook = `${window.location.origin}/webhooks/git`
</script>

<template>
  <Page :title="t('sources.title')" :description="t('sources.description')">
    <template #actions>
      <Picker :model-value="search.namespace" :options="namespaces" :label="t('term.namespace')" :icon="FolderTree" size="sm" @update:model-value="(namespace) => namespace && update({ namespace })" />
      <Button size="sm" @click="start">
        <Plus />
        {{ t('sources.bind') }}
      </Button>
    </template>

    <div class="grid gap-4 sm:grid-cols-3">
      <Metric v-for="metric in metrics" :key="metric.label" v-bind="metric" />
    </div>

    <Panel :title="t('sources.list')" flush>
      <DataTable :columns="columns" :data="rows">
        <template #empty>
          <span v-if="list.isLoading.value || list.isError.value">{{ empty(list) }}</span>
          <span v-else class="flex flex-col items-center gap-3">
            {{ t('sources.empty') }}
            <Button variant="outline" size="sm" @click="start">
              <Plus />
              {{ t('sources.bind') }}
            </Button>
          </span>
        </template>
      </DataTable>
    </Panel>

    <Panel :title="t('sources.webhook.title')">
      <template #actions>
        <span class="text-xs text-muted-foreground">{{ t('sources.webhook.description') }}</span>
      </template>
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
      :disabled="tainted"
      @submit="submit"
    >
      <FieldGroup>
        <Field>
          <FieldLabel for="namespace">
            {{ t('term.namespace') }}
          </FieldLabel>
          <Picker id="namespace" v-model="form.namespace" :options="prefixes" class="w-full" />
        </Field>
        <Field :data-invalid="!!problems.repo || undefined">
          <FieldLabel for="repo">
            {{ t('term.repo') }}
          </FieldLabel>
          <Input id="repo" v-model="form.repo" class="font-mono shadow-none" :placeholder="t('sources.dialog.repo')" :aria-invalid="!!problems.repo" />
          <FieldError v-if="problems.repo" :errors="[problems.repo]" />
          <FieldDescription v-else>
            {{ t('sources.dialog.allowed') }}
          </FieldDescription>
        </Field>
        <div class="grid grid-cols-2 gap-4">
          <Field :data-invalid="!!problems.ref || undefined">
            <FieldLabel for="ref">
              {{ t('term.branch') }}
            </FieldLabel>
            <Input id="ref" v-model="form.ref" class="font-mono shadow-none" :placeholder="t('sources.dialog.ref')" :aria-invalid="!!problems.ref" />
            <FieldError v-if="problems.ref" :errors="[problems.ref]" />
          </Field>
          <Field>
            <FieldLabel for="path">
              {{ t('term.path') }}
            </FieldLabel>
            <Input id="path" v-model="form.path" class="font-mono shadow-none" :placeholder="t('sources.dialog.path')" />
          </Field>
        </div>
        <Field>
          <FieldLabel for="channel">
            {{ t('term.channel') }}
          </FieldLabel>
          <Picker id="channel" v-model="form.channel" :options="channelOptions" class="w-full" />
          <FieldDescription>{{ t('sources.dialog.channel') }}</FieldDescription>
        </Field>
      </FieldGroup>
    </Modal>

    <Confirm
      :open="unbinding !== null"
      :title="unbinding ? t('sources.confirm', { repo: unbinding.location.repo, ref: unbinding.location.ref }) : ''"
      :detail="unbinding ? t('sources.confirmDetail', { channel: unbinding.channel }) : ''"
      :action="t('sources.unbind')"
      :busy="unbind.isPending"
      @update:open="unbinding = null"
      @confirm="remove"
    />
  </Page>
</template>
