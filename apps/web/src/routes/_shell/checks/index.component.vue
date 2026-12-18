<script setup lang="ts">
import { CircleCheck, CircleX, ScanSearch, UsersRound } from '@lucide/vue'
import { Badges, Enum, Notice, Page, Panel, Picker } from '@skillroute/components'
import { useLabel } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { ingest } from '@skillroute/queries'
import { Badge, Button, Field, FieldDescription, FieldError, FieldLabel, Item, ItemActions, ItemContent, ItemDescription, ItemGroup, ItemMedia, ItemSeparator, ItemTitle, Skeleton, Spinner, ToggleGroup, ToggleGroupItem } from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { useQuery } from '@tanstack/vue-query'
import { Link } from '@tanstack/vue-router'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Apply, Problem, Verdict } from '../../../components'
import { useBindingText, useDirectory, useMe, useSearchParams, useSkills } from '../../../composables'
import { short } from '../../../utils'

type Binding = models.ingest.Binding
type Query = Pick<models.ingest.CheckAccessBody, 'permission' | 'client'> & { subject: string; object: string; scopes?: string }

const { search, update } = useSearchParams('/_shell/checks/')
const { t } = useI18n()
const display = useLabel()
const { me, held } = useMe()
const { members } = useDirectory()
const text = useBindingText()
const registry = ingest.useGetRegistry({ query: { staleTime: Infinity } })
const nodes = ingest.useListNodes(undefined, { query: { staleTime: 5 * 60_000 } })
const keys = ingest.useListKeys(undefined, { query: { enabled: () => held('iam.keys.read') } })
const skills = useSkills()

const subjects = computed(() => [
  ...(members.data.value ?? []).map((member) => ({ value: `member:${member.id}`, label: member.account?.name || member.email, detail: member.email, group: t('checks.members') })),
  ...(keys.data.value?.keys ?? []).map((key) => ({ value: `key:${key.id}`, label: key.name, detail: `${display('level', key.type)} …${key.suffix}`, group: t('checks.keys') })),
])
const permissions = computed(() => (registry.data.value?.permissions ?? []).map((item) => ({ value: item.name, label: display('permission', item.name), group: display('roles.domains', item.name.split('.')[0] ?? item.name) })))
const objects = computed(() => [
  ...(nodes.data.value?.nodes ?? []).filter((node) => node.address !== '*').map((node) => ({ value: `node:${node.id}`, label: node.address, detail: node.name, group: t('checks.nodes') })),
  ...(skills.data.value ?? []).map((skill) => ({ value: `skill:${short(skill.uri)}`, label: short(skill.uri), group: t('checks.skills') })),
])
const clients = computed(() => [{ value: '', label: t('checks.console') }, ...(registry.data.value?.clients ?? []).map((client) => ({ value: client.id, label: display('client', client.id) }))])
const scopes = computed(() => (registry.data.value?.scopes ?? []).map((scope) => scope.name))
const picked = (value?: string) => (value ?? '').split(/[\s,]+/).filter(Boolean)

const cut = (value: string) => {
  const index = value.indexOf(':')
  return [value.slice(0, index), value.slice(index + 1)] as const
}

const check = computed<models.ingest.Check | undefined>(() => {
  const { subject, permission, object, scopes, client } = search.value
  if (!subject || !permission || !object || !me.value) return undefined
  const [kind, id] = cut(subject)
  const [type, target] = cut(object)
  const listed = scopes.split(/[\s,]+/).filter(Boolean)
  const token = listed.length ? listed : me.value.scopes
  return { subject_type: kind === 'key' ? 'key' : 'member', subject_id: id, permission, object_type: type, object_id: target, scopes: token.length ? token : undefined, client: client || me.value.client }
})
const result = useQuery({ queryKey: ['checks', check], queryFn: () => ingest.checkAccess(check.value!), enabled: () => Boolean(check.value), retry: false })

