<script setup lang="ts">
import type { Tile } from '@skillroute/components'
import { Ellipsis, Plus, ShieldCheck, ShieldOff, Trash2, UserPlus, Users, UsersRound } from '@lucide/vue'
import { Board, columnHelper, DataTable, Donut, Enum, Menu, Notice, Page, Panel, Person, Picker, Strip, Titlebar, useDataTable } from '@skillroute/components'
import * as models from '@skillroute/models'
import { ingest, violations } from '@skillroute/queries'
import { Badge, Button, Field, FieldDescription, FieldError, FieldGroup, FieldLabel, Input, Item, ItemActions, ItemContent, ItemDescription, ItemGroup, ItemTitle, Sheet, SheetContent, Skeleton } from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { Link } from '@tanstack/vue-router'
import { computed, h, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { Confirm, Entity, Meter, Modal, Problem } from '../../../components'
import { useBindings, useBindingText, useDirectory, useMe, useSearchParams } from '../../../composables'

type Group = models.ingest.Group
type Membership = models.ingest.Membership

const { search, update } = useSearchParams('/_shell/groups/')
const { t, n } = useI18n()
const { tenant, covers, granted } = useMe()
const { members, groups } = useDirectory()
const bindings = useBindings(() => granted('iam.bindings.read'))
const text = useBindingText()

const writable = computed(() => covers('iam.groups.write', tenant.value?.address ?? ''))
const rows = computed(() => groups.data.value?.groups ?? [])
const active = computed(() => (members.data.value ?? []).filter((member) => member.status === 'active'))
const owned = computed(() => (bindings.data.value ?? []).filter((binding) => binding.principal_type === 'group'))
const grants = computed(() => {
  const found = new Map<string, number>()
  for (const binding of owned.value) if (binding.effect === 'allow') found.set(binding.principal_id, (found.get(binding.principal_id) ?? 0) + 1)
  return found
})
const size = (group: Group) => group.size ?? 0
const share = (group: Group) => (active.value.length ? Math.min(100, (size(group) / active.value.length) * 100) : 0)
const occupied = computed(() => rows.value.reduce((sum, group) => sum + size(group), 0))

const metrics = computed<Tile[]>(() => {
  const empty = rows.value.filter((group) => !grants.value.get(String(group.id))).length
  const denies = owned.value.filter((binding) => binding.effect === 'deny').length
  const allows = owned.value.length - denies
  const vacant = rows.value.filter((group) => !size(group)).length
  const slice = (label: string, value: number, color?: string) => ({ label, value, detail: n(value, 'integer'), color })
  return [
    {
      label: t('groups.metrics.total'),
      icon: UsersRound,
      value: n(rows.value.length, 'integer'),
      detail: t('groups.metrics.totalNote'),
      mark: 'gauge',
      parts: [slice(t('groups.metrics.filled'), rows.value.length - vacant), slice(t('groups.metrics.empty'), vacant, 'var(--chart-muted)')],
    },
    {
      label: t('groups.metrics.seats'),
      icon: Users,
      value: n(occupied.value, 'integer'),
      detail: t('groups.metrics.seatsNote', { n: active.value.length }, active.value.length),
      parts: [...rows.value].sort((first, second) => size(second) - size(first)).slice(0, 6).map((group) => slice(group.name, size(group))),
    },
    ...(granted('iam.bindings.read')
      ? [
          {
            label: t('groups.metrics.grants'),
            icon: ShieldCheck,
            value: n(allows, 'integer'),
            detail: t('groups.metrics.grantsNote', { n: denies }, denies),
            parts: [slice(t('effect.allow'), allows, 'var(--good)'), slice(t('effect.deny'), denies, 'var(--bad)')],
          },
          {
            label: t('groups.metrics.idle'),
            icon: ShieldOff,
            value: n(empty, 'integer'),
            detail: t('groups.metrics.idleNote'),
            parts: [slice(t('groups.metrics.granted'), rows.value.length - empty), slice(t('groups.metrics.ungranted'), empty, 'var(--chart-muted)')],
          },
        ]
      : []),
  ]
})

const roles = computed(() => {
  const counts = new Map<string, number>()
  for (const binding of owned.value) {
    if (binding.effect !== 'allow') continue
    const label = text.role(binding)
    counts.set(label, (counts.get(label) ?? 0) + 1)
  }
  return [...counts].map(([label, value]) => ({ label, value })).sort((first, second) => second.value - first.value)
})
const seats = computed(() => {
  const ranked = rows.value.filter(size).map((group) => ({ label: group.name, value: size(group) })).sort((a, b) => b.value - a.value)
  const rest = ranked.slice(5).reduce((sum, part) => sum + part.value, 0)
  return rest ? [...ranked.slice(0, 5), { label: t('groups.sizes.other'), value: rest }] : ranked
})

const selected = computed(() => rows.value.find((group) => group.id === search.value.group))
const roster = ingest.useListGroupMembers(() => search.value.group, { query: { enabled: () => search.value.group > 0 } })
const people = computed(() => roster.data.value?.memberships ?? [])
const detail = computed(() => owned.value.filter((binding) => binding.principal_id === String(search.value.group)))
const candidates = computed(() => {
  const inside = new Set(people.value.map((item) => item.member_id))
  return active.value.filter((member) => !inside.has(member.id)).map((member) => ({ value: member.id, label: member.account?.name || member.email, detail: member.email }))
})

const invalidates = [['groups'], ['members'], ['bindings']]
const create = reactive(ingest.useCreateGroup({ mutation: { meta: { invalidates, success: (group: Group) => ({ key: 'groups.created', params: { name: group.name } }) } } }))
const rename = reactive(ingest.useUpdateGroup({ mutation: { meta: { invalidates, success: (group: Group) => ({ key: 'groups.renamed', params: { name: group.name } }) } } }))
const destroy = reactive(ingest.useDeleteGroup({ mutation: { meta: { invalidates } } }))
const join = reactive(ingest.useAddGroupMember({ mutation: { meta: { invalidates } } }))
const leave = reactive(ingest.useRemoveGroupMember({ mutation: { meta: { invalidates } } }))

const creating = ref(false)
const editing = ref<Group | null>(null)
const doomed = ref<Group | null>(null)
const newcomer = ref('')
const required = ({ value }: { value: string }) => (value.trim() ? undefined : t('ui.required'))

const draft = useForm({
  defaultValues: { name: '', slug: '' },
  validators: { onSubmit: models.ingest.CreateGroupBody.pick({ name: true, slug: true }) },
  onSubmit: ({ value }) =>
    create.mutate({ data: { name: value.name.trim(), slug: value.slug.trim() } }, {
      onSuccess: () => (creating.value = false),
      onError: (error) => draft.setErrorMap({ onSubmit: { fields: violations(error) } }),
    }),
})
const creatable = draft.useSelector((state) => state.canSubmit)

const naming = useForm({
  defaultValues: { name: '' },
  validators: { onSubmit: models.ingest.UpdateGroupBody },
  onSubmit: ({ value }) => {
    const group = editing.value
    if (group) rename.mutate({ group: group.id, data: { name: value.name.trim() } }, { onSuccess: () => (editing.value = null), onError: (error) => naming.setErrorMap({ onSubmit: { fields: violations(error) } }) })
  },
})
const renamable = naming.useSelector((state) => state.canSubmit)

function open() {
  draft.reset()
  create.reset()
  creating.value = true
}

function edit(group: Group) {
  naming.reset({ name: group.name })
  rename.reset()
  editing.value = group
}

function remove() {
  const group = doomed.value
  if (!group) return
  destroy.mutate({ group: group.id }, {
    onSuccess: () => {
      doomed.value = null
      if (search.value.group === group.id) update({ group: 0 })
      toast.success(t('groups.removed', { name: group.name }))
    },
  })
}

function add() {
  const group = selected.value
  const member = newcomer.value
  if (!group || !member) return
  join.mutate({ group: group.id, member }, {
    onSuccess: () => {
      newcomer.value = ''
      toast.success(t('groups.added', { member: candidates.value.find((item) => item.value === member)?.label ?? member, group: group.name }))
    },
  })
}

function drop(item: Membership) {
  const group = selected.value
  if (group) leave.mutate({ group: group.id, member: item.member_id }, { onSuccess: () => toast.success(t('groups.dropped', { member: item.name || item.email, group: group.name })) })
}

const column = columnHelper<Group>()
const columns = column.columns([
  column.accessor('name', {
    header: () => t('term.name'),
    cell: ({ row }) =>
      h('button', { type: 'button', class: 'group flex max-w-72 min-w-0 text-left outline-none focus-visible:underline', onClick: () => update({ group: row.original.id }) }, [
        h(Entity, { name: row.original.name, detail: row.original.slug }),
      ]),
  }),
  column.accessor((row) => size(row), {
    id: 'size',
    header: () => t('groups.size'),
    cell: ({ row }) => h(Meter, { value: size(row.original), total: active.value.length, title: t('groups.share', { n: Math.round(share(row.original)) }) }),
    meta: { align: 'end' },
  }),
  column.accessor((row) => grants.value.get(String(row.id)) ?? 0, { id: 'grants', header: () => t('groups.grants'), cell: ({ getValue }) => n(getValue(), 'integer'), meta: { align: 'end', from: '2xl' } }),
  column.display({
    id: 'actions',
    cell: ({ row }) =>
      writable.value
        ? h('span', { class: 'flex justify-end' }, [
            h(
              Menu,
              {
                items: [
                  { label: t('groups.open'), select: () => update({ group: row.original.id }) },
                  { label: t('groups.rename'), select: () => edit(row.original) },
                  { label: t('groups.remove'), destructive: true, select: () => (doomed.value = row.original) },
                ],
              },
              () => h(Button, { variant: 'ghost', size: 'icon-xs', 'aria-label': t('ui.more'), title: t('ui.more') }, () => h(Ellipsis)),
            ),
          ])
        : null,
  }),
])

const table = useDataTable({ name: 'groups', columns, data: rows })
</script>

<template>
  <Page :title="t('groups.title')" :description="t('groups.description')">
    <template v-if="writable" #actions>
      <Button size="sm" @click="open">
        <Plus />
        {{ t('groups.create') }}
      </Button>
    </template>

    <Strip :items="metrics" />

    <Board class="lg:grid-cols-2">
      <Panel :title="t('groups.mix.title')" :description="t('groups.mix.description')">
        <Skeleton v-if="groups.isPending.value" class="h-72 w-full" />
        <Notice v-else-if="!roles.length" :icon="ShieldCheck" :description="t('groups.mix.empty')" class="flex-1" />
        <Donut v-else :parts="roles" pie />
      </Panel>
      <Panel :title="t('groups.sizes.title')" :description="t('groups.sizes.description')">
        <Skeleton v-if="groups.isPending.value" class="h-72 w-full" />
        <Notice v-else-if="!seats.length" :icon="Users" :description="t('groups.sizes.empty')" class="flex-1" />
        <Donut v-else :parts="seats" :label="n(occupied, 'integer')" :caption="t('groups.sizes.caption')" />
      </Panel>
    </Board>

    <Panel :title="t('groups.list')" :description="t('groups.note')" flush>
      <template #badges>
        <Badge v-if="rows.length" variant="count">{{ t('groups.count', { n: rows.length }, rows.length) }}</Badge>
      </template>
      <DataTable :table="table" :loading="groups.isPending.value">
        <template #empty>
          <Problem v-if="groups.isError.value" :error="groups.error.value" @retry="groups.refetch()" />
          <Notice v-else :icon="UsersRound" :description="t('groups.empty')">
            <Button v-if="writable" variant="outline" size="sm" @click="open">
              <Plus />
              {{ t('groups.create') }}
            </Button>
          </Notice>
        </template>
      </DataTable>
    </Panel>

    <Sheet :open="search.group > 0" @update:open="(value) => !value && update({ group: 0 })">
      <SheetContent class="w-full gap-0 sm:max-w-md" :show-close-button="false">
        <Titlebar :title="selected?.name ?? t('groups.title')" :description="selected?.slug ?? ''" />
        <div class="flex-1 space-y-6 overflow-y-auto p-4">
          <section class="space-y-3">
            <header class="flex items-center gap-2">
              <h3 class="font-medium">{{ t('groups.members') }}</h3>
              <Badge variant="count">{{ n(people.length, 'integer') }}</Badge>
            </header>
            <p class="text-xs text-muted-foreground">{{ t('groups.membersNote') }}</p>
            <div v-if="writable && selected" class="flex gap-2">
              <Picker v-model="newcomer" :options="candidates" :label="t('groups.pick')" class="min-w-0 flex-1" />
              <Button size="sm" :disabled="!newcomer || join.isPending" @click="add">
                <UserPlus />
                {{ t('groups.add') }}
              </Button>
            </div>
            <Problem v-if="roster.isError.value" :error="roster.error.value" @retry="roster.refetch()" />
            <div v-else-if="roster.isPending.value" class="space-y-2">
              <Skeleton v-for="index in 3" :key="index" class="h-8 w-full" />
            </div>
            <ItemGroup v-else-if="people.length" class="gap-1">
              <Item v-for="item in people" :key="item.member_id" size="sm" class="px-0 py-2">
                <ItemContent class="min-w-0">
                  <Person :name="item.name || item.email" :detail="item.email" />
                </ItemContent>
                <ItemActions>
                  <Button v-if="writable" variant="ghost" size="icon-xs" class="text-bad hover:text-bad" :disabled="leave.isPending" :aria-label="t('groups.drop')" :title="t('groups.drop')" @click="drop(item)">
                    <Trash2 />
                  </Button>
                </ItemActions>
              </Item>
            </ItemGroup>
            <p v-else class="text-muted-foreground">{{ t('groups.nobody') }}</p>
          </section>

          <section class="space-y-3">
            <header class="flex items-center gap-2">
              <h3 class="font-medium">{{ t('groups.grants') }}</h3>
              <Badge variant="count">{{ n(detail.length, 'integer') }}</Badge>
            </header>
            <p class="text-xs text-muted-foreground">{{ t('groups.grantsNote') }}</p>
            <ItemGroup v-if="detail.length" class="gap-1">
              <Item v-for="binding in detail" :key="binding.id" size="sm" class="px-0 py-2">
                <ItemContent class="gap-0.5">
                  <ItemTitle class="text-[13px]">{{ text.role(binding) }}</ItemTitle>
                  <ItemDescription class="text-xs">
                    <Link v-if="binding.scope_type === 'node' && text.place(binding)" to="/namespaces/$namespace" :params="{ namespace: text.place(binding)! }" class="hover:underline">{{ text.scope(binding) }}</Link>
                    <template v-else>{{ text.scope(binding) }}</template>
                  </ItemDescription>
                </ItemContent>
                <ItemActions>
                  <Enum v-if="binding.effect === 'deny'" kind="effect" value="deny" />
                  <span class="text-xs" :class="(text.days(binding) ?? 99) <= 3 ? 'text-bad' : 'text-muted-foreground'">{{ text.expiry(binding) }}</span>
                </ItemActions>
              </Item>
            </ItemGroup>
            <p v-else class="text-muted-foreground">{{ t('groups.ungranted') }}</p>
          </section>
        </div>
      </SheetContent>
    </Sheet>

    <Modal v-model:open="creating" :title="t('groups.create')" :description="t('groups.createNote')" :action="t('groups.create')" :busy="create.isPending" :disabled="!creatable" @submit="draft.handleSubmit()">
      <FieldGroup>
        <draft.Field v-slot="{ field }" name="name" :validators="{ onSubmit: required }">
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
        </draft.Field>
        <draft.Field v-slot="{ field }" name="slug" :validators="{ onSubmit: required }">
          <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
            <FieldLabel :for="field.name">{{ t('groups.slug') }}</FieldLabel>
            <Input
              :id="field.name"
              :model-value="field.state.value"
              class="font-mono"
              :aria-invalid="field.state.meta.errors.length > 0"
              @update:model-value="(value) => field.handleChange(String(value))"
              @blur="field.handleBlur"
            />
            <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
            <FieldDescription v-else>{{ t('groups.slugNote') }}</FieldDescription>
          </Field>
        </draft.Field>
      </FieldGroup>
    </Modal>

    <Modal :open="editing !== null" :title="t('groups.rename')" :description="editing?.slug ?? ''" :action="t('ui.save')" :busy="rename.isPending" :disabled="!renamable" @update:open="(value) => !value && (editing = null)" @submit="naming.handleSubmit()">
      <naming.Field v-slot="{ field }" name="name" :validators="{ onSubmit: required }">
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
      </naming.Field>
    </Modal>

    <Confirm
      :open="doomed !== null"
      :title="doomed ? t('groups.removeTitle', { name: doomed.name }) : ''"
      :description="doomed ? t('groups.removeNote', { n: grants.get(String(doomed.id)) ?? 0 }, grants.get(String(doomed.id)) ?? 0) : ''"
      :action="t('groups.remove')"
      :busy="destroy.isPending"
      @update:open="doomed = null"
      @confirm="remove"
    />
  </Page>
</template>
