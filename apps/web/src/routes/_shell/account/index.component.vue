<script setup lang="ts">
import { ExternalLink, KeyRound, Plus, RotateCw, Trash2 } from '@lucide/vue'
import { columnHelper, DataTable, Notice, Page, Panel, Picker, useDataTable } from '@skillroute/components'
import * as models from '@skillroute/models'
import { ingest, violations } from '@skillroute/queries'
import { Badge, Button, Field, FieldDescription, FieldError, FieldGroup, FieldLabel, Input, Item, ItemContent, ItemDescription, ItemGroup, ItemTitle } from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { computed, h, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Confirm, Modal, Problem, Secret } from '../../../components'
import { useMe, useRoles } from '../../../composables'
import { cut } from '../../../utils'

type Key = models.ingest.Key

const { t, d } = useI18n()
const { me, tenant, member, impersonating } = useMe()
const { options: roles } = useRoles(tenant)

const account = computed(() => me.value?.account)
const keys = ingest.useListKeys(computed(() => ({ member_id: member.value?.id ?? '' })), { query: { enabled: computed(() => Boolean(member.value)) } })
const mine = computed(() => (keys.data.value?.keys ?? []).filter((key) => key.type === 'user'))

const drafting = ref(false)
const secret = ref<models.ingest.KeySecret | null>(null)
const pending = ref<{ key: Key; action: 'rotate' | 'revoke' } | null>(null)

const invalidates = [['keys'], ['bindings']]
const create = reactive(ingest.useCreateKey({ mutation: { meta: { invalidates, success: (created: models.ingest.KeySecret) => ({ key: 'account.created', params: { name: created.name } }) } } }))
const rotate = reactive(ingest.useRotateKey({ mutation: { meta: { invalidates, success: (rotated: models.ingest.KeySecret) => ({ key: 'account.rotated', params: { name: rotated.name } }) } } }))
const revoke = reactive(ingest.useRevokeKey({ mutation: { meta: { invalidates, success: (revoked: Key) => ({ key: 'account.removed', params: { name: revoked.name } }) } } }))

const blank = (): models.ingest.CreateKeyBody => ({
  type: 'user',
  name: '',
  grants: [{ role_type: 'preset', role_id: 'reader', scope_type: 'node', scope_id: tenant.value ? String(tenant.value.id) : '' }],
})
const required = ({ value }: { value: string | undefined }) => (value?.trim() ? undefined : t('ui.required'))

const form = useForm({
  defaultValues: blank(),
  validators: { onSubmit: models.ingest.CreateKeyBody },
  onSubmit: ({ value }) =>
    create.mutate({ data: { ...value, name: value.name.trim() } }, {
      onSuccess: (created) => {
        drafting.value = false
        secret.value = created
      },
      onError: (error) => form.setErrorMap({ onSubmit: { fields: violations(error) } }),
    }),
})
const ready = form.useSelector((state) => state.canSubmit)
const grant = form.useSelector((state) => state.values.grants?.[0])

function open() {
  form.reset(blank())
  create.reset()
  drafting.value = true
}

function choose(value: string, change: (id: string) => void) {
  const [type, id] = cut(value)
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
  column.accessor('name', { header: () => t('account.key'), cell: ({ getValue }) => h('span', { class: 'font-medium' }, getValue()) }),
  column.accessor('suffix', { header: () => t('account.suffix'), cell: ({ getValue }) => h('code', { class: 'text-xs' }, `…${getValue()}`), enableSorting: false }),
  column.accessor('expires_at', { header: () => t('account.expires'), cell: ({ getValue }) => d(new Date(getValue()), 'date'), meta: { muted: true } }),
  column.accessor('used_at', { header: () => t('account.used'), cell: ({ getValue }) => { const used = getValue(); return used ? d(new Date(used), 'time') : t('account.never') }, meta: { muted: true } }),
  column.display({
    id: 'actions',
    cell: ({ row }) =>
      row.original.revoked_at
        ? h('span', { class: 'flex justify-end' }, [h(Badge, { variant: 'secondary' }, () => t('account.revoked'))])
        : h('span', { class: 'flex justify-end gap-1' }, [
            h(Button, { variant: 'ghost', size: 'icon-xs', disabled: impersonating.value, 'aria-label': t('account.rotate'), title: t('account.rotate'), onClick: () => (pending.value = { key: row.original, action: 'rotate' }) }, () => h(RotateCw)),
            h(Button, { variant: 'ghost', size: 'icon-xs', class: 'text-bad hover:text-bad', disabled: impersonating.value, 'aria-label': t('account.revoke'), title: t('account.revoke'), onClick: () => (pending.value = { key: row.original, action: 'revoke' }) }, () => h(Trash2)),
          ]),
  }),
])
const table = useDataTable({ columns, data: mine })
</script>

