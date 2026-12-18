<script setup lang="ts">
import type { Series, Tile } from '@skillroute/components'
import { Ban, CalendarClock, Hourglass, KeyRound, Plus, RotateCw, Trash2 } from '@lucide/vue'
import { Badges, Board, Chart, columnHelper, DataTable, days, Donut, Enum, Notice, Page, Panel, Person, Picker, Segments, Strip, useDataTable } from '@skillroute/components'
import { useLabel, useTime } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { ingest, violations } from '@skillroute/queries'
import { Badge, Button, Field, FieldDescription, FieldError, FieldGroup, FieldLabel, Input, Skeleton, ToggleGroup, ToggleGroupItem } from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { computed, h, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Confirm, Entity, Expiry, Modal, Problem, Snippet } from '../../../components'
import { useDirectory, useMe, useSearchParams } from '../../../composables'

type Key = models.ingest.Key
type Level = Key['type']
type Status = 'active' | 'expired' | 'revoked'

const day = 86_400_000
const prefixes: Record<Level, string> = { system: 'ak_sys_', tenant: 'ak_tnt_', user: 'ak_usr_' }
const hues: Record<Level, string> = { system: 'var(--chart-4)', tenant: 'var(--chart-1)', user: 'var(--chart-2)' }

const { t, n, d } = useI18n()
const display = useLabel()
const time = useTime()
const { me, tenant, covers } = useMe()
const { search, update } = useSearchParams('/_shell/keys/')

const address = computed(() => tenant.value?.address ?? '')
const platform = computed(() => covers('iam.keys.read', '*'))
const impersonating = computed(() => Boolean(me.value?.impersonation))
const writable = (level: Level) => !impersonating.value && (level === 'system' ? covers('iam.platform.write', '*') : covers('iam.keys.write', address.value))

const list = ingest.useListKeys(() => (platform.value ? { node_id: 1 } : {}), { query: { enabled: () => Boolean(me.value) } })
const { name, person } = useDirectory(() => (list.data.value?.keys ?? []).map((key) => key.member_id))
const bindings = ingest.useListBindings({ principal_type: 'key', limit: 100 })
const nodes = ingest.useListNodes()
const roles = ingest.useListRoles()
const registry = ingest.useGetRegistry()
const settings = ingest.useListSettings(() => encodeURIComponent(address.value), { query: { enabled: () => Boolean(address.value) } })

const loading = computed(() => list.isPending.value)
const keys = computed(() => list.data.value?.keys ?? [])
const status = (key: Key): Status => (key.revoked_at ? 'revoked' : Date.parse(key.expires_at) <= Date.now() ? 'expired' : 'active')
const active = computed(() => keys.value.filter((key) => status(key) === 'active'))
const rows = computed(() => (search.value.level === 'all' ? keys.value : keys.value.filter((key) => key.type === search.value.level)))

const custom = computed(() => new Map((roles.data.value?.roles ?? []).map((role) => [String(role.id), role.name])))
const places = computed(() => new Map((nodes.data.value?.nodes ?? []).map((node) => [String(node.id), node.address])))
const role = (binding: models.ingest.Binding) => (binding.role_type === 'preset' ? display('role', binding.role_id) : (custom.value.get(binding.role_id) ?? binding.role_id))
const scope = (binding: models.ingest.Binding) => {
  if (binding.scope_type !== 'node') return `${display('object', binding.scope_type)} ${binding.scope_id}`
  return binding.scope_id === '1' ? t('keys.platform') : (places.value.get(binding.scope_id) ?? binding.scope_id)
}
const grants = computed(() => {
  const found = new Map<string, Array<{ key: string; label: string }>>()
  for (const binding of bindings.data.value?.bindings ?? []) {
    const list = found.get(binding.principal_id) ?? []
    list.push({ key: String(binding.id), label: `${role(binding)} · ${scope(binding)}` })
    found.set(binding.principal_id, list)
  }
  return found
})
const names = computed(() => new Map(keys.value.map((key) => [String(key.id), key.name])))
const issuer = (key: Key) => key.path.split('.').slice(0, -1).at(-1)