const required = ({ value }: { value: string }) => (value ? undefined : t('ui.required'))
const seed = (): Query => ({ ...search.value })
const form = useForm({
  defaultValues: seed(),
  validators: { onSubmit: models.ingest.CheckAccessBody.pick({ permission: true, client: true }).extend({ subject: models.ingest.CheckAccessBody.shape.subject_id, object: models.ingest.CheckAccessBody.shape.object_id }) },
  onSubmit: ({ value }) => {
    const next = { subject: value.subject, permission: value.permission, object: value.object, scopes: value.scopes ?? '', client: value.client ?? '' }
    const same = (Object.keys(next) as Array<keyof typeof next>).every((key) => next[key] === search.value[key])
    if (same) result.refetch()
    else update(next)
  },
})
const ready = form.useSelector((state) => state.canSubmit)
watch(search, () => form.reset(seed()))

const explanation = computed(() => result.data.value)
const verdict = computed(() => explanation.value?.product as models.ingest.Verdict | undefined)
const subject = computed(() => subjects.value.find((item) => item.value === search.value.subject)?.label ?? search.value.subject)
const object = computed(() => objects.value.find((item) => item.value === search.value.object)?.label ?? cut(search.value.object)[1])
const principals = computed(() => (explanation.value?.principals ?? []).map((item) => ({ key: item, label: text.principal(...cut(item)) })))
const node = computed(() => {
  const [type, id] = cut(search.value.object)
  return type === 'node' ? Number(id) : undefined
})
const where = (binding: Binding) => (binding.scope_type !== 'node' && binding.scope_type !== 'relative' && binding.scope_type === cut(search.value.object)[0] ? object.value : text.scope(binding))
const pages = { inactive: '/members', client: '/settings', key: '/keys' } as const
const page = computed(() => {
  const limit = explanation.value?.limit
  return limit && limit !== 'scope' ? pages[limit] : undefined
})
const tone = (pass: boolean) => (pass ? 'border-0 bg-tone-green text-tone-green-foreground' : 'border-0 bg-tone-red text-tone-red-foreground')

const applying = ref(false)
</script>

