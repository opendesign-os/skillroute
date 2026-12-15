<script setup lang="ts">
import type { Result } from '@skillroute/models/ingest'
import { FileArchive, FileUp, Upload, X } from '@lucide/vue'
import { columnHelper, DataTable, Enum, Page, Panel, Picker, useDataTable } from '@skillroute/components'
import { useOptions } from '@skillroute/composables'
import { Badge } from '@skillroute/shadcn/components/badge'
import { Button } from '@skillroute/shadcn/components/button'
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@skillroute/shadcn/components/field'
import { useUpload } from '@skillroute/queries/ingest'
import { Spinner } from '@skillroute/shadcn/components/spinner'
import { useDropZone, useFileDialog } from '@vueuse/core'
import { computed, h, reactive, ref, useTemplateRef, watchEffect } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { Uri } from '../../components'
import { useViewer } from '../../composables'
import { affected, channels, versionOf } from '../../utils'

const { t, n } = useI18n()
const channelOptions = useOptions('channel', channels)

const limit = 64 * 1024 * 1024
const { owned, profile } = useViewer()
const prefixes = computed(() => owned.value.map((item) => ({ value: item.prefix, label: item.prefix })))
const namespace = ref('')
const results = ref<Result[]>([])

watchEffect(() => {
  if (namespace.value || !owned.value.length) return
  namespace.value = owned.value.find((item) => item.prefix === profile.value.user)?.prefix ?? owned.value[0]!.prefix
})
const channel = ref('stable')
const file = ref<File | null>(null)

const zone = useTemplateRef<HTMLElement>('zone')
const { isOverDropZone } = useDropZone(zone, { multiple: false, onDrop: (files) => (file.value = files?.[0] ?? null) })
const dialog = useFileDialog({ accept: '.zip,application/zip', multiple: false, reset: true })
dialog.onChange((files) => (file.value = files?.[0] ?? null))

const problem = computed(() => {
  if (!file.value) return ''
  if (!/\.zip$/i.test(file.value.name)) return t('upload.zipOnly')
  if (file.value.size > limit) return t('upload.tooLarge')
  return ''
})

const upload = reactive(useUpload({ mutation: { meta: { invalidates: affected } } }))

function submit() {
  const archive = file.value
  if (!archive || problem.value) return
  upload.mutate({ data: archive, params: { namespace: namespace.value, channel: channel.value } }, {
    onSuccess: (response) => {
      file.value = null
      results.value = response.results
      const summary = {
        created: response.results.filter((item) => item.created).length,
        existing: response.results.filter((item) => !item.created && !item.error).length,
        failed: response.results.filter((item) => item.error).length,
      }
      const message = t('upload.done', summary)
      if (summary.failed) toast.warning(message)
      else toast.success(message)
    },
  })
}

const size = (bytes: number) => `${n(bytes / 1024 / 1024, 'decimal')} MiB`

const rules = computed(() => (['files', 'paths', 'links', 'nested', 'name'] as const).map((key) => t(`upload.rules.${key}`)))

const column = columnHelper<Result>()
const columns = column.columns([
  column.accessor('uri', { header: () => t('term.skill'), cell: ({ row }) => h(Uri, { uri: row.original.uri, link: !row.original.error }) }),
  column.accessor('version', { header: () => t('term.version'), cell: ({ row }) => (row.original.version ? versionOf({ id: row.original.version, label: row.original.label }) : '—'), meta: { class: 'font-mono text-xs' } }),
  column.accessor('created', {
    header: () => t('upload.status'),
    cell: ({ row }) => {
      if (row.original.error) return h(Badge, { variant: 'red', dot: true }, () => t('upload.failed'))
      return row.original.created ? h(Badge, { variant: 'green', dot: true }, () => t('upload.created')) : h(Badge, { variant: 'gray', dot: true }, () => t('upload.existing'))
    },
  }),
  column.accessor('state', {
    header: () => t('term.status'),
    cell: ({ getValue }) => (getValue() ? h(Enum, { kind: 'state', value: getValue()! }) : '—'),
  }),
  column.accessor('findings', {
    header: () => t('term.findings'),
    cell: ({ row }) =>
      h('ul', { class: 'space-y-1 py-1' }, [
        row.original.error ? h('li', { class: 'text-bad' }, row.original.error) : null,
        ...row.original.findings.map((finding) =>
          h('li', { class: 'flex items-start gap-2' }, [
            h(Enum, { kind: 'severity', value: finding.severity }),
            h('span', { class: 'font-mono text-xs text-muted-foreground' }, finding.field),
            h('span', { class: 'min-w-0' }, finding.message),
          ]),
        ),
        !row.original.error && !row.original.findings.length ? h('li', { class: 'text-muted-foreground' }, t('ui.none')) : null,
      ]),
  }),
])

