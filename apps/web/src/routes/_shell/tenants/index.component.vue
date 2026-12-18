<script setup lang="ts">
import type { Tile } from '@skillroute/components'
import { Archive, ArchiveRestore, Boxes, Building2, FolderTree, Plus, UserRoundCog, Users } from '@lucide/vue'
import { Board, columnHelper, DataTable, Donut, Enum, Notice, Page, Panel, Person, Strip, Titlebar, useDataTable } from '@skillroute/components'
import { useLabel } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { ingest, violations } from '@skillroute/queries'
import { Badge, Button, Field, FieldDescription, FieldError, FieldGroup, FieldLabel, Input, Sheet, SheetContent, Skeleton } from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { useInfiniteQuery } from '@tanstack/vue-query'
import { computed, h, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'
import { Confirm, Entity, Meter, Modal, Problem } from '../../../components'
import { useMe, useSearchParams } from '../../../composables'

type Node = models.ingest.Node
type Member = models.ingest.Member

interface Row {
  node: Node
  namespaces: number
  skills: number
}

const { t, n } = useI18n()

const Draft = models.ingest.CreateNodeBody.extend({
  name: z.string().trim().min(models.ingest.createNodeBodyNameMin, { error: () => t('ui.required') }).max(models.ingest.createNodeBodyNameMax),
  slug: z.string().trim().min(models.ingest.createNodeBodySlugMin, { error: () => t('ui.required'), abort: true }).max(models.ingest.createNodeBodySlugMax).regex(models.ingest.createNodeBodySlugRegExp, { error: () => t('tenants.slugNote') }),
})
const display = useLabel()
const { me, tenant: home, covers } = useMe()
const { search, update } = useSearchParams('/_shell/tenants/')

const writable = computed(() => covers('iam.platform.write', '*'))
const impersonating = computed(() => Boolean(me.value?.impersonation))
const allowed = computed(() => covers('iam.members.impersonate', '*') && !impersonating.value)

const nodes = ingest.useListNodes()
const spaces = ingest.useListNamespaces()
const platform = ingest.useListBindings({ scope_type: 'node', scope_id: '1', limit: 100 })

const inside = (node: Node, address: string) => address === node.address || address.startsWith(`${node.address}/`)
const children = (node: Node) => (nodes.data.value?.nodes ?? []).filter((item) => item.type !== 'personal' && item.path.startsWith(`${node.path}.`))
const listed = (node: Node) => (spaces.data.value?.namespaces ?? []).filter((item) => inside(node, item.path))
const rows = computed<Row[]>(() =>
  (nodes.data.value?.nodes ?? [])
    .filter((node) => node.path.split('.').length === 2)
    .map((node) => ({ node, namespaces: children(node).length, skills: listed(node).reduce((sum, item) => sum + item.skills, 0) })),
)
const totals = computed(() => rows.value.reduce((sum, row) => ({ namespaces: sum.namespaces + row.namespaces, skills: sum.skills + row.skills }), { namespaces: 0, skills: 0 }))
const statuses = ['active', 'archived'] as const
const tiles = computed<Tile[]>(() => {
  const slice = (label: string, value: number) => ({ label, value, detail: n(value, 'integer') })
  const below = rows.value.flatMap((row) => children(row.node))
  const held = rows.value.flatMap((row) => listed(row.node))
  return [
    {
      label: t('tenants.metrics.tenants'),
      icon: Building2,
      value: n(rows.value.length, 'integer'),
      detail: t('tenants.metrics.tenantsNote'),
      parts: statuses.map((status) => slice(display('status', status), rows.value.filter((row) => row.node.status === status).length)),
    },
    {
      label: t('tenants.metrics.namespaces'),
      icon: FolderTree,
      value: n(below.length, 'integer'),
      detail: t('tenants.metrics.namespacesNote'),
      parts: statuses.map((status) => slice(display('status', status), below.filter((item) => item.status === status).length)),
    },
    {
      label: t('tenants.metrics.skills'),
      icon: Boxes,
      value: n(held.reduce((sum, item) => sum + item.skills, 0), 'integer'),
      detail: t('tenants.metrics.skillsNote'),
      parts: (['manual', 'auto'] as const).map((mode) => slice(display('mode', mode), held.filter((item) => item.review === mode).reduce((sum, item) => sum + item.skills, 0))),
    },
  ]
})

const share = (pick: (row: Row) => number) => {
  const ranked = rows.value.filter((row) => pick(row) > 0).sort((first, second) => pick(second) - pick(first))
  const head = ranked.slice(0, 5).map((row) => ({ label: row.node.name, value: pick(row), detail: n(pick(row), 'integer') }))
  const rest = ranked.slice(5).reduce((sum, row) => sum + pick(row), 0)
  return rest ? [...head, { label: t('tenants.mix.other'), value: rest, detail: n(rest, 'integer') }] : head
}
const mix = computed(() => share((row) => row.skills))
const spread = computed(() => share((row) => row.namespaces))

const selected = computed(() => rows.value.find((row) => row.node.id === search.value.tenant)?.node)
const chosen = computed(() => search.value.tenant)
const members = useInfiniteQuery({
  queryKey: ['members', 'tenant', chosen],
  enabled: () => chosen.value > 0,
  initialPageParam: '',
  queryFn: ({ pageParam }) => ingest.listMembers({ node_id: chosen.value, after: pageParam || undefined, limit: 100 }),
  getNextPageParam: (page) => page.next || undefined,
})
const people = computed(() => members.data.value?.pages.flatMap((page) => page.members) ?? [])
const elevated = computed(() => new Set((platform.data.value?.bindings ?? []).filter((item) => item.principal_type === 'member').map((item) => item.principal_id)))
const eligible = (member: Member) => allowed.value && member.status === 'active' && Boolean(member.account_id) && member.account_id !== me.value?.account?.id && !elevated.value.has(member.id)

const creating = ref(false)
const target = ref<Member | null>(null)

const invalidates = [['nodes'], ['namespaces']]
const create = reactive(ingest.useCreateNode({ mutation: { meta: { invalidates, success: (node: Node) => ({ key: 'tenants.created', params: { name: node.name } }) } } }))
const change = reactive(ingest.useUpdateNode({ mutation: { meta: { invalidates, success: (node: Node) => ({ key: node.status === 'archived' ? 'tenants.archived' : 'tenants.restored', params: { name: node.name } }) } } }))
const impersonate = reactive(ingest.useCreateImpersonation())

const blank = (): z.input<typeof Draft> => ({ parent_id: 1, type: 'tenant', name: '', slug: '' })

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

function toggle(node: Node) {
  change.mutate({ node: encodeURIComponent(node.address), data: { status: node.status === 'archived' ? 'active' : 'archived' } })
}

function start() {
  const member = target.value
  if (!member) return
  impersonate.mutate({ data: { member_id: member.id } }, { onSuccess: (created) => created.url && location.assign(created.url) })
}

const column = columnHelper<Row>()
const columns = column.columns([
  column.accessor((row) => row.node.name, {
    id: 'name',
    header: () => t('tenants.name'),
    cell: ({ row }) =>
      h(Button, { variant: 'link', class: 'group h-auto max-w-80 min-w-0 justify-start p-0 text-left font-normal text-foreground hover:no-underline', onClick: () => update({ tenant: row.original.node.id }) }, () => [
        h(Entity, { name: row.original.node.name, detail: row.original.node.slug }, () => (row.original.node.id === home.value?.id ? h(Badge, { variant: 'blue' }, () => t('tenants.system')) : null)),
      ]),
  }),
  column.accessor((row) => row.namespaces, { id: 'namespaces', header: () => t('tenants.namespaces'), cell: ({ getValue }) => h(Meter, { value: getValue(), total: totals.value.namespaces }), meta: { align: 'end', from: '3xl' } }),
  column.accessor((row) => row.skills, { id: 'skills', header: () => t('tenants.skills'), cell: ({ getValue }) => h(Meter, { value: getValue(), total: totals.value.skills }), meta: { align: 'end' } }),
  column.accessor((row) => row.node.status, { id: 'status', header: () => t('tenants.status'), cell: ({ getValue }) => h(Enum, { kind: 'status', value: getValue(), dot: true }) }),
  column.display({
    id: 'actions',
    cell: ({ row }) =>
      h('span', { class: 'flex justify-end gap-1' }, [
        h(Button, { variant: 'outline', size: 'xs', onClick: () => update({ tenant: row.original.node.id }) }, () => [h(Users), t('tenants.members')]),
        writable.value && row.original.node.id !== home.value?.id
          ? h(Button, { variant: 'ghost', size: 'xs', disabled: change.isPending, onClick: () => toggle(row.original.node) }, () => [h(row.original.node.status === 'archived' ? ArchiveRestore : Archive), row.original.node.status === 'archived' ? t('tenants.restore') : t('tenants.archive')])
          : null,
      ]),
  }),
])
const table = useDataTable({ name: 'tenants', columns, data: rows })

const person = columnHelper<Member>()
const roster = useDataTable({
  columns: person.columns([
    person.accessor('email', { header: () => t('members.member'), cell: ({ row }) => h(Person, { name: row.original.account?.name || row.original.email, detail: row.original.email }) }),
    person.accessor('status', {
      header: () => t('term.status'),
      cell: ({ row }) =>
        h('span', { class: 'flex items-center gap-1.5' }, [
          row.original.type === 'guest' ? h(Badge, { variant: 'outline' }, () => display('membership', row.original.type)) : null,
          h(Enum, { kind: 'status', value: row.original.status, dot: true }),
        ]),
    }),
    person.display({
      id: 'actions',
      cell: ({ row }) => (eligible(row.original) ? h(Button, { variant: 'outline', size: 'xs', onClick: () => (target.value = row.original) }, () => [h(UserRoundCog), t('tenants.impersonate')]) : null),
      meta: { align: 'end' },
    }),
  ]),
  data: people,
})
</script>

<template>
  <Page :title="t('tenants.title')" :description="t('tenants.description')">
    <template v-if="writable" #actions>
      <Button size="sm" @click="open">
        <Plus />
        {{ t('tenants.create') }}
      </Button>
    </template>

    <Strip :items="tiles" />

    <Board class="lg:grid-cols-2">
      <Panel :title="t('tenants.mix.title')" :description="t('tenants.mix.description')">
        <Skeleton v-if="nodes.isPending.value || spaces.isPending.value" class="h-72 w-full" />
        <Notice v-else-if="!mix.length" :icon="Boxes" :description="t('tenants.mix.empty')" class="flex-1" />
        <Donut v-else :parts="mix" pie />
      </Panel>
      <Panel :title="t('tenants.spread.title')" :description="t('tenants.spread.description')">
        <Skeleton v-if="nodes.isPending.value" class="h-72 w-full" />
        <Notice v-else-if="!spread.length" :icon="FolderTree" :description="t('tenants.spread.empty')" class="flex-1" />
        <Donut v-else :parts="spread" pie />
      </Panel>
    </Board>

    <Panel :title="t('tenants.list')" :description="t('tenants.note')" flush>
      <template #badges>
        <Badge v-if="rows.length" variant="count">{{ t('tenants.count', { n: rows.length }, rows.length) }}</Badge>
      </template>
      <DataTable :table="table" :loading="nodes.isPending.value">
        <template #empty>
          <Problem v-if="nodes.isError.value" :error="nodes.error.value" @retry="nodes.refetch()" />
          <Notice v-else :icon="Building2" :description="t('tenants.empty')" />
        </template>
      </DataTable>
    </Panel>

    <Sheet :open="search.tenant > 0" @update:open="(value) => !value && update({ tenant: 0 })">
      <SheetContent class="w-full gap-0 sm:max-w-lg" :show-close-button="false">
        <Titlebar :title="selected?.name ?? ''" :description="allowed ? t('tenants.membersNote') : t('tenants.membersReadonly')" />
        <div class="flex-1 overflow-y-auto">
          <DataTable :table="roster" :loading="members.isPending.value" :more="members.hasNextPage.value ? members.fetchNextPage : undefined">
            <template #empty>
              <Problem v-if="members.isError.value" :error="members.error.value" @retry="members.refetch()" />
              <Notice v-else :description="t('tenants.noMembers')" />
            </template>
          </DataTable>
        </div>
      </SheetContent>
    </Sheet>

    <Modal v-model:open="creating" :title="t('tenants.create')" :description="t('tenants.createNote')" :action="t('tenants.create')" :busy="create.isPending" :disabled="!ready" @submit="form.handleSubmit()">
      <FieldGroup>
        <form.Field v-slot="{ field }" name="name">
          <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
            <FieldLabel :for="field.name">
              {{ t('tenants.name') }}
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
              {{ t('tenants.slug') }}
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
              {{ t('tenants.slugNote') }}
            </FieldDescription>
          </Field>
        </form.Field>
      </FieldGroup>
    </Modal>

    <Confirm
      :open="target !== null"
      :title="target ? t('tenants.confirm.title', { name: target.account?.name || target.email }) : ''"
      :description="t('tenants.confirm.note', { tenant: selected?.name ?? '' })"
      :action="t('tenants.confirm.action')"
      :busy="impersonate.isPending"
      @update:open="target = null"
      @confirm="start"
    />
  </Page>
</template>
