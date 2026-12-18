<script setup lang="ts">
import type { Field as Name } from '../../../../../utils'
import { Pencil, TriangleAlert } from '@lucide/vue'
import { columnHelper, DataTable, Enum, Panel, useDataTable } from '@skillroute/components'
import { useLabel } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { ingest, violations } from '@skillroute/queries'
import { Alert, AlertDescription, AlertTitle, Badge, Button, Field, FieldDescription, FieldError, Input, Textarea } from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { Link } from '@tanstack/vue-router'
import { computed, h, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { z } from 'zod'
import { Modal, Uri } from '../../../../../components'
import { affected, fields, label } from '../../../../../utils'
import { list, useSkill } from './skill'

const Override = models.ingest.SetOverrideBody.extend({ value: z.string() })

const props = defineProps<{ skill: string }>()

const { t } = useI18n()
const display = useLabel()
const { path, key, detail, stable, newest } = useSkill(() => props.skill)

const latestQuery = ingest.useGetVersion(key, () => newest.value ?? '', { query: { enabled: () => Boolean(newest.value) } })
const stableQuery = ingest.useGetVersion(key, () => stable.value ?? '', { query: { enabled: () => Boolean(stable.value) } })
const latest = computed(() => (newest.value ? latestQuery.data.value : undefined))
const current = computed(() => (stable.value ? stableQuery.data.value : undefined) ?? latest.value)
const generated = computed(() => current.value?.annotation)
const overridden = (field: Name) => detail.value?.overrides[field] !== undefined

const editing = ref<Name | null>(null)
const save = reactive(ingest.useSetOverride({
  mutation: {
    meta: {
      invalidates: affected,
      success: (_result: unknown, variables: { field: Name }) => ({ key: 'skill.saved', params: { field: t(`field.${variables.field}`) } }),
    },
  },
}))
const restore = reactive(ingest.useRemoveOverride({ mutation: { meta: { invalidates: affected } } }))
const form = useForm({
  defaultValues: { value: '' },
  validators: { onSubmit: Override },
  onSubmit: ({ value: { value: text } }) => {
    const field = editing.value
    if (!field) return
    const value = field === 'domain' ? text.trim() : text.split('\n').map((line) => line.trim()).filter(Boolean)
    save.mutate({ skill: key.value, field, data: { value } }, {
      onSuccess: () => (editing.value = null),
      onError: (error) => form.setErrorMap({ onSubmit: { fields: violations(error) } }),
    })
  },
})
const draft = form.useSelector((state) => state.values.value)
const ready = form.useSelector((state) => state.canSubmit)
const required = ({ value }: { value: string }) => (editing.value === 'domain' && !value.trim() ? t('ui.required') : undefined)

function edit(field: Name) {
  form.reset({ value: list(detail.value?.overrides[field] ?? current.value?.effective[field]).join('\n') })
  save.reset()
  editing.value = field
}

function reset(field: Name) {
  const previous = detail.value?.overrides[field]
  if (previous === undefined) return
  restore.mutate(
    { skill: key.value, field },
    {
      onSuccess: () =>
        toast.success(t('skill.restored', { field: t(`field.${field}`) }), {
          action: { label: t('ui.undo'), onClick: () => save.mutate({ skill: key.value, field, data: { value: previous } }) },
        }),
    },
  )
}

const conflicts = computed(() => (latest.value?.conflicts ?? []).map((field) => t(`field.${field}`)).join(t('ui.separator')))
const lines = computed(() => draft.value.split('\n').filter((line) => line.trim()).length)

const none = () => h('span', { class: 'text-muted-foreground' }, t('ui.none'))
const badges = (values: string[], variant: 'gray' | 'blue') => h('span', { class: 'flex flex-wrap gap-1' }, values.map((value) => h(Badge, { variant }, () => value)))

function suggestion(field: Name) {
  const found = generated.value
  if (field === 'requires') {
    if (!found?.requires.length) return none()
    return h('span', { class: 'flex flex-col gap-1.5' }, found.requires.map((item) =>
      h('span', { class: 'flex items-center gap-2' }, [
        item.uri ? h(Uri, { uri: item.uri }) : h('span', { class: 'text-muted-foreground' }, item.ref),
        h(Enum, { kind: 'basis', value: item.from, title: item.from === 'model' ? t('skill.recheck') : undefined }),
      ])))
  }
  if (field === 'domain') return found?.domain ? h('span', display('domain', found.domain)) : none()
  if (field === 'tags') return found?.tags.length ? badges(found.tags, 'gray') : none()
  if (!found?.questions.length) return none()
  return h('span', { class: 'flex flex-col gap-1 text-[13px]' }, found.questions.map((value) => h('span', { class: 'block max-w-72 truncate', title: value }, value)))
}

function correction(field: Name) {
  if (!overridden(field)) return h('span', { class: 'text-muted-foreground' }, t('skill.unset'))
  const values = list(detail.value?.overrides[field]).map((value) => (field === 'domain' ? display('domain', value) : value))
  return values.length ? badges(values, 'blue') : h('span', { class: 'text-muted-foreground' }, t('skill.emptied'))
}

const column = columnHelper<{ field: Name }>()
const columns = column.columns([
  column.accessor('field', {
    header: () => t('version.field'),
    cell: ({ getValue }) =>
      h('span', { class: 'flex flex-col items-start gap-1 font-medium' }, [
        t(`field.${getValue()}`),
        latest.value?.conflicts.includes(getValue()) ? h(Badge, { variant: 'orange' }, () => t('version.conflict')) : null,
      ]),
    enableSorting: false,
    meta: { class: 'w-32 py-3 align-top' },
  }),
  column.display({ id: 'generated', header: () => t('skill.generated'), cell: ({ row }) => suggestion(row.original.field), meta: { class: 'py-3 align-top' } }),
  column.display({ id: 'override', header: () => t('skill.override'), cell: ({ row }) => correction(row.original.field), meta: { class: 'py-3 align-top' } }),
  column.display({
    id: 'actions',
    cell: ({ row }) =>
      h('span', { class: 'flex justify-end gap-1.5' }, [
        h(Button, { variant: 'outline', size: 'xs', onClick: () => edit(row.original.field) }, () => [h(Pencil), t('skill.fix')]),
        overridden(row.original.field) ? h(Button, { variant: 'ghost', size: 'xs', disabled: restore.isPending, onClick: () => reset(row.original.field) }, () => t('skill.reset')) : null,
      ]),
    meta: { class: 'py-3 align-top' },
  }),
])

const table = useDataTable({ columns, data: fields.map((field) => ({ field })) })
</script>

<template>
  <div class="flex flex-col gap-4">
    <Alert v-if="latest?.conflicts.length">
      <TriangleAlert />
      <AlertTitle>{{ t('skill.conflict') }}</AlertTitle>
      <AlertDescription>
        {{ t('skill.conflictNote', { version: label(latest), fields: conflicts }) }}
        <Link to="/skills/$skill/versions/$version" :params="{ skill: path, version: latest.id }" class="font-medium text-primary hover:underline">
          {{ t('skill.review') }}
        </Link>
      </AlertDescription>
    </Alert>
    <Panel :title="t('skill.tabs.overrides')" :description="t('skill.overrideNote')" flush>
      <DataTable :table="table" />
    </Panel>

    <Modal
      :open="editing !== null"
      :title="t('skill.edit', { field: editing ? t(`field.${editing}`) : '' })"
      :description="t('skill.editNote')"
      :action="t('ui.save')"
      :busy="save.isPending"
      :disabled="!ready"
      @update:open="editing = null"
      @submit="form.handleSubmit()"
    >
      <form.Field v-slot="{ field }" name="value" :validators="{ onSubmit: required }">
        <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
          <Input
            v-if="editing === 'domain'"
            :model-value="field.state.value"
            class="shadow-none"
            :aria-invalid="field.state.meta.errors.length > 0"
            :aria-label="t('field.domain')"
            @update:model-value="(value) => field.handleChange(String(value))"
            @blur="field.handleBlur"
          />
          <Textarea
            v-else
            :model-value="field.state.value"
            rows="8"
            class="font-mono text-[13px] shadow-none"
            :aria-invalid="field.state.meta.errors.length > 0"
            :aria-label="editing ? t(`field.${editing}`) : ''"
            @update:model-value="(value) => field.handleChange(String(value))"
            @blur="field.handleBlur"
          />
          <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
          <FieldDescription v-else-if="editing !== 'domain'">
            {{ t('skill.lines', { n: lines }) }}
          </FieldDescription>
        </Field>
      </form.Field>
    </Modal>
  </div>
</template>
