<script setup lang="ts">
import type { Tile } from '@skillroute/components'
import { Check, Copy, Ellipsis, KeyRound, ListTree, Pencil, PencilRuler, Plus, ShieldCheck, Trash2, X } from '@lucide/vue'
import { Board, columnHelper, DataTable, Donut, Menu, Notice, Page, Panel, Strip, Titlebar, useDataTable } from '@skillroute/components'
import { useLabel } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { ingest, violations } from '@skillroute/queries'
import {
  Badge,
  Button,
  Checkbox,
  Field,
  FieldContent,
  FieldDescription,
  FieldError,
  FieldGroup,
  FieldLabel,
  FieldLegend,
  FieldSet,
  Input,
  Item,
  ItemContent,
  ItemGroup,
  ItemTitle,
  Sheet,
  SheetContent,
  SheetFooter,
  Skeleton,
} from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { computed, h, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { Confirm, Entity, Meter, Modal, Problem } from '../../../components'
import { useBindings, useMe, useSearchParams } from '../../../composables'

interface Row {
  key: string
  id?: number
  name: string
  slug: string
  preset: boolean
  permissions: string[]
}

interface Line {
  name: string
}

const { search, update } = useSearchParams('/_shell/roles/')
const { t, n } = useI18n()
const display = useLabel()
const { tenant, covers, granted } = useMe()
const registry = ingest.useGetRegistry({ query: { staleTime: Infinity } })
const custom = ingest.useListRoles()
const bindings = useBindings(() => granted('iam.bindings.read'))

const address = computed(() => tenant.value?.address ?? '')
const writable = computed(() => covers('iam.roles.write', address.value))
const catalog = computed(() => (registry.data.value?.permissions ?? []).map((item) => item.name))
const sections = computed(() => {
  const found = new Map<string, string[]>()
  for (const name of catalog.value) {
    const section = name.split('.')[0] ?? name
    found.set(section, [...(found.get(section) ?? []), name])
  }
  return [...found].map(([section, names]) => ({ section, names }))
})

const rows = computed<Row[]>(() => [
  ...(registry.data.value?.roles ?? []).map((role) => ({ key: `preset:${role.slug}`, name: display('role', role.slug), slug: role.slug, preset: true, permissions: role.permissions })),
  ...(custom.data.value?.roles ?? []).map((role) => ({ key: `role:${role.id}`, id: role.id, name: role.name, slug: role.slug, preset: false, permissions: role.permissions })),
])
const grants = computed(() => {
  const found = new Map<string, number>()
  for (const binding of bindings.data.value ?? []) {
    if (binding.effect !== 'allow') continue
    const key = `${binding.role_type}:${binding.role_id}`
    found.set(key, (found.get(key) ?? 0) + 1)
  }
  return found
})
const uses = (row: Row) => grants.value.get(row.key) ?? 0

const human = computed(() => new Set((registry.data.value?.permissions ?? []).filter((item) => item.human).map((item) => item.name)))
const restricted = (row: Row) => row.permissions.some((permission) => human.value.has(permission))

const metrics = computed<Tile[]>(() => {
  const slice = (label: string, value: number, color?: string) => ({ label, value, detail: n(value, 'integer'), color })
  const split = (list: Row[]) => [slice(t('roles.metrics.people'), list.filter(restricted).length), slice(t('roles.metrics.keys'), list.filter((row) => !restricted(row)).length)]
  const sum = (list: Row[]) => list.reduce((all, row) => all + uses(row), 0)
  const presets = rows.value.filter((row) => row.preset)
  const others = rows.value.filter((row) => !row.preset)
  const permissions = registry.data.value?.permissions ?? []
  const deniable = permissions.filter((item) => item.deniable).length
  return [
    { label: t('roles.metrics.presets'), icon: ListTree, value: n(presets.length, 'integer'), detail: t('roles.metrics.presetsNote'), parts: split(presets) },
    { label: t('roles.metrics.custom'), icon: PencilRuler, value: n(others.length, 'integer'), detail: t('roles.metrics.customNote'), parts: split(others) },
    {
      label: t('roles.metrics.permissions'),
      icon: KeyRound,
      value: n(catalog.value.length, 'integer'),
      detail: t('roles.metrics.permissionsNote', { n: human.value.size }, human.value.size),
      parts: [slice(t('roles.metrics.deniable'), deniable), slice(t('roles.metrics.undeniable'), permissions.length - deniable)],
    },
    ...(granted('iam.bindings.read')
      ? [{ label: t('roles.metrics.grants'), icon: ShieldCheck, value: n(sum(rows.value), 'integer'), detail: t('roles.metrics.grantsNote'), parts: [slice(t('roles.preset'), sum(presets)), slice(t('roles.custom'), sum(others))] }]
      : []),
  ]
})

const domains = computed(() => {
  const found = new Map<string, number>()
  for (const name of catalog.value) {
    const domain = name.split('.')[0] ?? name
    found.set(domain, (found.get(domain) ?? 0) + 1)
  }
  return [...found].sort((a, b) => b[1] - a[1]).map(([domain, value]) => ({ label: display('roles.domains', domain), value }))
})
const total = computed(() => rows.value.reduce((sum, row) => sum + uses(row), 0))
const spread = computed(() => {
  const ranked = rows.value.map((row) => ({ label: row.name, value: uses(row) })).filter((part) => part.value).sort((a, b) => b.value - a.value)
  const rest = ranked.slice(5).reduce((sum, part) => sum + part.value, 0)
  return rest ? [...ranked.slice(0, 5), { label: t('roles.usage.other'), value: rest }] : ranked
})

const compared = computed(() => search.value.compare.map((key) => rows.value.find((row) => row.key === key)).filter((row): row is Row => Boolean(row)))
const selected = computed(() => rows.value.find((row) => row.key === search.value.role))

function toggle(row: Row, on: boolean | 'indeterminate') {
  update({ compare: on === true ? [...search.value.compare, row.key] : search.value.compare.filter((key) => key !== row.key) })
}

const invalidates = [['roles']]
const create = reactive(ingest.useCreateRole({ mutation: { meta: { invalidates, success: (role: { name: string }) => ({ key: 'roles.created', params: { name: role.name } }) } } }))
const change = reactive(ingest.useUpdateRole({ mutation: { meta: { invalidates: [['roles'], ['me']], success: (role: { name: string }) => ({ key: 'roles.saved', params: { name: role.name } }) } } }))
const destroy = reactive(ingest.useDeleteRole({ mutation: { meta: { invalidates } } }))

const drafting = ref(false)
const editing = ref(0)
const doomed = ref<Row | null>(null)
const owned = (name: string) => covers(name, address.value)
const required = ({ value }: { value: string }) => (value.trim() ? undefined : t('ui.required'))
const chosen = ({ value }: { value: string[] }) => (value.length ? undefined : t('ui.required'))

const form = useForm({
  defaultValues: { name: '', slug: '', permissions: [] as string[] },
  validators: { onSubmit: models.ingest.CreateRoleBody.pick({ name: true, slug: true, permissions: true }) },
  onSubmit: ({ value }) => {
    const done = (role: { id: number }) => {
      drafting.value = false
      update({ role: `role:${role.id}` })
    }
    const failed = (error: unknown) => form.setErrorMap({ onSubmit: { fields: Object.fromEntries(Object.entries(violations(error)).map(([path, message]) => [path.replace(/\[\d+\]$/, ''), message])) } })
    if (editing.value) change.mutate({ role: editing.value, data: { name: value.name.trim(), permissions: value.permissions } }, { onSuccess: done, onError: failed })
    else create.mutate({ data: { name: value.name.trim(), slug: value.slug.trim(), permissions: value.permissions } }, { onSuccess: done, onError: failed })
  },
})
const ready = form.useSelector((state) => state.canSubmit)

function edit(row?: Row, copy = false) {
  create.reset()
  change.reset()
  editing.value = row && !copy ? (row.id ?? 0) : 0
  if (!row) form.reset({ name: '', slug: '', permissions: [] })
  else if (copy) form.reset({ name: t('roles.copyName', { name: row.name }), slug: `${row.slug}-copy`, permissions: row.permissions.filter(owned) })
  else form.reset({ name: row.name, slug: row.slug, permissions: [...row.permissions] })
  drafting.value = true
}

function remove() {
  const row = doomed.value
  if (!row?.id) return
  destroy.mutate({ role: row.id }, {
    onSuccess: () => {
      doomed.value = null
      update({ role: search.value.role === row.key ? '' : search.value.role, compare: search.value.compare.filter((key) => key !== row.key) })
      toast.success(t('roles.removed', { name: row.name }))
    },
  })
}

const actions = (row: Row) =>
  row.preset
    ? [{ label: t('roles.copy'), icon: Copy, select: () => edit(row, true) }]
    : [
        { label: t('roles.edit'), icon: Pencil, select: () => edit(row) },
        { label: t('roles.copy'), icon: Copy, select: () => edit(row, true) },
        { label: t('roles.remove'), icon: Trash2, destructive: true, select: () => (doomed.value = row) },
      ]

const column = columnHelper<Row>()
const columns = column.columns([
  column.display({
    id: 'compare',
    cell: ({ row }) => h(Checkbox, { modelValue: search.value.compare.includes(row.original.key), 'aria-label': t('roles.pick', { name: row.original.name }), 'onUpdate:modelValue': (on: boolean | 'indeterminate') => toggle(row.original, on) }),
    meta: { class: 'w-10' },
  }),
  column.accessor('name', {
    header: () => t('term.name'),
    cell: ({ row }) =>
      h('button', { type: 'button', class: 'group flex max-w-72 min-w-0 text-left outline-none focus-visible:underline', onClick: () => update({ role: row.original.key }) }, [
        h(Entity, { name: row.original.name, detail: row.original.preset ? undefined : row.original.slug }),
      ]),
  }),
  column.accessor('preset', { header: () => t('term.type'), cell: ({ getValue }) => h(Badge, { variant: getValue() ? 'gray' : 'blue' }, () => t(getValue() ? 'roles.preset' : 'roles.custom')) }),
  column.accessor((row) => row.permissions.length, {
    id: 'permissions',
    header: () => t('roles.permissions'),
    cell: ({ row }) => h(Meter, { value: row.original.permissions.length, total: catalog.value.length, title: t('roles.coverage', { n: row.original.permissions.length, total: catalog.value.length }) }),
    meta: { align: 'end' },
  }),
  column.accessor((row) => uses(row), { id: 'grants', header: () => t('roles.grants'), cell: ({ getValue }) => n(getValue(), 'integer'), meta: { align: 'end', from: '2xl' } }),
  column.display({
    id: 'actions',
    cell: ({ row }) =>
      writable.value
        ? h('span', { class: 'flex justify-end' }, [h(Menu, { items: actions(row.original) }, () => h(Button, { variant: 'ghost', size: 'icon-xs', 'aria-label': t('ui.more'), title: t('ui.more') }, () => h(Ellipsis)))])
        : null,
  }),
])

const table = useDataTable({ name: 'roles', columns, data: rows })

const lines = computed<Line[]>(() => catalog.value.map((name) => ({ name })))
const field = columnHelper<Line>()
const matrix = computed(() =>
  field.columns([
    field.accessor('name', {
      header: () => t('roles.permission'),
      cell: ({ getValue }) => h('span', { class: 'block truncate', title: getValue() }, display('permission', getValue())),
    }),
    ...compared.value.map((role) =>
      field.display({
        id: role.key,
        header: () => role.name,
        cell: ({ row }) =>
          role.permissions.includes(row.original.name)
            ? h(Check, { class: 'mx-auto size-4 text-good', 'aria-label': t('roles.included') })
            : h('span', { class: 'block text-center text-muted-foreground', 'aria-label': t('roles.excluded') }, '—'),
        meta: { class: 'text-center' },
      }),
    ),
  ]),
)
const comparison = useDataTable({ columns: matrix, data: lines })
</script>

<template>
  <Page :title="t('roles.title')" :description="t('roles.description')">
    <template v-if="writable" #actions>
      <Button size="sm" @click="edit()">
        <Plus />
        {{ t('roles.create') }}
      </Button>
    </template>

    <Strip :items="metrics" />

    <Board class="lg:grid-cols-2">
      <Panel :title="t('roles.catalog.title')" :description="t('roles.catalog.description')">
        <Skeleton v-if="registry.isPending.value" class="h-72 w-full" />
        <Donut v-else :parts="domains" pie />
      </Panel>

      <Panel v-if="granted('iam.bindings.read')" :title="t('roles.usage.title')" :description="t('roles.usage.description')">
        <Skeleton v-if="bindings.isPending.value" class="h-72 w-full" />
        <Notice v-else-if="!spread.length" :icon="ShieldCheck" :description="t('roles.usage.empty')" class="flex-1" />
        <Donut v-else :parts="spread" :label="n(total, 'integer')" :caption="t('roles.usage.caption')" />
      </Panel>
    </Board>

    <Panel :title="t('roles.list')" :description="t('roles.note')" flush>
      <template #badges>
        <Badge v-if="rows.length" variant="count">{{ t('roles.count', { n: rows.length }, rows.length) }}</Badge>
      </template>
      <DataTable :table="table" :loading="registry.isPending.value">
        <template #empty>
          <Problem v-if="registry.isError.value || custom.isError.value" :error="registry.error.value ?? custom.error.value" @retry="registry.refetch(); custom.refetch()" />
          <Notice v-else :icon="ListTree" :description="t('roles.empty')" />
        </template>
      </DataTable>
    </Panel>

    <Panel v-if="compared.length" :title="t('roles.compare')" :description="compared.length > 1 ? t('roles.compareNote') : t('roles.compareMore')" flush>
      <template #actions>
        <Button variant="outline" size="sm" @click="update({ compare: [] })">
          <X />
          {{ t('roles.clear') }}
        </Button>
      </template>
      <DataTable v-if="compared.length > 1" :table="comparison" :loading="registry.isPending.value" />
    </Panel>

    <Sheet :open="Boolean(search.role)" @update:open="(value) => !value && update({ role: '' })">
      <SheetContent class="w-full gap-0 sm:max-w-md" :show-close-button="false">
        <Titlebar :description="selected ? t('roles.summary', { n: selected.permissions.length, grants: uses(selected) }, selected.permissions.length) : ''">
          <template #title>
            {{ selected?.name ?? t('roles.title') }}
            <Badge v-if="selected" :variant="selected.preset ? 'outline' : 'blue'">{{ t(selected.preset ? 'roles.preset' : 'roles.custom') }}</Badge>
          </template>
        </Titlebar>
        <div v-if="selected" class="flex-1 space-y-5 overflow-y-auto p-4">
          <p class="text-xs text-muted-foreground">{{ selected.preset ? t('roles.presetNote') : t('roles.customNote') }}</p>
          <template v-for="group in sections" :key="group.section">
            <section v-if="group.names.some((name) => selected!.permissions.includes(name))" class="space-y-1">
              <h3 class="text-xs text-muted-foreground">{{ display('roles.domains', group.section) }}</h3>
              <ItemGroup>
                <Item v-for="name in group.names.filter((item) => selected!.permissions.includes(item))" :key="name" size="sm" class="px-0 py-1.5" :title="name">
                  <ItemContent>
                    <ItemTitle class="text-[13px] font-normal">{{ display('permission', name) }}</ItemTitle>
                  </ItemContent>
                </Item>
              </ItemGroup>
            </section>
          </template>
        </div>
        <SheetFooter v-if="selected && writable" class="flex-row justify-end border-t">
          <Button v-if="!selected.preset" variant="outline" size="sm" class="text-bad" @click="doomed = selected">
            <Trash2 />
            {{ t('roles.remove') }}
          </Button>
          <Button variant="outline" size="sm" @click="edit(selected, true)">
            <Copy />
            {{ t('roles.copy') }}
          </Button>
          <Button v-if="!selected.preset" size="sm" @click="edit(selected)">
            <Pencil />
            {{ t('roles.edit') }}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>

    <Modal
      v-model:open="drafting"
      :title="editing ? t('roles.edit') : t('roles.create')"
      :description="editing ? t('roles.customNote') : t('roles.createNote')"
      :action="t('ui.save')"
      :busy="create.isPending || change.isPending"
      :disabled="!ready"
      class="sm:max-w-2xl"
      @submit="form.handleSubmit()"
    >
      <FieldGroup>
        <div class="grid gap-4 sm:grid-cols-2">
          <form.Field v-slot="{ field }" name="name" :validators="{ onSubmit: required }">
            <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
              <FieldLabel :for="field.name">{{ t('term.name') }}</FieldLabel>
              <Input
                :id="field.name"
                :model-value="field.state.value"
                :aria-invalid="field.state.meta.errors.length > 0"
                @update:model-value="(value) => field.handleChange(String(value))"
                @blur="field.handleBlur"
              />
              <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
            </Field>
          </form.Field>
          <form.Field v-slot="{ field }" name="slug" :validators="{ onSubmit: required }">
            <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
              <FieldLabel :for="field.name">{{ t('roles.slug') }}</FieldLabel>
              <Input
                :id="field.name"
                :model-value="field.state.value"
                class="font-mono"
                :disabled="Boolean(editing)"
                :aria-invalid="field.state.meta.errors.length > 0"
                @update:model-value="(value) => field.handleChange(String(value))"
                @blur="field.handleBlur"
              />
              <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
            </Field>
          </form.Field>
        </div>
        <form.Field v-slot="{ field }" name="permissions" :validators="{ onSubmit: chosen }">
          <FieldSet>
            <FieldLegend variant="label" class="mb-0">{{ t('roles.chosen', { n: field.state.value.length }, field.state.value.length) }}</FieldLegend>
            <FieldDescription>{{ t('roles.limitNote') }}</FieldDescription>
            <div class="max-h-80 space-y-4 overflow-y-auto rounded-md border p-3">
              <FieldSet v-for="group in sections" :key="group.section" class="gap-2">
                <FieldLegend variant="label" class="mb-0 text-xs font-normal text-muted-foreground">{{ display('roles.domains', group.section) }}</FieldLegend>
                <FieldGroup data-slot="checkbox-group" class="grid gap-2 sm:grid-cols-2">
                  <Field v-for="name in group.names" :key="name" orientation="horizontal" :data-disabled="!owned(name) || undefined" :title="owned(name) ? name : t('roles.beyond')">
                    <Checkbox
                      :id="`permission-${name}`"
                      :model-value="field.state.value.includes(name)"
                      :disabled="!owned(name)"
                      @update:model-value="(on) => field.handleChange(on === true ? [...field.state.value, name] : field.state.value.filter((item) => item !== name))"
                    />
                    <FieldContent class="min-w-0 gap-0.5">
                      <FieldLabel :for="`permission-${name}`" class="font-normal">{{ display('permission', name) }}</FieldLabel>
                    </FieldContent>
                  </Field>
                </FieldGroup>
              </FieldSet>
            </div>
            <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
          </FieldSet>
        </form.Field>
      </FieldGroup>
    </Modal>

    <Confirm
      :open="doomed !== null"
      :title="doomed ? t('roles.removeTitle', { name: doomed.name }) : ''"
      :description="t('roles.removeNote')"
      :action="t('roles.remove')"
      :busy="destroy.isPending"
      @update:open="doomed = null"
      @confirm="remove"
    />
  </Page>
</template>
