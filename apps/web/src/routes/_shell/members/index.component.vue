<script setup lang="ts">
import type { Series, Tile } from '@skillroute/components'
import { CircleDashed, Ellipsis, FileUp, MailPlus, Search, UserPlus, UserRound, Users } from '@lucide/vue'
import { Badges, Board, Chart, columnHelper, DataTable, days, Donut, Entity, Enum, Menu, Notice, Page, Panel, Picker, Segments, Strip, useDataTable } from '@skillroute/components'
import { day, useLabel, useOptions } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { ingest, violations } from '@skillroute/queries'
import { Badge, Button, Checkbox, Field, FieldDescription, FieldError, FieldGroup, FieldLabel, FieldLegend, FieldSet, InputGroup, InputGroupAddon, InputGroupInput, Skeleton, Textarea } from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { useQueries, useQueryClient } from '@tanstack/vue-query'
import { useFileDialog } from '@vueuse/core'
import { computed, h, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { Confirm, Modal, Problem } from '../../../components'
import { useDirectory, useMe, useSearchParams } from '../../../composables'

type Member = models.ingest.Member
type Row = Member & { node: string; manager: string; groups: string[] }
type Status = 'all' | Member['status']
type Invitation = Pick<models.ingest.InviteMemberBody, 'type' | 'group_ids'> & { emails: string }
type Placement = Pick<models.ingest.UpdateMemberBody, 'node_id' | 'manager_id'>

const statuses = ['all', 'invited', 'active', 'inactive'] as const satisfies readonly Status[]
const shades: Record<Member['status'], string> = { active: 'var(--good)', invited: 'var(--chart-3)', inactive: 'var(--chart-muted)' }

const { search, update } = useSearchParams('/_shell/members/')
const { t, n, d } = useI18n()
const display = useLabel()
const { tenant, covers } = useMe()
const { members, groups, name, team } = useDirectory()
const nodes = ingest.useListNodes(undefined, { query: { staleTime: 5 * 60_000 } })

const all = computed(() => members.data.value ?? [])
const joinable = computed(() => groups.data.value?.groups ?? [])
const writable = computed(() => covers('iam.members.write', tenant.value?.address ?? ''))
const addresses = computed(() => new Map((nodes.data.value?.nodes ?? []).map((node) => [node.id, node.address])))
const seats = computed(() =>
  (nodes.data.value?.nodes ?? [])
    .filter((node) => tenant.value && node.status === 'active' && node.type !== 'personal' && (node.id === tenant.value.id || node.path.startsWith(`${tenant.value.path}.`)))
    .map((node) => ({ value: String(node.id), label: node.id === tenant.value?.id ? t('members.unassigned') : node.address, detail: node.name })),
)

const lists = useQueries({ queries: computed(() => joinable.value.map((group) => ingest.getListGroupMembersQueryOptions(group.id, { query: { staleTime: 5 * 60_000 } }))) })
const teams = computed(() => {
  const found = new Map<string, string[]>()
  for (const list of lists.value) for (const item of list.data?.memberships ?? []) found.set(item.member_id, [...(found.get(item.member_id) ?? []), team(item.group_id)])
  return found
})

const label = (member: Member) => member.account?.name || member.email
const manager = (member: Member) => member.path.split('.').at(-2)
const place = (member: Member) => (member.node_id === tenant.value?.id ? t('members.unassigned') : (addresses.value.get(member.node_id) ?? '—'))
const rows = computed<Row[]>(() => all.value.map((member) => ({ ...member, node: place(member), manager: name(manager(member)), groups: teams.value.get(member.id) ?? [] })))

const count = (status: Member['status'], list = all.value) => list.filter((member) => member.status === status).length
const metrics = computed<Tile[]>(() => {
  const guests = all.value.filter((member) => member.type === 'guest')
  const unassigned = all.value.filter((member) => member.status !== 'inactive' && member.node_id === tenant.value?.id)
  return [
    {
      label: t('members.metrics.total'),
      icon: Users,
      value: n(all.value.length, 'integer'),
      detail: t('members.metrics.totalNote', { n: count('active') }, count('active')),
      parts: (['active', 'invited', 'inactive'] as const).map((status) => ({ label: display('status', status), value: count(status), color: shades[status] })),
    },
    {
      label: t('members.metrics.invited'),
      icon: MailPlus,
      value: n(count('invited'), 'integer'),
      detail: t('members.metrics.invitedNote'),
      parts: (['member', 'guest'] as const).map((type) => ({ label: t(`membership.${type}`), value: all.value.filter((member) => member.status === 'invited' && member.type === type).length })),
    },
    {
      label: t('members.metrics.guests'),
      icon: UserRound,
      value: n(guests.length, 'integer'),
      detail: t('members.metrics.guestsNote'),
      parts: (['active', 'invited', 'inactive'] as const).map((status) => ({ label: t(`status.${status}`), value: count(status, guests), color: shades[status] })),
    },
    {
      label: t('members.metrics.unassigned'),
      icon: CircleDashed,
      value: n(unassigned.length, 'integer'),
      detail: t('members.metrics.unassignedNote'),
      parts: (['active', 'invited'] as const).map((status) => ({ label: t(`status.${status}`), value: count(status, unassigned), color: shades[status] })),
    },
  ]
})

const states = computed(() => (['active', 'invited', 'inactive'] as const).map((status) => ({ label: t(`status.${status}`), value: count(status), color: shades[status] })).filter((part) => part.value))
const growth = computed(() => {
  const first = Math.min(Date.now() - 11 * 7 * day, ...all.value.map((member) => Date.parse(member.created_at)))
  const { values, weeks } = days([{ at: new Date(first).toISOString(), count: 0 }, { at: new Date().toISOString(), count: 0 }, ...all.value.map((member) => ({ at: member.created_at, count: 1 }))])
  const added = weeks.map((_week, column) => values.reduce((sum, row) => sum + (row[column] ?? 0), 0))
  return { weeks, totals: added.reduce<number[]>((totals, value) => [...totals, (totals.at(-1) ?? 0) + value], []) }
})
const labels = computed(() => growth.value.weeks.map((week) => d(week, 'day')))
const titles = computed(() => growth.value.weeks.map((week) => t('members.growth.week', { date: d(week, 'date') })))
const series = computed<Series[]>(() => [{ key: 'members', label: t('members.growth.total'), color: 'var(--chart-1)', mark: 'area', values: growth.value.totals }])

const client = useQueryClient()
const invite = reactive(ingest.useInviteMember())
const change = reactive(ingest.useUpdateMember({ mutation: { meta: { invalidates: [['members']] } } }))
const withdraw = reactive(ingest.useDeleteMember({ mutation: { meta: { invalidates: [['members']], success: { key: 'members.withdrawn' } } } }))

const types = useOptions('membership', ['member', 'guest'] as const)
const parse = (text: string) => [...new Set(text.split(/[\s,;]+/).map((item) => item.trim().toLowerCase()).filter(Boolean))]
const invalid = ({ value }: { value: string }) => {
  const found = parse(value)
  const wrong = found.filter((item) => !models.ingest.InviteMemberBody.shape.email.safeParse(item).success)
  if (wrong.length) return t('members.malformed', { emails: wrong.join(t('ui.separator')) })
  return found.length ? undefined : t('ui.required')
}
const pick = (list: number[] | undefined, id: number, on: boolean | 'indeterminate') => (on === true ? [...(list ?? []), id] : (list ?? []).filter((item) => item !== id))
const fresh = (): Invitation => ({ emails: '', type: 'member', group_ids: [] })

const inviting = ref(false)
const invitation = useForm({
  defaultValues: fresh(),
  validators: { onSubmit: models.ingest.InviteMemberBody.pick({ type: true, group_ids: true }).extend({ emails: models.ingest.Member.shape.email }) },
  onSubmit: async ({ value }) => {
    const emails = parse(value.emails)
    const failed: Array<{ email: string; error: unknown }> = []
    for (const email of emails) {
      await invite.mutateAsync({ data: { email, type: value.type, group_ids: value.group_ids?.length ? value.group_ids : undefined } }).catch((error: unknown) => failed.push({ email, error }))
    }
    await Promise.all([client.invalidateQueries({ queryKey: ['members'] }), client.invalidateQueries({ queryKey: ['groups'] })])
    const sent = emails.length - failed.length
    if (sent) toast.success(t('members.invited', { n: sent }, sent))
    const first = failed[0]
    if (!first) {
      inviting.value = false
      return
    }
    invitation.setFieldValue('emails', failed.map((item) => item.email).join('\n'))
    invitation.setErrorMap({ onSubmit: { fields: Object.fromEntries(Object.entries(violations(first.error)).map(([path, message]) => [path === 'email' ? 'emails' : path.replace(/\[\d+\]$/, ''), message])) } })
  },
})
const ready = invitation.useSelector((state) => state.canSubmit)
const submitting = invitation.useSelector((state) => state.isSubmitting)
const emails = invitation.useSelector((state) => state.values.emails)
const outgoing = computed(() => parse(emails.value).length)

const dialog = useFileDialog({ accept: '.csv,text/csv,text/plain', multiple: false, reset: true })
dialog.onChange(async (files) => {
  const file = files?.[0]
  if (!file) return
  const found = (await file.text()).match(/[^\s,;"'<>]+@[^\s,;"'<>]+/g) ?? []
  invitation.setFieldValue('emails', [...parse(invitation.getFieldValue('emails')), ...found].join('\n'))
})

function open() {
  invitation.reset(fresh())
  invite.reset()
  inviting.value = true
}

const editing = ref<Member | null>(null)
const spot = (member?: Member): Placement => ({ node_id: member?.node_id, manager_id: member ? (manager(member) ?? '') : '' })
const placement = useForm({
  defaultValues: spot(),
  validators: { onSubmit: models.ingest.UpdateMemberBody.pick({ node_id: true, manager_id: true }) },
  onSubmit: ({ value }) => {
    const member = editing.value
    if (!member) return
    change.mutate({ member: member.id, data: value }, {
      onSuccess: () => {
        editing.value = null
        toast.success(t('members.saved', { name: label(member) }))
      },
      onError: (error) => placement.setErrorMap({ onSubmit: { fields: violations(error) } }),
    })
  },
})
const placeable = placement.useSelector((state) => state.canSubmit)
const managers = computed(() => {
  const member = editing.value
  if (!member) return []
  return [
    { value: '', label: t('members.top') },
    ...all.value.filter((item) => item.status === 'active' && !item.path.split('.').includes(member.id)).map((item) => ({ value: item.id, label: label(item), detail: item.email })),
  ]
})

function edit(member: Member) {
  placement.reset(spot(member))
  change.reset()
  editing.value = member
}

const stopping = ref<Member | null>(null)
const removing = ref<Member | null>(null)

function status(member: Member, value: 'active' | 'inactive') {
  change.mutate({ member: member.id, data: { status: value } }, {
    onSuccess: () => {
      stopping.value = null
      toast.success(t(value === 'active' ? 'members.restored' : 'members.stopped', { name: label(member) }))
    },
  })
}

function remove() {
  const member = removing.value
  if (member) withdraw.mutate({ member: member.id }, { onSuccess: () => (removing.value = null) })
}

const actions = (member: Member) => {
  if (member.status === 'invited') return [{ label: t('members.withdraw'), destructive: true, select: () => (removing.value = member) }]
  return [
    { label: t('members.edit'), select: () => edit(member) },
    member.status === 'active'
      ? { label: t('members.stop'), destructive: true, select: () => (stopping.value = member) }
      : { label: t('members.restore'), select: () => status(member, 'active') },
  ]
}

const column = columnHelper<Row>()
const columns = column.columns([
  column.accessor((row) => `${row.account?.name ?? ''} ${row.email}`, {
    id: 'member',
    header: () => t('members.member'),
    cell: ({ row }) => h(Entity, { name: label(row.original), detail: row.original.email }),
  }),
  column.accessor('node', { header: () => t('members.node'), meta: { muted: true, from: '3xl' } }),
  column.accessor('manager', { header: () => t('members.manager'), cell: ({ getValue }) => getValue() || '—', meta: { muted: true, from: '4xl' } }),
  column.accessor('type', { header: () => t('term.type'), cell: ({ getValue }) => display('membership', getValue()), enableGlobalFilter: false, meta: { muted: true, from: '2xl' } }),
  column.accessor('status', { header: () => t('term.status'), cell: ({ getValue }) => h(Enum, { kind: 'status', value: getValue(), dot: true }), filterFn: 'equals', enableGlobalFilter: false }),
  column.accessor('groups', {
    header: () => t('members.groups'),
    cell: ({ getValue }) => h(Badges, { items: getValue().map((item) => ({ key: item, label: item })) }),
    enableGlobalFilter: false,
    enableSorting: false,
    meta: { from: '5xl' },
  }),
  column.display({
    id: 'actions',
    cell: ({ row }) => {
      if (!writable.value) return null
      return h('span', { class: 'flex justify-end' }, [h(Menu, { items: actions(row.original) }, () => h(Button, { variant: 'ghost', size: 'icon-xs', 'aria-label': t('ui.more'), title: t('ui.more') }, () => h(Ellipsis)))])
    },
  }),
])

const globalFilter = computed({ get: () => search.value.q, set: (q: string) => update({ q }) })
const columnFilters = computed<Array<{ id: string; value: unknown }>>({
  get: () => (search.value.tab === 'all' ? [] : [{ id: 'status', value: search.value.tab }]),
  set: (filters) => {
    const find = (id: string) => filters.find((filter) => filter.id === id)?.value as string | undefined
    update({ tab: (find('status') ?? 'all') as Status })
  },
})

const table = useDataTable({ name: 'members', columns, data: rows, globalFilter, columnFilters })
const filtered = computed(() => table.getFilteredRowModel().rows.length)

const tally = (id: string) => table.getColumn(id)?.getFacetedUniqueValues() ?? new Map<unknown, number>()
const total = (counts: Map<unknown, number>) => [...counts.values()].reduce((sum, value) => sum + value, 0)
const tabs = useOptions('members.tabs', statuses)
const segments = computed(() => {
  const counts = tally('status')
  return tabs.value.map((tab) => ({ ...tab, count: tab.value === 'all' ? total(counts) : (counts.get(tab.value) ?? 0) }))
})
</script>

<template>
  <Page :title="t('members.title')" :description="t('members.description')">
    <template v-if="writable" #actions>
      <Button size="sm" @click="open">
        <UserPlus />
        {{ t('members.invite') }}
      </Button>
    </template>

    <template #filters>
      <InputGroup class="h-8 w-60">
        <InputGroupAddon>
          <Search />
        </InputGroupAddon>
        <InputGroupInput v-model="globalFilter" class="text-[13px]" :placeholder="t('members.search')" :aria-label="t('members.search')" />
      </InputGroup>
    </template>

    <Strip :items="metrics" />

    <Board class="xl:grid-cols-3">
      <Panel class="xl:col-span-2" :title="t('members.growth.title')" :description="t('members.growth.description')">
        <Skeleton v-if="members.isPending.value" class="h-56 w-full" />
        <Notice v-else-if="!all.length" :icon="Users" :description="t('members.empty')" class="flex-1" />
        <Chart v-else :labels="labels" :titles="titles" :series="series" :format="(value: number) => n(value, 'integer')" :height="200" partial />
      </Panel>
      <Panel :title="t('members.mix.title')" :description="t('members.mix.description')">
        <Skeleton v-if="members.isPending.value" class="h-56 w-full" />
        <Notice v-else-if="!states.length" :icon="Users" :description="t('members.empty')" class="flex-1" />
        <Donut v-else :parts="states" pie />
      </Panel>
    </Board>

    <Panel :title="t(`members.tabs.${search.tab}`)" :description="t('members.note')" flush>
      <template #badges>
        <Badge v-if="filtered" variant="count">{{ t('members.count', { n: filtered }, filtered) }}</Badge>
      </template>
      <DataTable :table="table" :loading="members.isPending.value">
        <template #filters>
          <Segments :model-value="search.tab" :options="segments" @update:model-value="(tab) => update({ tab })" />
        </template>
        <template #empty>
          <Problem v-if="members.isError.value" :error="members.error.value" @retry="members.refetch()" />
          <Notice v-else :icon="Users" :description="t('members.empty')">
            <Button v-if="writable" variant="outline" size="sm" @click="open">
              <UserPlus />
              {{ t('members.invite') }}
            </Button>
          </Notice>
        </template>
      </DataTable>
    </Panel>

    <Modal v-model:open="inviting" :title="t('members.invite')" :description="t('members.inviteNote')" :action="t('members.send', { n: outgoing }, outgoing)" :busy="submitting" :disabled="!ready" class="sm:max-w-lg" @submit="invitation.handleSubmit()">
      <FieldGroup>
        <invitation.Field v-slot="{ field }" name="emails" :validators="{ onChange: invalid }">
          <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
            <div class="flex items-center justify-between gap-2">
              <FieldLabel :for="field.name">{{ t('members.emails') }}</FieldLabel>
              <Button type="button" variant="outline" size="xs" @click="dialog.open()">
                <FileUp />
                {{ t('members.csv') }}
              </Button>
            </div>
            <Textarea
              :id="field.name"
              :model-value="field.state.value"
              rows="4"
              class="shadow-none"
              :aria-invalid="field.state.meta.errors.length > 0"
              @update:model-value="(value) => field.handleChange(String(value))"
              @blur="field.handleBlur"
            />
            <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
            <FieldDescription v-else>{{ t('members.emailsNote') }}</FieldDescription>
          </Field>
        </invitation.Field>
        <invitation.Field v-slot="{ field }" name="type">
          <Field>
            <FieldLabel :for="field.name">{{ t('term.type') }}</FieldLabel>
            <Picker :id="field.name" :model-value="field.state.value ?? 'member'" :options="types" :label="t('term.type')" class="w-full" @update:model-value="field.handleChange" />
            <FieldDescription>{{ t('members.typeNote') }}</FieldDescription>
          </Field>
        </invitation.Field>
        <invitation.Field v-if="joinable.length" v-slot="{ field }" name="group_ids">
          <FieldSet>
            <FieldLegend variant="label" class="mb-0">{{ t('members.groups') }}</FieldLegend>
            <FieldGroup data-slot="checkbox-group" class="grid max-h-40 gap-2 overflow-y-auto rounded-md border p-3 sm:grid-cols-2">
              <Field v-for="group in joinable" :key="group.id" orientation="horizontal">
                <Checkbox :id="`invite-group-${group.id}`" :model-value="(field.state.value ?? []).includes(group.id)" @update:model-value="(on) => field.handleChange(pick(field.state.value, group.id, on))" />
                <FieldLabel :for="`invite-group-${group.id}`" class="min-w-0 truncate font-normal">{{ group.name }}</FieldLabel>
              </Field>
            </FieldGroup>
            <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
          </FieldSet>
        </invitation.Field>
      </FieldGroup>
    </Modal>

    <Modal :open="editing !== null" :title="t('members.edit')" :description="editing ? label(editing) : ''" :action="t('ui.save')" :busy="change.isPending" :disabled="!placeable" @update:open="(value) => !value && (editing = null)" @submit="placement.handleSubmit()">
      <FieldGroup>
        <placement.Field v-slot="{ field }" name="node_id">
          <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
            <FieldLabel :for="field.name">{{ t('members.node') }}</FieldLabel>
            <Picker :id="field.name" :model-value="String(field.state.value ?? '')" :options="seats" :label="t('members.node')" class="w-full" @update:model-value="(value) => field.handleChange(Number(value))" />
            <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
            <FieldDescription v-else>{{ t('members.nodeNote') }}</FieldDescription>
          </Field>
        </placement.Field>
        <placement.Field v-slot="{ field }" name="manager_id">
          <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
            <FieldLabel :for="field.name">{{ t('members.manager') }}</FieldLabel>
            <Picker :id="field.name" :model-value="field.state.value ?? ''" :options="managers" :label="t('members.manager')" class="w-full" @update:model-value="field.handleChange" />
            <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
            <FieldDescription v-else>{{ t('members.managerNote') }}</FieldDescription>
          </Field>
        </placement.Field>
      </FieldGroup>
    </Modal>

    <Confirm
      :open="stopping !== null"
      :title="stopping ? t('members.stopTitle', { name: label(stopping) }) : ''"
      :description="t('members.stopNote')"
      :action="t('members.stop')"
      :busy="change.isPending"
      @update:open="stopping = null"
      @confirm="stopping && status(stopping, 'inactive')"
    />
    <Confirm
      :open="removing !== null"
      :title="removing ? t('members.withdrawTitle', { email: removing.email }) : ''"
      :description="t('members.withdrawNote')"
      :action="t('members.withdraw')"
      :busy="withdraw.isPending"
      @update:open="removing = null"
      @confirm="remove"
    />
  </Page>
</template>
