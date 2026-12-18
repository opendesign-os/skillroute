<script setup lang="ts">
import { FileArchive, FileUp, Upload, X } from '@lucide/vue'
import { columnHelper, DataTable, Enum, Page, Panel, Picker, useDataTable } from '@skillroute/components'
import { useLabel, useOptions } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { ingest, violations } from '@skillroute/queries'
import {
  Badge,
  Button,
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
  Field,
  FieldDescription,
  FieldError,
  FieldGroup,
  FieldLabel,
  Item,
  ItemActions,
  ItemContent,
  ItemDescription,
  ItemGroup,
  ItemMedia,
  ItemTitle,
  Spinner,
} from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { useDropZone, useFileDialog } from '@vueuse/core'
import { computed, h, reactive, ref, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { z } from 'zod'
import { Uri } from '../../components'
import { affected, channels, label } from '../../utils'

const Draft = models.ingest.UploadParams.required().extend({ file: z.file().nullable() })
type Draft = z.input<typeof Draft>

const { t, n } = useI18n()
const display = useLabel()
const choices = useOptions('channel', channels)

const limit = 64 * 1024 * 1024
const list = ingest.useListNamespaces()
const namespaces = computed(() => [
  { value: '', label: t('upload.personal') },
  ...(list.data.value?.namespaces ?? []).filter((item) => item.type !== 'personal').map((item) => ({ value: item.path, label: item.path, detail: display('node', item.type) })),
])
const results = ref<models.ingest.Result[]>([])

const upload = reactive(ingest.useUpload({ mutation: { meta: { invalidates: affected } } }))

const form = useForm({
  defaultValues: { namespace: '', channel: 'stable', file: null } as Draft,
  validators: { onSubmit: Draft },
  onSubmit: ({ value }) => {
    const archive = value.file
    if (!archive) return
    upload.mutate({ data: archive, params: { namespace: value.namespace || undefined, channel: value.channel } }, {
      onSuccess: (response) => {
        form.setFieldValue('file', null)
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
      onError: (error) => form.setErrorMap({ onSubmit: { fields: violations(error) } }),
    })
  },
})
const file = form.useSelector((state) => state.values.file)
const ready = form.useSelector((state) => state.canSubmit)

const checked = ({ value }: { value: File | null }) => {
  if (!value) return undefined
  if (!/\.zip$/i.test(value.name)) return t('upload.zip')
  if (value.size > limit) return t('upload.large')
  return undefined
}

const zone = useTemplateRef<HTMLElement>('zone')
const { isOverDropZone } = useDropZone(zone, { multiple: false, onDrop: (files) => form.setFieldValue('file', files?.[0] ?? null) })
const dialog = useFileDialog({ accept: '.zip,application/zip', multiple: false, reset: true })
dialog.onChange((files) => form.setFieldValue('file', files?.[0] ?? null))

const size = (bytes: number) => t('upload.size', { n: n(bytes / 1024 / 1024, 'decimal') })

const rules = computed(() => (['files', 'paths', 'links', 'nested', 'name'] as const).map((key) => t(`upload.rules.${key}`)))

const column = columnHelper<models.ingest.Result>()
const columns = column.columns([
  column.accessor('uri', { header: () => t('term.skill'), cell: ({ row }) => h(Uri, { uri: row.original.uri, link: !row.original.error }) }),
  column.accessor('version', { header: () => t('term.version'), cell: ({ row }) => (row.original.version ? label({ id: row.original.version, label: row.original.label }) : '—'), meta: { class: 'font-mono text-xs' } }),
  column.accessor('created', {
    header: () => t('upload.outcome'),
    cell: ({ row }) => {
      if (row.original.error) return h(Badge, { variant: 'red', dot: true }, () => t('upload.failed'))
      return row.original.created ? h(Badge, { variant: 'green', dot: true }, () => t('upload.created')) : h(Badge, { variant: 'gray', dot: true }, () => t('upload.existing'))
    },
  }),
  column.accessor('state', { header: () => t('term.state'), cell: ({ getValue }) => (getValue() ? h(Enum, { kind: 'state', value: getValue()! }) : '—') }),
  column.accessor('findings', {
    header: () => t('term.findings'),
    enableSorting: false,
    cell: ({ row }) =>
      h('span', { class: 'flex flex-col gap-1 py-1' }, [
        row.original.error ? h('span', { class: 'text-bad' }, row.original.error) : null,
        ...row.original.findings.map((finding) =>
          h('span', { class: 'flex items-start gap-2' }, [
            h(Enum, { kind: 'severity', value: finding.severity }),
            h('span', { class: 'font-mono text-xs text-muted-foreground' }, display('finding', finding.field)),
            h('span', { class: 'min-w-0' }, finding.message),
          ]),
        ),
        !row.original.error && !row.original.findings.length ? h('span', { class: 'text-muted-foreground' }, t('ui.none')) : null,
      ]),
  }),
])

const table = useDataTable({ columns, data: results })
</script>

<template>
  <Page :title="t('upload.title')" :description="t('upload.description')">
    <div class="grid items-start gap-4 xl:grid-cols-[minmax(0,1.55fr)_minmax(0,1fr)]">
      <Panel :title="t('upload.form')">
        <form @submit.prevent="form.handleSubmit()">
          <FieldGroup>
            <div class="grid gap-4 sm:grid-cols-2">
              <form.Field v-slot="{ field }" name="namespace">
                <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
                  <FieldLabel :for="field.name">
                    {{ t('term.namespace') }}
                  </FieldLabel>
                  <Picker :id="field.name" :model-value="field.state.value" :options="namespaces" :label="t('term.namespace')" class="w-full" @update:model-value="field.handleChange" />
                  <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
                  <FieldDescription v-else>
                    {{ t('upload.namespace') }}
                  </FieldDescription>
                </Field>
              </form.Field>
              <form.Field v-slot="{ field }" name="channel">
                <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
                  <FieldLabel :for="field.name">
                    {{ t('term.channel') }}
                  </FieldLabel>
                  <Picker :id="field.name" :model-value="field.state.value" :options="choices" :label="t('term.channel')" class="w-full" @update:model-value="field.handleChange" />
                  <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
                  <FieldDescription v-else>
                    {{ t('upload.channel') }}
                  </FieldDescription>
                </Field>
              </form.Field>
            </div>
            <form.Field v-slot="{ field }" name="file" :validators="{ onChange: checked }">
              <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
                <div ref="zone">
                  <Empty class="border border-dashed p-8 shadow-none transition-colors md:p-8" :class="isOverDropZone ? 'border-primary bg-primary/5' : 'bg-muted/40'">
                    <EmptyHeader>
                      <EmptyMedia variant="icon" class="bg-primary/10 text-primary">
                        <FileUp />
                      </EmptyMedia>
                      <EmptyTitle class="text-sm">
                        {{ t('upload.drop') }}
                      </EmptyTitle>
                      <EmptyDescription class="text-xs">
                        {{ t('upload.hint') }}
                      </EmptyDescription>
                    </EmptyHeader>
                    <EmptyContent>
                      <Button type="button" variant="outline" size="sm" @click="dialog.open()">
                        {{ t('upload.choose') }}
                      </Button>
                    </EmptyContent>
                  </Empty>
                </div>
                <Item v-if="field.state.value" variant="outline" size="sm" :class="field.state.meta.errors.length > 0 && 'border-bad/40'">
                  <ItemMedia>
                    <FileArchive class="size-4 text-muted-foreground" />
                  </ItemMedia>
                  <ItemContent class="min-w-0">
                    <ItemTitle class="w-full truncate">
                      {{ field.state.value.name }}
                    </ItemTitle>
                  </ItemContent>
                  <ItemActions>
                    <span class="text-xs text-muted-foreground tabular-nums">{{ size(field.state.value.size) }}</span>
                    <Button type="button" variant="ghost" size="icon-xs" :aria-label="t('ui.remove')" :disabled="upload.isPending" @click="field.handleChange(null)">
                      <X />
                    </Button>
                  </ItemActions>
                </Item>
                <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
              </Field>
            </form.Field>
            <div class="flex items-center justify-end gap-3">
              <span v-if="upload.isPending" class="text-xs text-muted-foreground">{{ t('upload.working') }}</span>
              <Button type="submit" size="sm" :disabled="!file || !ready || upload.isPending">
                <Spinner v-if="upload.isPending" />
                <Upload v-else />
                {{ t('upload.submit') }}
              </Button>
            </div>
          </FieldGroup>
        </form>
      </Panel>
      <Panel :title="t('upload.rules.title')">
        <ItemGroup class="gap-1">
          <Item v-for="(rule, index) in rules" :key="rule" size="sm" class="items-start px-0 py-1.5">
            <ItemMedia class="size-5 rounded-full bg-primary/10 text-xs font-semibold text-primary">
              {{ index + 1 }}
            </ItemMedia>
            <ItemContent>
              <ItemDescription class="line-clamp-none leading-relaxed text-foreground">
                {{ rule }}
              </ItemDescription>
            </ItemContent>
          </Item>
        </ItemGroup>
      </Panel>
    </div>

    <Panel v-if="results.length" :title="t('upload.result')" :description="t('upload.resultNote')" flush>
      <DataTable :table="table" />
    </Panel>
  </Page>
</template>