const table = useDataTable({ columns, data: results })
</script>

<template>
  <Page :title="t('upload.title')" :description="t('upload.description')">
    <div class="grid items-start gap-4 xl:grid-cols-[1.55fr_1fr]">
      <Panel :title="t('upload.form')">
        <FieldGroup>
          <div class="grid gap-4 sm:grid-cols-2">
            <Field>
              <FieldLabel for="namespace">
                {{ t('term.namespace') }}
              </FieldLabel>
              <Picker id="namespace" v-model="namespace" :options="prefixes" :label="t('term.namespace')" class="w-full" />
            </Field>
            <Field>
              <FieldLabel for="channel">
                {{ t('term.channel') }}
              </FieldLabel>
              <Picker id="channel" v-model="channel" :options="channelOptions" :label="t('term.channel')" class="w-full" />
              <FieldDescription>{{ t('upload.channel') }}</FieldDescription>
            </Field>
          </div>
          <div
            ref="zone"
            class="flex flex-col items-center gap-3 rounded-xl border border-dashed p-8 text-center transition-colors"
            :class="isOverDropZone ? 'border-primary bg-primary/5' : 'bg-muted/40'"
          >
            <span class="grid size-10 place-items-center rounded-lg bg-primary/10 text-primary" aria-hidden="true">
              <FileUp class="size-5" />
            </span>
            <div class="space-y-1">
              <p class="font-medium">
                {{ t('upload.drop') }}
              </p>
              <p class="text-xs text-muted-foreground">
                {{ t('upload.hint') }}
              </p>
            </div>
            <Button variant="outline" size="sm" @click="dialog.open()">
              {{ t('upload.choose') }}
            </Button>
          </div>
          <Field v-if="file" :data-invalid="!!problem || undefined">
            <div class="flex items-center gap-3 rounded-lg border px-3 py-2.5" :class="problem && 'border-bad/40'">
              <FileArchive class="size-4 text-muted-foreground" aria-hidden="true" />
              <span class="min-w-0 flex-1 truncate font-medium">{{ file.name }}</span>
              <span class="text-xs text-muted-foreground tabular-nums">{{ size(file.size) }}</span>
              <Button variant="ghost" size="icon-xs" :aria-label="t('ui.remove')" :disabled="upload.isPending" @click="file = null">
                <X />
              </Button>
            </div>
            <FieldError v-if="problem" :errors="[problem]" />
          </Field>
          <div class="flex items-center justify-end gap-3">
            <span v-if="upload.isPending" class="text-xs text-muted-foreground">{{ t('upload.working') }}</span>
            <Button size="sm" :disabled="!file || !!problem || !namespace || upload.isPending" @click="submit">
              <Spinner v-if="upload.isPending" />
              <Upload v-else />
              {{ t('upload.submit') }}
            </Button>
          </div>
        </FieldGroup>
      </Panel>
      <Panel :title="t('upload.rules.title')">
        <ol class="space-y-3">
          <li v-for="(rule, index) in rules" :key="rule" class="flex gap-3">
            <span class="grid size-5 shrink-0 place-items-center rounded-full bg-primary/10 text-xs font-semibold text-primary">{{ index + 1 }}</span>
            <span class="leading-relaxed">{{ rule }}</span>
          </li>
        </ol>
      </Panel>
    </div>

    <Panel :title="t('upload.result')" :description="t('upload.resultNote')" flush>
      <DataTable :table="table" />
    </Panel>
  </Page>
</template>