const left = (key: Key) => Math.max(0, Math.ceil((Date.parse(key.expires_at) - Date.now()) / day))
const idle = (key: Key) => !key.used_at || Date.now() - Date.parse(key.used_at) > 30 * day

const levels = computed<Level[]>(() => (platform.value ? ['system', 'tenant', 'user'] : ['tenant', 'user']))
const tiles = computed<Tile[]>(() => {
  const slice = (label: string, value: number, color?: string) => ({ label, value, detail: n(value, 'integer'), color })
  const expiring = active.value.filter((key) => left(key) <= 7)
  const dormant = active.value.filter(idle)
  const revoked = keys.value.filter((key) => status(key) === 'revoked').length
  const expired = keys.value.filter((key) => status(key) === 'expired').length
  return [
    {
      label: t('keys.metrics.active'),
      icon: KeyRound,
      value: n(active.value.length, 'integer'),
      detail: t('keys.metrics.activeNote'),
      parts: levels.value.map((level) => slice(display('level', level), active.value.filter((key) => key.type === level).length, hues[level])),
    },
    {
      label: t('keys.metrics.expiring'),
      icon: CalendarClock,
      value: n(expiring.length, 'integer'),
      detail: t('keys.metrics.expiringNote'),
      parts: [slice(t('keys.metrics.used'), expiring.filter((key) => !idle(key)).length, 'var(--good)'), slice(t('keys.metrics.idle'), expiring.filter(idle).length, 'var(--chart-muted)')],
    },
    {
      label: t('keys.metrics.idle'),
      icon: Hourglass,
      value: n(dormant.length, 'integer'),
      detail: t('keys.metrics.idleNote'),
      parts: [slice(t('keys.metrics.never'), dormant.filter((key) => !key.used_at).length), slice(t('keys.metrics.stale'), dormant.filter((key) => key.used_at).length)],
    },
    {
      label: t('keys.metrics.closed'),
      icon: Ban,
      value: n(revoked + expired, 'integer'),
      detail: t('keys.metrics.closedNote'),
      mark: 'tally',
      parts: [slice(t('status.revoked'), revoked, 'var(--bad)'), slice(t('status.expired'), expired, 'var(--chart-muted)')],
    },
  ]
})
const segments = computed(() => (['all', ...levels.value] as const).map((value) => ({ value, label: value === 'all' ? t('keys.all') : display('level', value), count: value === 'all' ? keys.value.length : keys.value.filter((key) => key.type === value).length })))

const mix = computed(() => levels.value.map((level) => ({ label: display('level', level), value: keys.value.filter((key) => key.type === level).length, color: hues[level] })).filter((part) => part.value))
const issued = computed(() => {
  const first = Math.min(Date.now() - 11 * 7 * day, ...keys.value.map((key) => Date.parse(key.created_at)))
  const anchors = [{ at: new Date(first).toISOString(), count: 0 }, { at: new Date().toISOString(), count: 0 }]
  return levels.value.map((level) => ({ level, ...days([...anchors, ...keys.value.filter((key) => key.type === level).map((key) => ({ at: key.created_at, count: 1 }))]) }))
})
const weeks = computed(() => issued.value[0]?.weeks ?? [])
const labels = computed(() => weeks.value.map((week) => d(week, 'day')))
const titles = computed(() => weeks.value.map((week) => t('keys.trend.week', { date: d(week, 'date') })))
const series = computed<Series[]>(() =>
  issued.value.map(({ level, values, weeks: columns }) => ({
    key: level,
    label: display('level', level),
    color: hues[level],
    mark: 'area',
    values: columns.map((_week, column) => values.reduce((sum, row) => sum + (row[column] ?? 0), 0)),
  })),
)

