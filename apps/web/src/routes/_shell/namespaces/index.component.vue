<script setup lang="ts">
import type { Tile } from '@skillroute/components'
import { Boxes, ClipboardCheck, FolderTree, Plus } from '@lucide/vue'
import { columnHelper, DataTable, Enum, Notice, Page, Panel, Picker, Strip, useDataTable } from '@skillroute/components'
import { useLabel } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { ingest, violations } from '@skillroute/queries'
import { Badge, Button, Field, FieldDescription, FieldError, FieldGroup, FieldLabel, Input, Skeleton } from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { Link, useNavigate } from '@tanstack/vue-router'
import { computed, h, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'
import { Entity, Meter, Modal, Problem } from '../../../components'
import { useMe } from '../../../composables'
import { Treemap } from './-components'

interface Row {
  id: number
  address: string
  name: string
  type: string
  status: string
  skills: number
  review?: string
}

const { t, n } = useI18n()
const display = useLabel()
const navigate = useNavigate()
const { tenant, covers } = useMe()

const nodes = ingest.useListNodes()
const spaces = ingest.useListNamespaces()
const counts = computed(() => new Map((spaces.data.value?.namespaces ?? []).map((item) => [item.path, item])))
const rows = computed<Row[]>(() => {
  const listed = nodes.data.value?.nodes
  if (!listed) return (spaces.data.value?.namespaces ?? []).map((item, index) => ({ id: -index, address: item.path, name: item.name, type: item.type, status: 'active', skills: item.skills, review: item.review }))
  return listed
    .filter((node) => node.type !== 'platform' && node.type !== 'personal' && node.address !== '*')
    .map((node) => ({ id: node.id, address: node.address, name: node.name, type: node.type, status: node.status, skills: counts.value.get(node.address)?.skills ?? 0, review: counts.value.get(node.address)?.review }))
    .sort((first, second) => first.address.localeCompare(second.address))
})
const total = computed(() => rows.value.reduce((sum, row) => sum + row.skills, 0))

const writable = computed(() => covers('iam.nodes.write', tenant.value?.address ?? ''))
const parents = computed(() => rows.value.filter((row) => row.status === 'active' && row.id > 0).map((row) => ({ value: String(row.id), label: row.address })))

const modes = ['manual', 'auto'] as const
const metrics = computed<Tile[]>(() => {
  const slice = (label: string, value: number) => ({ label, value, detail: n(value, 'integer') })
  const skills = (list: Row[]) => list.reduce((sum, item) => sum + item.skills, 0)
  return [
    {
      label: t('namespaces.metrics.total'),
      icon: FolderTree,
      value: n(rows.value.length, 'integer'),
      detail: t('namespaces.metrics.totalNote'),
      parts: (['active', 'archived'] as const).map((status) => slice(t(`status.${status}`), rows.value.filter((item) => item.status === status).length)),
    },
    {
      label: t('namespaces.metrics.skills'),
      icon: Boxes,
      value: n(skills(rows.value), 'integer'),
      detail: t('namespaces.metrics.skillsNote'),
      parts: modes.map((mode) => slice(t(`mode.${mode}`), skills(rows.value.filter((item) => item.review === mode)))),
    },
    {
      label: t('namespaces.metrics.manual'),
      icon: ClipboardCheck,
      value: n(rows.value.filter((item) => item.review === 'manual').length, 'integer'),
      detail: t('namespaces.metrics.manualNote'),
      parts: modes.map((mode) => slice(t(`mode.${mode}`), rows.value.filter((item) => item.review === mode).length)),
    },
  ]
})

const groups = computed(() => modes.map((mode, index) => ({ key: mode, label: t(`mode.${mode}`), color: `var(--chart-${index + 1})` })))
const areas = computed(() => rows.value.filter((row) => row.skills > 0).map((row) => ({ key: row.address, label: row.address, value: row.skills, group: row.review ?? '' })))

const creating = ref(false)
const create = reactive(ingest.useCreateNode({ mutation: { meta: { invalidates: [['nodes'], ['namespaces']], success: (node: models.ingest.Node) => ({ key: 'namespaces.created', params: { name: node.address } }) } } }))

const Draft = models.ingest.CreateNodeBody.extend({
  parent_id: z.int().min(models.ingest.createNodeBodyParentIdMin, { error: () => t('ui.required') }),
  name: z.string().trim().min(models.ingest.createNodeBodyNameMin, { error: () => t('ui.required') }).max(models.ingest.createNodeBodyNameMax),
  slug: z.string().trim().min(models.ingest.createNodeBodySlugMin, { error: () => t('ui.required'), abort: true }).max(models.ingest.createNodeBodySlugMax).regex(models.ingest.createNodeBodySlugRegExp, { error: () => t('namespaces.slugNote') }),
})

const blank = (): z.input<typeof Draft> => ({ parent_id: tenant.value?.id ?? Number(parents.value[0]?.value ?? 0), name: '', slug: '', type: 'namespace' })

const form = useForm({
  defaultValues: blank(),
  validators: { onSubmit: Draft },
  onSubmit: ({ value }) =>
    create.mutate(
      { data: { ...value, name: value.name.trim(), slug: value.slug.trim() } },
      {
        onSuccess: () => (creating.value = false),
        onError: (error) => form.setErrorMap({ onSubmit: { fields: violations(error) } }),
      },
    ),
})
const ready = form.useSelector((state) => state.canSubmit)

function open() {
  form.reset(blank())
  create.reset()
  creating.value = true
}

const column = columnHelper<Row>()
const columns = column.columns([
  column.accessor('address', {
    header: () => t('term.namespace'),
    cell: ({ row }) =>
      h(Link, { to: '/namespaces/$namespace', params: { namespace: row.original.address }, class: 'group flex max-w-80 min-w-0 outline-none focus-visible:underline' }, () =>
        h(Entity, { name: row.original.name, detail: row.original.address })),
  }),
  column.accessor('type', { header: () => t('term.type'), cell: ({ getValue }) => display('node', getValue()), meta: { muted: true, from: '3xl' } }),
  column.accessor('skills', {
    header: () => t('term.skills'),
    cell: ({ row }) =>
      h(Link, { to: '/skills', search: { namespace: row.original.address }, class: 'inline-flex rounded-sm outline-none hover:opacity-80 focus-visible:ring-2 focus-visible:ring-ring/50' }, () =>
        h(Meter, { value: row.original.skills, total: total.value })),
    meta: { align: 'end' },
  }),
  column.accessor('review', { header: () => t('term.review'), cell: ({ getValue }) => { const value = getValue(); return value ? h(Enum, { kind: 'mode', value, dot: true }) : '—' } }),
  column.accessor('status', { header: () => t('namespaces.status'), cell: ({ getValue }) => h(Enum, { kind: 'status', value: getValue(), dot: true }) }),
])

const table = useDataTable({ columns, data: rows })
</script>

<template>
  <Page :title="t('namespaces.title')" :description="t('namespaces.description')">
    <Strip :items="metrics" />

    <Panel :title="t('namespaces.map.title')" :description="t('namespaces.map.description')">
      <Skeleton v-if="spaces.isPending.value" class="h-60 w-full" />
      <Notice v-else-if="!areas.length" :icon="Boxes" :description="t('namespaces.map.empty')" />
      <Treemap v-else :areas="areas" :groups="groups" :format="(value) => n(value, 'integer')" :measure="t('term.skills')" @select="(namespace) => navigate({ to: '/namespaces/$namespace', params: { namespace } })" />
    </Panel>

    <Panel :title="t('namespaces.list')" :description="t('namespaces.note')" flush>
      <template #badges>
        <Badge v-if="rows.length" variant="count">{{ t('namespaces.count', { n: rows.length }, rows.length) }}</Badge>
      </template>
      <template v-if="writable" #actions>
        <Button size="sm" @click="open">
          <Plus />
          {{ t('namespaces.create') }}
        </Button>
      </template>
      <DataTable :table="table" :loading="nodes.isPending.value && spaces.isPending.value">
        <template #empty>
          <Problem v-if="spaces.isError.value" :error="spaces.error.value" @retry="spaces.refetch()" />
          <Notice v-else :icon="FolderTree" :description="t('namespaces.empty')" />
        </template>
      </DataTable>
    </Panel>

    <Modal v-model:open="creating" :title="t('namespaces.create')" :description="t('namespaces.createNote')" :action="t('namespaces.create')" :busy="create.isPending" :disabled="!ready" @submit="form.handleSubmit()">
      <FieldGroup>
        <form.Field v-slot="{ field }" name="parent_id">
          <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
            <FieldLabel :for="field.name">
              {{ t('namespaces.parent') }}
            </FieldLabel>
            <Picker :id="field.name" :model-value="String(field.state.value)" :options="parents" :label="t('namespaces.parent')" class="w-full" @update:model-value="(value) => field.handleChange(Number(value))" />
            <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
          </Field>
        </form.Field>
        <form.Field v-slot="{ field }" name="name">
          <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
            <FieldLabel :for="field.name">
              {{ t('namespaces.name') }}
            </FieldLabel>
            <Input
              :id="field.name"
              :model-value="field.state.value"
              maxlength="200"
              class="shadow-none"
              :aria-invalid="field.state.meta.errors.length > 0"
              @update:model-value="(value) => field.handleChange(String(value))"
              @blur="field.handleBlur"
            />
            <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
          </Field>
        </form.Field>
        <form.Field v-slot="{ field }" name="slug">
          <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
            <FieldLabel :for="field.name">
              {{ t('namespaces.slug') }}
            </FieldLabel>
            <Input
              :id="field.name"
              :model-value="field.state.value"
              maxlength="64"
              class="font-mono shadow-none"
              :aria-invalid="field.state.meta.errors.length > 0"
              @update:model-value="(value) => field.handleChange(String(value))"
              @blur="field.handleBlur"
            />
            <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
            <FieldDescription v-else>
              {{ t('namespaces.slugNote') }}
            </FieldDescription>
          </Field>
        </form.Field>
      </FieldGroup>
    </Modal>
  </Page>
</template>