<template>
  <Page :title="t('checks.title')" :description="t('checks.description')">
    <Panel :title="t('checks.query')" :description="t('checks.queryNote')">
      <form class="grid gap-4" @submit.prevent="form.handleSubmit()">
        <div class="grid gap-4 md:grid-cols-3">
          <form.Field v-slot="{ field }" name="subject" :validators="{ onSubmit: required }">
            <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
              <FieldLabel :for="field.name">{{ t('checks.subject') }}</FieldLabel>
              <Picker :id="field.name" :model-value="field.state.value" :options="subjects" :label="t('checks.subjectPick')" class="w-full" @update:model-value="field.handleChange" />
              <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
            </Field>
          </form.Field>
          <form.Field v-slot="{ field }" name="permission" :validators="{ onSubmit: required }">
            <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
              <FieldLabel :for="field.name">{{ t('checks.permission') }}</FieldLabel>
              <Picker :id="field.name" :model-value="field.state.value" :options="permissions" :label="t('checks.permissionPick')" class="w-full" @update:model-value="field.handleChange" />
              <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
            </Field>
          </form.Field>
          <form.Field v-slot="{ field }" name="object" :validators="{ onSubmit: required }">
            <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
              <FieldLabel :for="field.name">{{ t('checks.object') }}</FieldLabel>
              <Picker :id="field.name" :model-value="field.state.value" :options="objects" :label="t('checks.objectPick')" class="w-full" @update:model-value="field.handleChange" />
              <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
            </Field>
          </form.Field>
        </div>
        <div class="grid gap-4 md:grid-cols-3">
          <form.Field v-slot="{ field }" name="scopes">
            <Field>
              <FieldLabel :for="field.name">{{ t('checks.scopes') }}</FieldLabel>
              <ToggleGroup
                :id="field.name"
                type="multiple"
                variant="segment"
                :spacing="1"
                class="w-full flex-wrap justify-start"
                :model-value="picked(field.state.value)"
                :aria-label="t('checks.scopes')"
                @update:model-value="(value) => field.handleChange((value as string[]).join(' '))"
              >
                <ToggleGroupItem v-for="scope in scopes" :key="scope" :value="scope">
                  {{ display('scope', scope) }}
                </ToggleGroupItem>
              </ToggleGroup>
              <FieldDescription>{{ t('checks.scopesNote') }}</FieldDescription>
            </Field>
          </form.Field>
          <form.Field v-slot="{ field }" name="client">
            <Field>
              <FieldLabel :for="field.name">{{ t('checks.client') }}</FieldLabel>
              <Picker :id="field.name" :model-value="field.state.value ?? ''" :options="clients" :label="t('checks.client')" class="w-full" @update:model-value="field.handleChange" />
              <FieldDescription>{{ t('checks.clientNote') }}</FieldDescription>
            </Field>
          </form.Field>
          <div class="flex items-start md:pt-6">
            <Button type="submit" size="sm" :disabled="!ready || result.isFetching.value">
              <Spinner v-if="result.isFetching.value" />
              <ScanSearch v-else />
              {{ t('checks.run') }}
            </Button>
          </div>
        </div>
      </form>
    </Panel>

    <Panel v-if="!check" :title="t('checks.result')">
      <Notice :icon="ScanSearch" :description="t('checks.empty')" class="mb-1" />
    </Panel>
    <Panel v-else-if="result.isError.value" :title="t('checks.result')" flush>
      <Problem :error="result.error.value" @retry="result.refetch()" />
    </Panel>
    <Panel v-else-if="!explanation" :title="t('checks.result')">
      <div class="space-y-3 pb-1">
        <Skeleton v-for="index in 4" :key="index" class="h-10 w-full" />
      </div>
    </Panel>
    <Panel v-else :title="t(explanation.allowed ? 'checks.allowed' : 'checks.denied') + (verdict && !verdict.on ? ` · ${t('checks.off')}` : '')" :description="t('checks.resultNote', { subject, permission: display('permission', search.permission), object })">
      <template #actions>
        <Badge :variant="explanation.allowed ? 'green' : 'red'" dot>{{ t(explanation.allowed ? 'checks.allow' : 'checks.deny') }}</Badge>
        <Button v-if="!explanation.allowed" variant="outline" size="sm" @click="applying = true">{{ t('apply.title') }}</Button>
      </template>
      <ItemGroup class="pb-1">
        <Item size="sm" class="items-start px-0">
          <ItemMedia variant="icon" class="border-0">
            <UsersRound />
          </ItemMedia>
          <ItemContent class="gap-1.5">
            <ItemTitle>{{ t('checks.steps.principals') }}</ItemTitle>
            <Badges :items="principals" :limit="8" />
          </ItemContent>
        </Item>
        <ItemSeparator />
        <Item size="sm" class="items-start px-0">
          <ItemMedia variant="icon" :class="tone(explanation.allows.length > 0 || explanation.implicit)">
            <component :is="explanation.allows.length || explanation.implicit ? CircleCheck : CircleX" />
          </ItemMedia>
          <ItemContent class="gap-1.5">
            <ItemTitle>{{ t('checks.steps.allows') }}</ItemTitle>
            <ItemGroup v-if="explanation.allows.length || explanation.implicit" class="gap-1.5">
              <Item v-if="explanation.implicit" variant="muted" size="sm" class="py-2">
                <ItemContent>
                  <ItemDescription class="text-xs">{{ t('checks.implicit') }}</ItemDescription>
                </ItemContent>
              </Item>
              <Item v-for="binding in explanation.allows" :key="binding.id" variant="muted" size="sm" class="py-2">
                <ItemContent class="gap-0.5">
                  <ItemTitle class="text-[13px] font-normal">{{ t('checks.grant', { principal: text.principal(binding.principal_type, binding.principal_id), role: text.role(binding) }) }}</ItemTitle>
                  <ItemDescription class="text-xs">
                    <Link v-if="text.place(binding)" to="/namespaces/$namespace" :params="{ namespace: text.place(binding)! }">{{ where(binding) }}</Link>
                    <template v-else>{{ where(binding) }}</template>
                  </ItemDescription>
                </ItemContent>
                <ItemActions class="text-xs" :class="(text.days(binding) ?? 99) <= 3 ? 'text-bad' : 'text-muted-foreground'">{{ text.expiry(binding) }}</ItemActions>
              </Item>
            </ItemGroup>
            <ItemDescription v-else class="text-[13px]">{{ t('checks.noAllows') }}</ItemDescription>
          </ItemContent>
        </Item>
        <ItemSeparator />
        <Item size="sm" class="items-start px-0">
          <ItemMedia variant="icon" :class="tone(!explanation.denies.length)">
            <component :is="explanation.denies.length ? CircleX : CircleCheck" />
          </ItemMedia>
          <ItemContent class="gap-1.5">
            <ItemTitle>{{ t('checks.steps.denies') }}</ItemTitle>
            <ItemGroup v-if="explanation.denies.length" class="gap-1.5">
              <Item v-for="binding in explanation.denies" :key="binding.id" variant="muted" size="sm" class="py-2">
                <ItemContent class="gap-0.5">
                  <ItemTitle class="text-[13px] font-normal">
                    <Enum kind="effect" value="deny" />
                    {{ t('checks.grant', { principal: text.principal(binding.principal_type, binding.principal_id), role: text.role(binding) }) }}
                  </ItemTitle>
                  <ItemDescription class="text-xs">
                    <Link v-if="text.place(binding)" to="/namespaces/$namespace" :params="{ namespace: text.place(binding)! }">{{ where(binding) }}</Link>
                    <template v-else>{{ where(binding) }}</template>
                  </ItemDescription>
                </ItemContent>
                <ItemActions class="text-xs text-muted-foreground">
                  <span v-if="binding.exceptions.length">{{ t('checks.exceptions', { n: binding.exceptions.length }, binding.exceptions.length) }}</span>
                  <span>{{ text.expiry(binding) }}</span>
                </ItemActions>
              </Item>
            </ItemGroup>
            <ItemDescription v-else class="text-[13px]">{{ t('checks.noDenies') }}</ItemDescription>
          </ItemContent>
        </Item>
        <ItemSeparator />
        <Item size="sm" class="items-start px-0">
          <ItemMedia variant="icon" :class="tone(!explanation.limit)">
            <component :is="explanation.limit ? CircleX : CircleCheck" />
          </ItemMedia>
          <ItemContent class="gap-1.5">
            <ItemTitle>{{ t('checks.steps.limit') }}</ItemTitle>
            <ItemDescription v-if="explanation.limit" class="text-[13px]">
              {{ t(`checks.limits.${explanation.limit}`) }}
              <Link v-if="page" :to="page" class="ml-1">{{ t('checks.open') }}</Link>
            </ItemDescription>
            <ItemDescription v-else class="text-[13px]">{{ t('checks.uncapped', { scopes: explanation.scopes.map((scope) => display('scope', scope)).join(t('ui.separator')) || '—' }) }}</ItemDescription>
          </ItemContent>
        </Item>
        <template v-if="verdict">
          <ItemSeparator />
          <Item size="sm" class="items-start px-0">
            <ItemMedia variant="icon" :class="tone(verdict.on)">
              <component :is="verdict.on ? CircleCheck : CircleX" />
            </ItemMedia>
            <ItemContent class="gap-1.5">
              <ItemTitle>{{ t('checks.steps.availability') }}</ItemTitle>
              <Verdict :verdict="verdict" />
            </ItemContent>
          </Item>
        </template>
      </ItemGroup>
    </Panel>

    <Apply v-model:open="applying" :node="node" />
  </Page>
</template>