const lifetime = computed(() => Number(settings.data.value?.settings.find((item) => item.name === 'iam.keys.lifetime')?.value ?? 365))
const choices = computed(() => [
  ...(registry.data.value?.roles ?? []).map((item) => ({ value: `preset:${item.slug}`, label: display('role', item.slug) })),
  ...(kind.value === 'system' ? [] : (roles.data.value?.roles ?? []).map((item) => ({ value: `role:${item.id}`, label: item.name }))),
])
const scopes = computed(() =>
  (nodes.data.value?.nodes ?? [])
    .filter((node) => tenant.value && node.type !== 'personal' && (node.id === tenant.value.id || node.path.startsWith(`${tenant.value.path}.`)))
    .map((node) => ({ value: String(node.id), label: node.address })),
)
const kinds = computed(() => (['tenant', 'system'] as const).filter((level) => writable(level)))
const calendar = (at: Date) => `${at.getFullYear()}-${String(at.getMonth() + 1).padStart(2, '0')}-${String(at.getDate()).padStart(2, '0')}`
const deadline = (value: string) => new Date(Math.min(new Date(`${value}T23:59:59`).getTime(), Date.now() + lifetime.value * day - 60_000)).toISOString()

const drafting = ref(false)
const secret = ref<models.ingest.KeySecret | null>(null)
const pending = ref<{ key: Key; action: 'rotate' | 'revoke' } | null>(null)

const invalidates = [['keys'], ['bindings']]
const create = reactive(ingest.useCreateKey({ mutation: { meta: { invalidates, success: (created: models.ingest.KeySecret) => ({ key: 'keys.created', params: { name: created.name } }) } } }))
const rotate = reactive(ingest.useRotateKey({ mutation: { meta: { invalidates, success: (rotated: models.ingest.KeySecret) => ({ key: 'keys.rotated', params: { name: rotated.name } }) } } }))
const revoke = reactive(ingest.useRevokeKey({ mutation: { meta: { invalidates, success: (revoked: Key) => ({ key: 'keys.revoked', params: { name: revoked.name } }) } } }))

const defaults = (type: Level): models.ingest.CreateKeyBody['grants'] => [
  type === 'system'
    ? { role_type: 'preset', role_id: 'superadmin', scope_type: 'node', scope_id: '1' }
    : { role_type: 'preset', role_id: '', scope_type: 'node', scope_id: tenant.value ? String(tenant.value.id) : '' },
]
const blank = (type: Level): models.ingest.CreateKeyBody => ({ type, name: '', grants: defaults(type) })
const required = ({ value }: { value: string | undefined }) => (value?.trim() ? undefined : t('ui.required'))

const form = useForm({
  defaultValues: blank('tenant'),
  validators: { onSubmit: models.ingest.CreateKeyBody },
  onSubmit: ({ value }) => {
    create.mutate(
      { data: { ...value, name: value.name.trim() } },
      {
        onSuccess: (created) => {
          drafting.value = false
          secret.value = created
        },
        onError: (error) => form.setErrorMap({ onSubmit: { fields: violations(error) } }),
      },
    )
  },
})
const ready = form.useSelector((state) => state.canSubmit)
const kind = form.useSelector((state) => state.values.type)
const grant = form.useSelector((state) => state.values.grants?.[0])

function open() {
  create.reset()
  form.reset(blank(kinds.value[0] ?? 'tenant'))
  drafting.value = true
}

function shift(level: Level) {
  form.setFieldValue('type', level)
  form.setFieldValue('grants', defaults(level))
}

function choose(value: string, change: (id: string) => void) {
  const [type, id = ''] = value.split(':')
  form.setFieldValue('grants[0].role_type', type === 'role' ? 'role' : 'preset')
  change(id)
}

function confirm() {
  const found = pending.value
  if (!found) return
  if (found.action === 'rotate') {
    rotate.mutate({ key: found.key.id }, {
      onSuccess: (rotated) => {
        pending.value = null
        secret.value = rotated
      },
    })
    return
  }
  revoke.mutate({ key: found.key.id }, { onSuccess: () => (pending.value = null) })
}

