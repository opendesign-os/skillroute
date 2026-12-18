<script setup lang="ts">
import { Archive, ArchiveRestore, Pencil, Plus, ShieldOff, Trash2, UserRoundCheck } from '@lucide/vue'
import { columnHelper, DataTable, Enum, Notice, Page, Panel, Person, Picker, useDataTable } from '@skillroute/components'
import { useLabel } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { ingest, violations } from '@skillroute/queries'
import { Badge, Button, Field, FieldDescription, FieldError, FieldGroup, FieldLabel, Input } from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { getRouteApi, useNavigate } from '@tanstack/vue-router'
import { computed, h, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { z } from 'zod'
import { Confirm, Entity, Expiry, Modal, Problem } from '../../../components'
import { useBindingText, useDirectory, useMe } from '../../../composables'

type Binding = models.ingest.Binding
type Effect = Binding['effect']

type Grant = z.input<typeof Grant>

const { t, d } = useI18n()

const required = { error: () => t('ui.required') }
const Naming = models.ingest.UpdateNodeBody.pick({ name: true, slug: true }).extend({
  name: z.string().trim().min(models.ingest.updateNodeBodyNameMin, required).max(models.ingest.updateNodeBodyNameMax),
  slug: z.string().trim().min(models.ingest.updateNodeBodySlugMin, { ...required, abort: true }).max(models.ingest.updateNodeBodySlugMax).regex(models.ingest.updateNodeBodySlugRegExp, { error: () => t('namespaces.slugNote') }),
})
const Grant = models.ingest.CreateBindingBody.pick({ effect: true, principal_type: true }).extend({
  principal_id: z.string().min(models.ingest.createBindingBodyPrincipalIdMin, required),
  role: z.string().min(models.ingest.createBindingBodyRoleIdMin, required),
  expires: z.string(),
})
const display = useLabel()
const navigate = useNavigate()
const { covers } = useMe()
const { members, groups, person } = useDirectory()
const params = getRouteApi('/_shell/namespaces/$namespace').useParams()

const address = computed(() => params.value.namespace)
const key = computed(() => encodeURIComponent(address.value))
const nodes = ingest.useListNodes()
const node = computed(() => nodes.data.value?.nodes.find((item) => item.address === address.value))
const parent = computed(() => {
  const found = node.value
  if (!found) return undefined
  const above = found.path.split('.').slice(0, -1).join('.')
  return nodes.data.value?.nodes.find((item) => item.path === above)
})
const writable = computed(() => covers('iam.nodes.write', address.value))
const granting = computed(() => covers('iam.bindings.write', address.value))
const configurable = computed(() => covers('iam.settings.write', address.value))

const enabled = computed(() => Boolean(node.value))
const bindings = ingest.useListBindings(computed(() => ({ scope_type: 'node', scope_id: String(node.value?.id ?? 0), inherited: true })), { query: { enabled } })
const allows = computed(() => (bindings.data.value?.bindings ?? []).filter((item) => item.effect === 'allow'))
const denies = computed(() => (bindings.data.value?.bindings ?? []).filter((item) => item.effect === 'deny'))
const settings = ingest.useListSettings(key, { query: { enabled } })
const review = computed(() => settings.data.value?.settings.find((item) => item.name === 'skills.review'))
const own = computed(() => review.value?.node_id === node.value?.id)
const registry = ingest.useGetRegistry()
const roles = ingest.useListRoles()

const text = useBindingText()
const role = text.role
const principal = (binding: Binding) => text.principal(binding.principal_type, binding.principal_id)
const expiry = text.expiry

const refresh = () => bindings.refetch()
const update = reactive(ingest.useUpdateNode())
const destroy = reactive(ingest.useDeleteNode())
const create = reactive(ingest.useCreateBinding())
const revoke = reactive(ingest.useDeleteBinding())
const put = reactive(ingest.usePutSetting())
const reset = reactive(ingest.useDeleteSetting())

const renaming = ref(false)
const removing = ref(false)
const granted = ref(false)

const naming = useForm({
  defaultValues: { name: '', slug: '' } as z.input<typeof Naming>,
  validators: { onSubmit: Naming },
  onSubmit: ({ value }) =>
    update.mutate({ node: key.value, data: { name: value.name.trim(), slug: value.slug.trim() } }, {
      onSuccess: (changed: models.ingest.Node) => {
        renaming.value = false
        toast.success(t('namespaces.renamed', { name: changed.address }))
        nodes.refetch()
        if (changed.address !== address.value) navigate({ to: '/namespaces/$namespace', params: { namespace: changed.address } })
      },
      onError: (error) => naming.setErrorMap({ onSubmit: { fields: violations(error) } }),
    }),
})
const named = naming.useSelector((state) => state.canSubmit)

function rename() {
  const found = node.value
  if (!found) return
  naming.reset({ name: found.name, slug: found.slug })
  update.reset()
  renaming.value = true
}

function archive() {
  const found = node.value
  if (!found) return
  update.mutate({ node: key.value, data: { status: found.status === 'archived' ? 'active' : 'archived' } }, { onSuccess: () => nodes.refetch() })
}

function remove() {
  destroy.mutate({ node: key.value }, {
    onSuccess: () => {
      removing.value = false
      toast.success(t('namespaces.removed', { name: address.value }))
      navigate({ to: '/namespaces' })
    },
  })
}

const renamed: Record<string, keyof Grant> = { role_type: 'role', role_id: 'role', expires_at: 'expires' }

const grant = useForm({
  defaultValues: { effect: 'allow', principal_type: 'member', principal_id: '', role: 'preset:reader', expires: '' } as Grant,
  validators: { onSubmit: Grant },
  onSubmit: ({ value }) => {
    const found = node.value
    if (!found) return
    const [kind, id] = value.role.split(':') as [models.ingest.BindingDraft['role_type'], string]
    create.mutate(
      {
        data: {
          principal_type: value.principal_type,
          principal_id: value.principal_id,
          role_type: kind,
          role_id: id,
          scope_type: 'node',
          scope_id: String(found.id),
          effect: value.effect,
          exceptions: [],
          ...(value.expires ? { expires_at: new Date(`${value.expires}T23:59:59`).toISOString() } : {}),
        },
      },
      {
        onSuccess: (created: Binding) => {
          granted.value = false
          toast.success(t('namespaces.granted', { role: role(created), principal: principal(created) }))
          refresh()
        },
        onError: (error) => grant.setErrorMap({ onSubmit: { fields: Object.fromEntries(Object.entries(violations(error)).map(([name, message]) => [renamed[name] ?? name, message])) } }),
      },
    )
  },
})
const effect = grant.useSelector((state) => state.values.effect)
const kind = grant.useSelector((state) => state.values.principal_type)
const ready = grant.useSelector((state) => state.canSubmit)

function open(value: Effect) {
  grant.reset({ effect: value, principal_type: 'member', principal_id: '', role: 'preset:reader', expires: '' })
  create.reset()
  granted.value = true
}

function drop(binding: Binding) {
  revoke.mutate({ binding: binding.id }, {
    onSuccess: () => {
      toast.success(t('namespaces.revoked'))
      refresh()
    },
  })
}

function decide(value: string) {
  put.mutate({ node: key.value, name: 'skills.review', data: { value } }, { onSuccess: () => settings.refetch() })
}

function inherit() {
  reset.mutate({ node: key.value, name: 'skills.review' }, { onSuccess: () => settings.refetch() })
}

const kinds = computed(() => [
  { value: 'member' as const, label: t('namespaces.member') },
  { value: 'group' as const, label: t('namespaces.group') },
])
const principals = computed(() =>
  kind.value === 'member'
    ? (members.data.value ?? []).filter((item) => item.status === 'active').map((item) => ({ value: item.id, label: item.account?.name ? `${item.account.name} · ${item.email}` : item.email }))
    : (groups.data.value?.groups ?? []).map((item) => ({ value: String(item.id), label: item.name })),
)
const choices = computed(() => [
  ...(registry.data.value?.roles ?? []).map((item) => ({ value: `preset:${item.slug}`, label: display('role', item.slug) })),
  ...(roles.data.value?.roles ?? []).map((item) => ({ value: `role:${item.id}`, label: item.name })),
])

const column = columnHelper<Binding>()
const columns = column.columns([
  column.accessor('principal_id', {
    header: () => t('namespaces.principal'),
    cell: ({ row }) =>
      row.original.principal_type === 'member'
        ? h(Person, { name: principal(row.original), detail: person(row.original.principal_id)?.email, class: 'max-w-64' })
        : h(Entity, { name: principal(row.original), detail: display('principal', row.original.principal_type), class: 'max-w-64' }),
    enableSorting: false,
  }),
  column.accessor('role_id', { header: () => t('namespaces.role'), cell: ({ row }) => h('span', { class: 'font-medium' }, role(row.original)), enableSorting: false }),
  column.accessor('expires_at', {
    header: () => t('namespaces.expires'),
    cell: ({ row }) => (row.original.expires_at ? h(Expiry, { start: row.original.created_at, end: row.original.expires_at, label: expiry(row.original), title: d(new Date(row.original.expires_at), 'date') }) : expiry(row.original)),
    meta: { muted: true },
  }),
  column.display({
    id: 'actions',
    cell: ({ row }) =>
      row.original.inherited
        ? h('span', { class: 'flex justify-end' }, [h(Badge, { variant: 'secondary' }, () => t('namespaces.inherited'))])
        : h('span', { class: 'flex justify-end' }, [h(Button, { variant: 'ghost', size: 'icon-xs', class: 'text-bad hover:text-bad', disabled: !granting.value || revoke.isPending, 'aria-label': t('namespaces.revoke'), title: t('namespaces.revoke'), onClick: () => drop(row.original) }, () => h(Trash2))]),
  }),
])
const allowed = useDataTable({ columns, data: allows })
const denied = useDataTable({ columns, data: denies })
const modes = computed(() => (['manual', 'auto'] as const).map((value) => ({ value, label: display('mode', value) })))
</script>

<template>
  <Problem v-if="nodes.isError.value" :error="nodes.error.value" @retry="nodes.refetch()" />
  <Page v-else :title="node?.name ?? address" :description="address">
    <template #badges>
      <Badge v-if="node" variant="outline">{{ display('node', node.type) }}</Badge>
      <Badge v-if="node?.status === 'archived'" variant="secondary">{{ t('namespaces.archive') }}</Badge>
    </template>
    <template v-if="node && writable" #actions>
      <Button variant="outline" size="sm" @click="rename"><Pencil />{{ t('namespaces.rename') }}</Button>
      <Button variant="outline" size="sm" :disabled="update.isPending" @click="archive">
        <component :is="node.status === 'archived' ? ArchiveRestore : Archive" />
        {{ node.status === 'archived' ? t('namespaces.restore') : t('namespaces.archive') }}
      </Button>
      <Button variant="outline" size="sm" class="text-bad" @click="removing = true"><Trash2 />{{ t('namespaces.remove') }}</Button>
    </template>

    <Panel :title="t('namespaces.review')" :description="t('namespaces.reviewNote')">
      <div class="flex flex-wrap items-center gap-3 pb-4">
        <Picker v-if="review" :model-value="String(review.value)" :options="modes" :label="t('namespaces.review')" class="w-40" :disabled="!configurable || put.isPending" @update:model-value="decide" />
        <span v-if="review && !own" class="text-xs text-muted-foreground">
          {{ t('namespaces.inheritedFrom', { node: nodes.data.value?.nodes.find((item) => item.id === review?.node_id)?.address ?? '—' }) }}
        </span>
        <Button v-if="own && parent" variant="ghost" size="sm" :disabled="!configurable || reset.isPending" @click="inherit">{{ t('namespaces.reset') }}</Button>
        <Enum v-if="review" kind="mode" :value="String(review.value)" dot />
      </div>
    </Panel>

    <Panel :title="t('namespaces.grants')" :description="t('namespaces.grantsNote')" flush>
      <template #badges>
        <Badge v-if="allows.length" variant="count">{{ t('namespaces.bindings.allow', { n: allows.length }, allows.length) }}</Badge>
      </template>
      <template v-if="granting" #actions>
        <Button size="sm" @click="open('allow')"><Plus />{{ t('namespaces.grant') }}</Button>
      </template>
      <DataTable :table="allowed" :loading="bindings.isPending.value">
        <template #empty>
          <Problem v-if="bindings.isError.value" :error="bindings.error.value" @retry="refresh()" />
          <Notice v-else :icon="UserRoundCheck" :description="t('namespaces.noGrants')" />
        </template>
      </DataTable>
    </Panel>

    <Panel :title="t('namespaces.denies')" :description="t('namespaces.deniesNote')" flush>
      <template #badges>
        <Badge v-if="denies.length" variant="count">{{ t('namespaces.bindings.deny', { n: denies.length }, denies.length) }}</Badge>
      </template>
      <template v-if="granting" #actions>
        <Button size="sm" variant="outline" @click="open('deny')"><Plus />{{ t('namespaces.deny') }}</Button>
      </template>
      <DataTable :table="denied" :loading="bindings.isPending.value">
        <template #empty>
          <Notice :icon="ShieldOff" :description="t('namespaces.noDenies')" />
        </template>
      </DataTable>
    </Panel>

    <Modal v-model:open="renaming" :title="t('namespaces.rename')" :description="t('namespaces.slugNote')" :action="t('ui.save')" :busy="update.isPending" :disabled="!named" @submit="naming.handleSubmit()">
      <FieldGroup>
        <naming.Field v-slot="{ field }" name="name">
          <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
            <FieldLabel :for="`rename-${field.name}`">
              {{ t('namespaces.name') }}
            </FieldLabel>
            <Input
              :id="`rename-${field.name}`"
              :model-value="field.state.value"
              maxlength="200"
              class="shadow-none"
              :aria-invalid="field.state.meta.errors.length > 0"
              @update:model-value="(value) => field.handleChange(String(value))"
              @blur="field.handleBlur"
            />
            <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
          </Field>
        </naming.Field>
        <naming.Field v-slot="{ field }" name="slug">
          <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
            <FieldLabel :for="`rename-${field.name}`">
              {{ t('namespaces.slug') }}
            </FieldLabel>
            <Input
              :id="`rename-${field.name}`"
              :model-value="field.state.value"
              maxlength="64"
              class="font-mono shadow-none"
              :aria-invalid="field.state.meta.errors.length > 0"
              @update:model-value="(value) => field.handleChange(String(value))"
              @blur="field.handleBlur"
            />
            <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
          </Field>
        </naming.Field>
      </FieldGroup>
    </Modal>

    <Modal
      v-model:open="granted"
      :title="effect === 'deny' ? t('namespaces.deny') : t('namespaces.grant')"
      :description="effect === 'deny' ? t('namespaces.deniesNote') : t('namespaces.grantsNote')"
      :action="t('ui.save')"
      :busy="create.isPending"
      :disabled="!ready"
      @submit="grant.handleSubmit()"
    >
      <FieldGroup>
        <Field>
          <FieldLabel for="grant-principal">
            {{ t('namespaces.principal') }}
          </FieldLabel>
          <div class="flex gap-2">
            <grant.Field v-slot="{ field }" name="principal_type">
              <Picker
                :model-value="field.state.value"
                :options="kinds"
                :label="t('namespaces.principal')"
                class="w-32"
                @update:model-value="(value) => {
                  field.handleChange(value)
                  grant.setFieldValue('principal_id', '')
                }"
              />
            </grant.Field>
            <grant.Field v-slot="{ field }" name="principal_id">
              <Picker id="grant-principal" :model-value="field.state.value" :options="principals" :label="t('namespaces.principal')" class="min-w-0 flex-1" @update:model-value="field.handleChange" />
            </grant.Field>
          </div>
          <grant.Subscribe v-slot="errors" :selector="(state) => [...(state.fieldMeta.principal_type?.errors ?? []), ...(state.fieldMeta.principal_id?.errors ?? [])]">
            <FieldError v-if="errors.length" :errors="errors" />
          </grant.Subscribe>
        </Field>
        <grant.Field v-slot="{ field }" name="role">
          <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
            <FieldLabel :for="`grant-${field.name}`">
              {{ t('namespaces.role') }}
            </FieldLabel>
            <Picker :id="`grant-${field.name}`" :model-value="field.state.value" :options="choices" :label="t('namespaces.role')" class="w-full" @update:model-value="field.handleChange" />
            <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
          </Field>
        </grant.Field>
        <grant.Field v-slot="{ field }" name="expires">
          <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
            <FieldLabel :for="`grant-${field.name}`">
              {{ t('namespaces.expires') }}
            </FieldLabel>
            <Input :id="`grant-${field.name}`" :model-value="field.state.value" type="date" class="shadow-none" @update:model-value="(value) => field.handleChange(String(value))" @blur="field.handleBlur" />
            <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
            <FieldDescription v-else>
              {{ t('namespaces.never') }}
            </FieldDescription>
          </Field>
        </grant.Field>
      </FieldGroup>
    </Modal>

    <Confirm
      :open="removing"
      :title="t('namespaces.removeConfirm', { name: address })"
      :description="t('namespaces.removeNote')"
      :action="t('namespaces.remove')"
      :busy="destroy.isPending"
      @update:open="removing = false"
      @confirm="remove"
    />
  </Page>
</template>