<template>
  <Page :title="t('shell.pages.account')">
    <Panel :title="t('account.profile')" :description="t('account.profileNote')">
      <ItemGroup class="-mx-2 gap-0.5 pb-3">
        <Item size="sm" class="px-2">
          <ItemContent><ItemDescription>{{ t('account.name') }}</ItemDescription><ItemTitle>{{ account?.name || '—' }}</ItemTitle></ItemContent>
        </Item>
        <Item size="sm" class="px-2">
          <ItemContent><ItemDescription>{{ t('account.email') }}</ItemDescription><ItemTitle>{{ account?.email || '—' }}</ItemTitle></ItemContent>
        </Item>
        <Item size="sm" class="px-2">
          <ItemContent><ItemDescription>{{ t('account.username') }}</ItemDescription><ItemTitle>{{ account?.username || '—' }}</ItemTitle></ItemContent>
        </Item>
      </ItemGroup>
    </Panel>

    <Panel :title="t('account.security')" :description="t('account.securityNote')">
      <div class="pb-4">
        <Button as="a" href="/auth/account" variant="outline">
          <ExternalLink />
          {{ t('account.open') }}
        </Button>
      </div>
    </Panel>

    <Panel :title="t('account.keys')" :description="impersonating ? t('account.impersonating') : t('account.keysNote')" flush>
      <template #actions>
        <Button size="sm" :disabled="impersonating || !tenant" @click="open">
          <Plus />
          {{ t('account.create') }}
        </Button>
      </template>
      <DataTable :table="table" :loading="keys.isPending.value">
        <template #empty>
          <Problem v-if="keys.isError.value" :error="keys.error.value" @retry="keys.refetch()" />
          <Notice v-else :icon="KeyRound" :title="t('account.empty')" :description="t('account.emptyNote')" />
        </template>
      </DataTable>
    </Panel>

    <Modal v-model:open="drafting" :title="t('account.create')" :description="t('account.keysNote')" :action="t('account.create')" :busy="create.isPending" :disabled="!ready" @submit="form.handleSubmit()">
      <FieldGroup>
        <form.Field v-slot="{ field }" name="name" :validators="{ onSubmit: required }">
          <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
            <FieldLabel :for="field.name">{{ t('account.key') }}</FieldLabel>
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
            <FieldLabel :for="field.name">{{ t('account.role') }}</FieldLabel>
            <Picker
              :id="field.name"
              :model-value="field.state.value ? `${grant?.role_type}:${field.state.value}` : ''"
              :options="roles"
              :label="t('account.role')"
              class="w-full"
              @update:model-value="(value) => choose(value, field.handleChange)"
            />
            <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
            <FieldDescription v-else>{{ t('account.roleNote') }}</FieldDescription>
          </Field>
        </form.Field>
      </FieldGroup>
    </Modal>

    <Secret v-model="secret" />

    <Confirm
      :open="pending !== null"
      :title="pending ? t(`account.confirm.${pending.action}`, { name: pending.key.name }) : ''"
      :description="pending ? t(`account.confirm.${pending.action}Note`) : ''"
      :action="pending?.action === 'rotate' ? t('account.rotate') : t('account.revoke')"
      :busy="rotate.isPending || revoke.isPending"
      @update:open="pending = null"
      @confirm="confirm"
    />
  </Page>
</template>