const column = columnHelper<Key>()
const columns = column.columns([
  column.accessor('name', {
    header: () => t('keys.name'),
    cell: ({ row }) => h(Entity, { name: row.original.name, detail: `${prefixes[row.original.type]}…${row.original.suffix}`, class: 'max-w-64' }),
  }),
  column.accessor('type', { header: () => t('keys.level'), cell: ({ getValue }) => h(Enum, { kind: 'level', value: getValue() }) }),
  column.display({
    id: 'grants',
    header: () => t('keys.grants'),
    cell: ({ row }) => {
      const items = grants.value.get(String(row.original.id)) ?? []
      return items.length ? h(Badges, { items, limit: 2 }) : h('span', { class: 'text-muted-foreground' }, '—')
    },
    meta: { from: '3xl' },
  }),
  column.display({
    id: 'creator',
    header: () => t('keys.creator'),
    cell: ({ row }) => {
      const key = row.original
      const parent = issuer(key)
      const by = parent ? t('keys.issued', { name: names.value.get(parent) ?? `#${parent}` }) : undefined
      if (key.member_id) return h(Person, { name: name(key.member_id), detail: by ?? person(key.member_id)?.email, class: 'max-w-56' })
      return by ?? '—'
    },
    meta: { from: '4xl' },
  }),
  column.accessor('expires_at', {
    header: () => t('keys.expires'),
    cell: ({ row }) =>
      status(row.original) === 'active'
        ? h(Expiry, { start: row.original.created_at, end: row.original.expires_at, label: t('keys.left', left(row.original)), title: d(new Date(row.original.expires_at), 'date') })
        : h('span', { class: 'text-muted-foreground' }, d(new Date(row.original.expires_at), 'date')),
  }),
  column.accessor('used_at', { header: () => t('keys.used'), cell: ({ getValue }) => { const used = getValue(); return used ? time(used) : t('keys.never') }, meta: { muted: true, from: '3xl' } }),
  column.display({ id: 'status', header: () => t('keys.status'), cell: ({ row }) => h(Enum, { kind: 'status', value: status(row.original), dot: true }) }),
  column.display({
    id: 'actions',
    cell: ({ row }) => {
      const key = row.original
      if (key.revoked_at || !writable(key.type === 'user' ? 'tenant' : key.type)) return null
      return h('span', { class: 'flex justify-end gap-1' }, [
        key.type === 'user' ? null : h(Button, { variant: 'ghost', size: 'icon-xs', 'aria-label': t('keys.rotate'), title: t('keys.rotate'), onClick: () => (pending.value = { key, action: 'rotate' }) }, () => h(RotateCw)),
        h(Button, { variant: 'ghost', size: 'icon-xs', class: 'text-bad hover:text-bad', 'aria-label': t('keys.revoke'), title: t('keys.revoke'), onClick: () => (pending.value = { key, action: 'revoke' }) }, () => h(Trash2)),
      ])
    },
  }),
])
const table = useDataTable({ name: 'keys', columns, data: rows })

const header = computed(() => (secret.value ? `Authorization: Bearer ${secret.value.secret}` : ''))
const failure = computed(() => list.error.value)
</script>

