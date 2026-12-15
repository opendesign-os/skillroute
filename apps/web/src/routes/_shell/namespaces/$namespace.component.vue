<script setup lang="ts">
import type { Grant } from '@skillroute/models/ingest'
import { ArrowLeft, Plus, SearchX } from '@lucide/vue'
import { columnHelper, DataTable, Enum, Notice, Page, Panel, Picker, useDataTable } from '@skillroute/components'
import { useOptions } from '@skillroute/composables'
import { Assignment, Policy } from '@skillroute/models/ingest'
import { violations } from '@skillroute/queries'
import { useGetPolicy, useGrant, useListGrants, useRemoveGrant, useSetPolicy } from '@skillroute/queries/ingest'
import { Badge } from '@skillroute/shadcn/components/badge'
import { Button } from '@skillroute/shadcn/components/button'
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@skillroute/shadcn/components/field'
import { InputGroup, InputGroupAddon, InputGroupInput, InputGroupText } from '@skillroute/shadcn/components/input-group'
import { Spinner } from '@skillroute/shadcn/components/spinner'
import { ToggleGroup, ToggleGroupItem } from '@skillroute/shadcn/components/toggle-group'
import { Tooltip, TooltipContent, TooltipTrigger } from '@skillroute/shadcn/components/tooltip'
import { useForm } from '@tanstack/vue-form'
import { getRouteApi, Link } from '@tanstack/vue-router'
import { computed, h, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { Confirm, Modal } from '../../../components'
import { useEmpty, useViewer } from '../../../composables'
import { within } from '../../../utils'

const params = getRouteApi('/_shell/namespaces/$namespace').useParams()

const { t } = useI18n()

const empty = useEmpty()
const { owned, ready } = useViewer()
const prefix = computed(() => params.value.namespace)
const key = computed(() => encodeURIComponent(prefix.value))
const namespace = computed(() => owned.value.find((item) => item.prefix === prefix.value && item.role === 'admin'))
const listed = useListGrants(key, { query: { enabled: () => Boolean(namespace.value) } })
const effective = useGetPolicy(key, { query: { enabled: () => Boolean(namespace.value) } })
const grants = computed(() => listed.data.value?.grants ?? [])
const policy = computed(() => effective.data.value ?? { prefix: prefix.value, review: namespace.value?.review ?? 'manual' })
const invalidates = [['namespaces'], ['events']]

const roles = useOptions('role', Assignment.shape.role.options)
const modes = useOptions('mode', Policy.shape.review.options)
const kinds = computed(() => [
  { value: 'user' as const, label: t('namespaces.dialog.user') },
  { value: 'team' as const, label: t('namespaces.dialog.team') },
])
const scopeOf = (item: Grant) => (item.prefix === prefix.value ? 'self' : within(prefix.value, item.prefix) ? 'ancestor' : 'descendant')
const granted = (message: string) => (_grant: unknown, variables: { principal: string; data: Assignment }) => ({ key: message, params: { principal: decodeURIComponent(variables.principal), role: t(`role.${variables.data.role}`) } })

const grant = reactive(useGrant({ mutation: { meta: { invalidates, success: granted('namespaces.done.grant') } } }))
const reassign = reactive(useGrant({ mutation: { meta: { invalidates, success: granted('namespaces.done.change') } } }))
const revoke = reactive(useRemoveGrant({
  mutation: {
    meta: {
      invalidates,
      success: (_result: unknown, variables: { principal: string }) => ({ key: 'namespaces.done.revoke', params: { principal: decodeURIComponent(variables.principal) } }),
    },
  },
}))
const configure = reactive(useSetPolicy({ mutation: { meta: { invalidates } } }))

const adding = ref(false)
const form = useForm({
  defaultValues: { kind: 'user', name: '', role: 'read' } as Assignment & { kind: 'user' | 'team'; name: string },
  onSubmit: ({ value }) =>
    grant.mutate({ namespace: key.value, principal: encodeURIComponent(`${value.kind}:${value.name.trim()}`), data: { role: value.role } }, {
      onSuccess: () => (adding.value = false),
      onError: (error) => {
        const { principal, ...fields } = violations(error)
        form.setErrorMap({ onSubmit: { fields: { ...fields, name: principal } } })
      },
    }),
})
const kind = form.useStore((state) => state.values.kind)

function check({ value }: { value: string }) {
  const name = value.trim()
  if (!name) return t('namespaces.dialog.required')
  const pattern = kind.value === 'user' ? /^[\w.-]+$/ : /^[\w.-]+(\/[\w.-]+)*$/
  if (!pattern.test(name)) return t(kind.value === 'user' ? 'namespaces.dialog.userFormat' : 'namespaces.dialog.teamFormat')
  if (grants.value.some((item) => item.principal === `${kind.value}:${name}` && item.prefix === prefix.value)) return t('namespaces.dialog.exists')
  return undefined
}

function start() {
  form.reset()
  grant.reset()
  adding.value = true
}

function change(item: Grant, role: Grant['role'] | undefined) {
  if (!role || role === item.role) return
  reassign.mutate({ namespace: key.value, principal: encodeURIComponent(item.principal), data: { role } })
}

const revoking = ref<Grant | null>(null)

function remove() {
  const item = revoking.value
  if (item) revoke.mutate({ namespace: key.value, principal: encodeURIComponent(item.principal) }, { onSuccess: () => (revoking.value = null) })
}

function choose(review: Policy['review']) {
  const previous = policy.value
  if (previous.prefix === prefix.value && previous.review === review) return
  configure.mutate({ namespace: key.value, data: { prefix: prefix.value, review } }, {
    onSuccess: () =>
      toast.success(t('namespaces.done.policy', { mode: t(`mode.${review}`) }), {
        action: previous.prefix === prefix.value ? { label: t('ui.undo'), onClick: () => configure.mutate({ namespace: key.value, data: { prefix: prefix.value, review: previous.review } }) } : undefined,
      }),
  })
}

const changing = (item: Grant) => reassign.isPending && reassign.variables?.principal === encodeURIComponent(item.principal)

const column = columnHelper<Grant>()
const columns = column.columns([
  column.accessor('principal', { header: () => t('term.principal'), meta: { class: 'font-mono text-xs' } }),
  column.accessor('role', {
    header: () => t('term.role'),
    cell: ({ row }) =>
      scopeOf(row.original) !== 'self'
        ? h(Enum, { kind: 'role', value: row.original.role })
        : h('span', { class: 'flex items-center gap-2' }, [
            h(Picker<Grant['role']>, {
              'modelValue': row.original.role,
              'options': roles.value,
              'label': t('term.role'),
              'size': 'sm',
              'disabled': changing(row.original),
              'onUpdate:modelValue': (role: Grant['role'] | undefined) => change(row.original, role),
            }),
            changing(row.original) ? h(Spinner, { class: 'text-muted-foreground' }) : null,
          ]),
  }),
  column.accessor('prefix', { header: () => t('term.prefix'), meta: { class: 'font-mono text-xs' } }),
  column.display({ id: 'scope', header: () => t('term.scope'), cell: ({ row }) => h(Enum, { kind: 'scope', value: scopeOf(row.original) }) }),
  column.display({
    id: 'revoke',
    cell: ({ row }) =>
      scopeOf(row.original) === 'self'
        ? h(Button, { variant: 'ghost', size: 'xs', class: 'text-bad hover:text-bad', onClick: () => (revoking.value = row.original) }, () => t('namespaces.remove'))
        : h(Tooltip, null, {
            default: () => [
              h(TooltipTrigger, { asChild: true }, () => h('span', { tabindex: 0 }, h(Button, { variant: 'ghost', size: 'xs', disabled: true }, () => t('namespaces.remove')))),
              h(TooltipContent, () => t(scopeOf(row.original) === 'ancestor' ? 'namespaces.inherited' : 'namespaces.below')),
            ],
          }),
  }),
])

const table = useDataTable({ columns, data: grants })
</script>

<template>
  <Page v-if="!namespace" :title="prefix">
    <p v-if="!ready" class="py-10 text-center text-muted-foreground">
      {{ t('ui.loading') }}
    </p>
    <Notice v-else :icon="SearchX" :title="t('namespaces.missing')" :description="t('namespaces.missingDetail')">
      <Button variant="outline" size="sm" as-child>
        <Link to="/namespaces">
          {{ t('namespaces.back') }}
        </Link>
      </Button>
    </Notice>
  </Page>
  <Page v-else :title="namespace.prefix" :description="t('namespaces.summary', { skills: namespace.skills, grants: namespace.grants })">
    <template #actions>
      <Button variant="ghost" size="sm" class="font-normal" as-child>
        <Link to="/namespaces">
          <ArrowLeft />
          {{ t('namespaces.back') }}
        </Link>
      </Button>
      <Button size="sm" @click="start">
        <Plus />
        {{ t('namespaces.add') }}
      </Button>
    </template>

    <div class="grid items-start gap-4 xl:grid-cols-[1.55fr_1fr]">
      <Panel :title="t('namespaces.grants')" :description="t('namespaces.inherited')" flush>
        <DataTable :table="table" :message="listed.isLoading.value || listed.isError.value ? empty(listed) : t('namespaces.empty')" />
      </Panel>
      <Panel :title="t('namespaces.policy')">
        <template #actions>
          <Badge variant="gray">{{ policy.prefix ? t('namespaces.effective', { prefix: policy.prefix }) : t('namespaces.fallback') }}</Badge>
        </template>
        <div class="flex items-center gap-2">
          <ToggleGroup type="single" variant="segment" :spacing="1" :model-value="policy.review" :aria-label="t('namespaces.policy')" @update:model-value="(value) => value && choose(value as Policy['review'])">
            <ToggleGroupItem v-for="option in modes" :key="option.value" :value="option.value">
              {{ option.label }}
            </ToggleGroupItem>
          </ToggleGroup>
          <Spinner v-if="configure.isPending" class="text-muted-foreground" />
        </div>
        <p class="text-muted-foreground">
          {{ t('namespaces.policyNote') }}
        </p>
        <p v-if="policy.prefix !== namespace.prefix" class="text-xs text-muted-foreground">
          {{ policy.prefix ? t('namespaces.override', { prefix: policy.prefix }) : t('namespaces.defaulted') }}
        </p>
        <p class="text-xs text-muted-foreground">
          {{ t('namespaces.note') }}
        </p>
      </Panel>
    </div>

    <Modal
      v-model:open="adding"
      :title="t('namespaces.dialog.title')"
      :description="t('namespaces.dialog.description')"
      :action="t('namespaces.dialog.submit')"
      :busy="grant.isPending"
      @submit="form.handleSubmit()"
    >
      <FieldGroup>
        <form.Field v-slot="{ field }" name="kind">
          <Field>
            <FieldLabel>{{ t('namespaces.dialog.kind') }}</FieldLabel>
            <ToggleGroup type="single" variant="segment" :spacing="1" :model-value="field.state.value" :aria-label="t('namespaces.dialog.kind')" @update:model-value="(value) => value && field.handleChange(value as typeof kind)">
              <ToggleGroupItem v-for="option in kinds" :key="option.value" :value="option.value">
                {{ option.label }}
              </ToggleGroupItem>
            </ToggleGroup>
          </Field>
        </form.Field>
        <form.Field v-slot="{ field }" name="name" :validators="{ onSubmit: check }">
          <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
            <FieldLabel :for="field.name">
              {{ t('term.principal') }}
            </FieldLabel>
            <InputGroup class="shadow-none">
              <InputGroupAddon>
                <InputGroupText class="font-mono text-xs">
                  {{ kind }}:
                </InputGroupText>
              </InputGroupAddon>
              <InputGroupInput :id="field.name" :model-value="field.state.value" class="pl-0.5 font-mono" :placeholder="t('namespaces.dialog.name')" :aria-invalid="field.state.meta.errors.length > 0" @update:model-value="(value: string | number) => field.handleChange(String(value))" @blur="field.handleBlur" />
            </InputGroup>
            <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
            <FieldDescription v-else>
              {{ t('namespaces.dialog.scope', { prefix: namespace.prefix }) }}
            </FieldDescription>
          </Field>
        </form.Field>
        <form.Field v-slot="{ field }" name="role" :validators="{ onSubmit: Assignment.shape.role }">
          <Field>
            <FieldLabel>{{ t('term.role') }}</FieldLabel>
            <ToggleGroup type="single" variant="segment" :spacing="1" :model-value="field.state.value" :aria-label="t('term.role')" @update:model-value="(value) => value && field.handleChange(value as Grant['role'])">
              <ToggleGroupItem v-for="option in roles" :key="option.value" :value="option.value">
                {{ option.label }}
              </ToggleGroupItem>
            </ToggleGroup>
            <FieldDescription>{{ t(`namespaces.roles.${field.state.value}`) }}</FieldDescription>
          </Field>
        </form.Field>
      </FieldGroup>
    </Modal>

    <Confirm
      :open="revoking !== null"
      :title="revoking ? t('namespaces.confirm', { principal: revoking.principal, prefix: revoking.prefix, role: t(`role.${revoking.role}`) }) : ''"
      :description="t('namespaces.confirmDetail')"
      :action="t('namespaces.remove')"
      :busy="revoke.isPending"
      @update:open="revoking = null"
      @confirm="remove"
    />
  </Page>
</template>
