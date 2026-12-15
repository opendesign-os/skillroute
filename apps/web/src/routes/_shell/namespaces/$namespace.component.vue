<script setup lang="ts">
import type { Grant } from '@skillroute/models/ingest'
import { ArrowLeft, Plus, SearchX } from '@lucide/vue'
import { columnHelper, DataTable, Page, Panel, Picker } from '@skillroute/components'
import { useOptions } from '@skillroute/composables'
import { Assignment, Policy } from '@skillroute/models/ingest'
import { invalid, invalidate } from '@skillroute/queries'
import { useGetPolicy, useGrant, useListGrants, useRemoveGrant, useSetPolicy } from '@skillroute/queries/ingest'
import { Badge } from '@skillroute/shadcn/components/badge'
import { Button } from '@skillroute/shadcn/components/button'
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@skillroute/shadcn/components/field'
import { InputGroup, InputGroupAddon, InputGroupInput, InputGroupText } from '@skillroute/shadcn/components/input-group'
import { Spinner } from '@skillroute/shadcn/components/spinner'
import { ToggleGroup, ToggleGroupItem } from '@skillroute/shadcn/components/toggle-group'
import { Tooltip, TooltipContent, TooltipTrigger } from '@skillroute/shadcn/components/tooltip'
import { getRouteApi, Link } from '@tanstack/vue-router'
import { computed, h, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { Confirm, Modal, Notice } from '../../../components'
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
const changed = invalidate(['namespaces'], ['events'])

const roles = Assignment.shape.role.options.map((value) => ({ value, label: value }))
const modes = useOptions('mode', Policy.shape.review.options)
const kinds = computed(() => [
  { value: 'user' as const, label: t('namespaces.dialog.user') },
  { value: 'team' as const, label: t('namespaces.dialog.team') },
])
const scopes = { self: 'blue', ancestor: 'gray', descendant: 'orange' } as const
const scopeOf = (item: Grant) => (item.prefix === prefix.value ? 'self' : within(prefix.value, item.prefix) ? 'ancestor' : 'descendant')

const grant = reactive(useGrant({ mutation: { onSuccess: changed } }))
const revoke = reactive(useRemoveGrant({ mutation: { onSuccess: changed } }))
const configure = reactive(useSetPolicy({ mutation: { onSuccess: changed } }))

const adding = ref(false)
const form = ref<{ kind: 'user' | 'team'; name: string; role: Grant['role'] }>({ kind: 'user', name: '', role: 'read' })
const touched = ref(false)
const principal = computed(() => `${form.value.kind}:${form.value.name.trim()}`)
const problem = computed(() => {
  const name = form.value.name.trim()
  const server = invalid(grant.error)['path.principal'] ?? ''
  if (!touched.value) return server
  if (!name) return t('namespaces.dialog.required')
  const pattern = form.value.kind === 'user' ? /^[\w.-]+$/ : /^[\w.-]+(\/[\w.-]+)*$/
  if (!pattern.test(name)) return t(form.value.kind === 'user' ? 'namespaces.dialog.userFormat' : 'namespaces.dialog.teamFormat')
  if (grants.value.some((item) => item.principal === principal.value && item.prefix === prefix.value)) return t('namespaces.dialog.exists')
  return server
})

function start() {
  form.value = { kind: 'user', name: '', role: 'read' }
  touched.value = false
  grant.reset()
  adding.value = true
}

function add() {
  touched.value = true
  if (problem.value) return
  const { role } = form.value
  grant.mutate({ namespace: key.value, principal: encodeURIComponent(principal.value), data: { role } }, {
    onSuccess: () => {
      toast.success(t('namespaces.done.grant', { principal: principal.value, role }))
      adding.value = false
    },
  })
}

function change(item: Grant, role: Grant['role'] | undefined) {
  if (!role || role === item.role) return
  grant.mutate({ namespace: key.value, principal: encodeURIComponent(item.principal), data: { role } }, { onSuccess: () => toast.success(t('namespaces.done.change', { principal: item.principal, role })) })
}

const revoking = ref<Grant | null>(null)

function remove() {
  const item = revoking.value
  if (!item) return
  revoke.mutate({ namespace: key.value, principal: encodeURIComponent(item.principal) }, {
    onSuccess: () => {
      toast.success(t('namespaces.done.revoke', { principal: item.principal }))
      revoking.value = null
    },
  })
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

const changing = (item: Grant) => grant.isPending && grant.variables?.principal === encodeURIComponent(item.principal)

const column = columnHelper<Grant>()
const columns = column.columns([
  column.accessor('principal', { header: () => t('term.principal'), meta: { class: 'font-mono text-xs' } }),
  column.accessor('role', {
    header: () => t('term.role'),
    cell: ({ row }) =>
      scopeOf(row.original) !== 'self'
        ? h(Badge, { variant: 'gray' }, () => row.original.role)
        : h('span', { class: 'flex items-center gap-2' }, [
            h(Picker<Grant['role']>, {
              'modelValue': row.original.role,
              'options': roles,
              'label': t('term.role'),
              'size': 'sm',
              'disabled': changing(row.original),
              'onUpdate:modelValue': (role: Grant['role'] | undefined) => change(row.original, role),
            }),
            changing(row.original) ? h(Spinner, { class: 'text-muted-foreground' }) : null,
          ]),
  }),
  column.accessor('prefix', { header: () => t('term.prefix'), meta: { class: 'font-mono text-xs' } }),
  column.display({ id: 'scope', header: () => t('term.scope'), cell: ({ row }) => h(Badge, { variant: scopes[scopeOf(row.original)] }, () => t(`scope.${scopeOf(row.original)}`)) }),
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
</script>

<template>
  <Page v-if="!namespace" :title="prefix">
    <p v-if="!ready" class="py-10 text-center text-muted-foreground">
      {{ t('ui.loading') }}
    </p>
    <Notice v-else :icon="SearchX" :title="t('namespaces.missing')" :detail="t('namespaces.missingDetail')">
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
        <DataTable :columns="columns" :data="grants">
          <template #empty>
            {{ listed.isLoading.value || listed.isError.value ? empty(listed) : t('namespaces.empty') }}
          </template>
        </DataTable>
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
      @submit="add"
    >
      <FieldGroup>
        <Field>
          <FieldLabel>{{ t('namespaces.dialog.kind') }}</FieldLabel>
          <ToggleGroup type="single" variant="segment" :spacing="1" :model-value="form.kind" :aria-label="t('namespaces.dialog.kind')" @update:model-value="(value) => value && (form.kind = value as typeof form.kind)">
            <ToggleGroupItem v-for="option in kinds" :key="option.value" :value="option.value">
              {{ option.label }}
            </ToggleGroupItem>
          </ToggleGroup>
        </Field>
        <Field :data-invalid="!!problem || undefined">
          <FieldLabel for="principal">
            {{ t('term.principal') }}
          </FieldLabel>
          <InputGroup class="shadow-none">
            <InputGroupAddon>
              <InputGroupText class="font-mono text-xs">
                {{ form.kind }}:
              </InputGroupText>
            </InputGroupAddon>
            <InputGroupInput id="principal" v-model="form.name" class="pl-0.5 font-mono" :placeholder="t('namespaces.dialog.name')" :aria-invalid="!!problem" />
          </InputGroup>
          <FieldError v-if="problem" :errors="[problem]" />
          <FieldDescription v-else>
            {{ t('namespaces.dialog.scope', { prefix: namespace.prefix }) }}
          </FieldDescription>
        </Field>
        <Field>
          <FieldLabel>{{ t('term.role') }}</FieldLabel>
          <ToggleGroup type="single" variant="segment" :spacing="1" :model-value="form.role" :aria-label="t('term.role')" @update:model-value="(value) => value && (form.role = value as typeof form.role)">
            <ToggleGroupItem v-for="option in roles" :key="option.value" :value="option.value">
              {{ option.label }}
            </ToggleGroupItem>
          </ToggleGroup>
          <FieldDescription>{{ t(`namespaces.roles.${form.role}`) }}</FieldDescription>
        </Field>
      </FieldGroup>
    </Modal>

    <Confirm
      :open="revoking !== null"
      :title="revoking ? t('namespaces.confirm', { principal: revoking.principal, prefix: revoking.prefix, role: revoking.role }) : ''"
      :detail="t('namespaces.confirmDetail')"
      :action="t('namespaces.remove')"
      :busy="revoke.isPending"
      @update:open="revoking = null"
      @confirm="remove"
    />
  </Page>
</template>