<template>
  <Page :title="t('keys.title')" :description="t('keys.description')">
    <template v-if="kinds.length" #actions>
      <Button size="sm" @click="open">
        <Plus />
        {{ t('keys.create') }}
      </Button>
    </template>

    <Strip :items="tiles" />

    <Board class="xl:grid-cols-3">
      <Panel class="xl:col-span-2" :title="t('keys.trend.title')" :description="t('keys.trend.description')">
        <Skeleton v-if="loading" class="h-56 w-full" />
        <Notice v-else-if="!keys.length" :icon="KeyRound" :description="t('keys.empty')" class="flex-1" />
        <Chart v-else :labels="labels" :titles="titles" :series="series" :format="(value: number) => n(value, 'integer')" :height="200" partial />
      </Panel>
      <Panel :title="t('keys.mix.title')" :description="t('keys.mix.description')">
        <Skeleton v-if="loading" class="h-56 w-full" />
        <Notice v-else-if="!mix.length" :icon="KeyRound" :description="t('keys.empty')" class="flex-1" />
        <Donut v-else :parts="mix" pie />
      </Panel>
    </Board>

    <Panel :title="t('keys.list')" :description="impersonating ? t('keys.impersonating') : t('keys.note')" flush>
      <template #badges>
        <Badge v-if="rows.length" variant="count">{{ t('keys.count', { n: rows.length }, rows.length) }}</Badge>
      </template>
      <DataTable :table="table" :loading="loading">
        <template #filters>
          <Segments :model-value="search.level" :options="segments" @update:model-value="(level) => update({ level })" />
        </template>
        <template #empty>
          <Problem v-if="failure" :error="failure" @retry="list.refetch()" />
          <Notice v-else :icon="KeyRound" :title="t('keys.empty')" :description="t('keys.emptyNote')">
            <Button v-if="kinds.length" size="sm" @click="open">
              <Plus />
              {{ t('keys.create') }}
            </Button>
          </Notice>
        </template>
      </DataTable>
    </Panel>

    <Modal v-model:open="drafting" :title="t('keys.create')" :description="t('keys.createNote')" :action="t('keys.create')" :busy="create.isPending" :disabled="!ready" @submit="form.handleSubmit()">
      <FieldGroup>
        <form.Field v-if="kinds.length > 1" v-slot="{ field }" name="type">
          <Field>
            <FieldLabel>{{ t('keys.level') }}</FieldLabel>
            <ToggleGroup type="single" variant="segment" :spacing="1" :model-value="field.state.value" :aria-label="t('keys.level')" @update:model-value="(value) => value && shift(value as Level)">
              <ToggleGroupItem v-for="item in kinds" :key="item" :value="item">
                {{ display('level', item) }}
              </ToggleGroupItem>
            </ToggleGroup>
          </Field>
        </form.Field>
        <form.Field v-slot="{ field }" name="name" :validators="{ onSubmit: required }">
          <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
            <FieldLabel :for="field.name">{{ t('keys.name') }}</FieldLabel>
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
        <form.Field v-slot="{ field }" name="grants[0].role_id" :validators="{ onSubmit: required }">
          <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
            <FieldLabel :for="field.name">{{ t('keys.role') }}</FieldLabel>
            <Picker
              :id="field.name"
              :model-value="field.state.value ? `${grant?.role_type}:${field.state.value}` : ''"
              :options="choices"
              :label="t('keys.role')"
              class="w-full"
              @update:model-value="(value) => choose(value, field.handleChange)"
            />
            <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
            <FieldDescription v-else-if="kind === 'system'">{{ t('keys.systemNote') }}</FieldDescription>
          </Field>
        </form.Field>
        <form.Field v-if="kind === 'tenant'" v-slot="{ field }" name="grants[0].scope_id" :validators="{ onSubmit: required }">
          <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
            <FieldLabel :for="field.name">{{ t('keys.scope') }}</FieldLabel>
            <Picker :id="field.name" :model-value="field.state.value ?? ''" :options="scopes" :label="t('keys.scope')" class="w-full" @update:model-value="field.handleChange" />
            <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
          </Field>
        </form.Field>
        <form.Field v-slot="{ field }" name="expires_at">
          <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
            <FieldLabel :for="field.name">{{ t('keys.expires') }}</FieldLabel>
            <Input
              :id="field.name"
              :model-value="field.state.value ? calendar(new Date(field.state.value)) : ''"
              type="date"
              :min="calendar(new Date(Date.now() + day))"
              :max="calendar(new Date(Date.now() + lifetime * day))"
              :aria-invalid="field.state.meta.errors.length > 0"
              @update:model-value="(value) => field.handleChange(value ? deadline(String(value)) : undefined)"
            />
            <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
            <FieldDescription v-else>{{ t('keys.lifetime', lifetime) }}</FieldDescription>
          </Field>
        </form.Field>
      </FieldGroup>
    </Modal>

    <Modal :open="secret !== null" :title="t('keys.secret')" :description="t('keys.secretNote')" @update:open="(value) => !value && (secret = null)">
      <FieldGroup v-if="secret" class="gap-4">
        <Snippet :label="t('keys.full')" :value="secret.secret" />
        <Snippet :label="t('keys.connect')" :value="header" />
      </FieldGroup>
    </Modal>

    <Confirm
      :open="pending !== null"
      :title="pending ? t(`keys.confirm.${pending.action}`, { name: pending.key.name }) : ''"
      :description="pending ? t(`keys.confirm.${pending.action}Note`) : ''"
      :action="pending?.action === 'rotate' ? t('keys.rotate') : t('keys.revoke')"
      :busy="rotate.isPending || revoke.isPending"
      @update:open="pending = null"
      @confirm="confirm"
    />
  </Page>
</template>
