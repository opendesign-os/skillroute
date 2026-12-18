<script setup lang="ts">
import { Picker } from '@skillroute/components'
import { useOptions } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { ingest, violations } from '@skillroute/queries'
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel, Tabs, TabsList, TabsTrigger } from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { z } from 'zod'
import { Modal } from '../../../components'
import { useDirectory, useMe, useNamespaces, useRules, useSkills } from '../../../composables'
import { affected, contains, short } from '../../../utils'

type Kind = 'source' | 'node' | 'skill'

const props = defineProps<{ rules: models.ingest.Rule[] }>()

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const { tenant } = useMe()
const { groups, members } = useDirectory()
const { target: describe } = useRules()
const skills = useSkills()
const namespaces = useNamespaces()
const tiers = useOptions('tier', ['required', 'enabled', 'optional', 'blocked'] as const)

const required = { error: () => t('ui.required') }
const Draft = models.ingest.Rule.pick({ principal: true, target: true, tier: true }).extend({ principal: z.string().min(1, required), target: z.string().min(1, required) })
type Draft = z.infer<typeof Draft>

const kind = ref<Kind>('source')
const blank = (): Draft => ({ principal: tenant.value ? `node:${tenant.value.id}` : '', target: '', tier: 'enabled' })

const save = reactive(ingest.useSetAvailability({ mutation: { meta: { invalidates: affected } } }))

const form = useForm({
  defaultValues: blank(),
  validators: { onSubmit: Draft },
  onSubmit: ({ value }) =>
    save.mutate(
      { data: value },
      {
        onSuccess: () => {
          open.value = false
          toast.success(t('availability.changed', { target: describe({ id: 0, ...value }), tier: t(`tier.${value.tier}`) }))
        },
        onError: (error) => form.setErrorMap({ onSubmit: { fields: violations(error) } }),
      },
    ),
})
const values = form.useSelector((state) => state.values)
const ready = form.useSelector((state) => state.canSubmit)

const kinds = computed(() => [
  { value: 'source' as const, label: t('term.source') },
  { value: 'node' as const, label: t('term.namespace') },
  { value: 'skill' as const, label: t('term.skill') },
])
const principals = computed(() => [
  ...(tenant.value ? [{ value: `node:${tenant.value.id}`, label: t('availability.tenant') }] : []),
  ...(groups.data.value?.groups ?? []).map((group) => ({ value: `group:${group.id}`, label: group.name, group: t('principal.group') })),
])
const origin = (skill: models.ingest.Listing) => (short(skill.uri).split('/')[0] === tenant.value?.address ? 'tenant' : skill.visibility === 'public' ? 'public' : 'shared')
const targets = computed(() => {
  if (kind.value === 'source') return (['public', 'shared'] as const).map((source) => ({ value: `source:${source}`, label: t(`source.${source}`) }))
  if (kind.value === 'node') return namespaces.value.map((path) => ({ value: `node:${path}`, label: path }))
  return (skills.data.value ?? []).map((skill) => ({ value: `skill:${short(skill.uri)}`, label: short(skill.uri) }))
})
const reach = computed(() => {
  const [scheme = '', ...rest] = values.value.target.split(':')
  const value = rest.join(':')
  const all = skills.data.value ?? []
  if (scheme === 'skill') return 1
  if (scheme === 'node') return all.filter((skill) => contains(value, skill.uri)).length
  return all.filter((skill) => origin(skill) === value).length
})
const crowd = computed(() => {
  const [scheme = '', value = ''] = values.value.principal.split(':')
  return scheme === 'group' ? groups.data.value?.groups.find((group) => String(group.id) === value)?.size : members.data.value?.length
})
const impact = computed(() => {
  const skills = t('skills.count', { n: reach.value }, reach.value)
  return crowd.value === undefined ? t('availability.reach', { skills }) : t('availability.crowd', { skills, members: t('members.count', { n: crowd.value }, crowd.value) })
})
const existing = computed(() => props.rules.find((rule) => rule.principal === values.value.principal && rule.target === values.value.target))

function pick(next: Kind) {
  kind.value = next
  form.setFieldValue('target', '')
}

watch(open, (value) => {
  if (!value) return
  kind.value = 'source'
  form.reset(blank())
  save.reset()
})
</script>

<template>
  <Modal v-model:open="open" :title="t('availability.add')" :description="t('availability.addNote')" :action="t('ui.save')" :busy="save.isPending" :disabled="!ready" @submit="form.handleSubmit()">
    <FieldGroup>
      <form.Field v-slot="{ field }" name="principal">
        <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
          <FieldLabel for="rule-principal">
            {{ t('availability.principal') }}
          </FieldLabel>
          <Picker id="rule-principal" :model-value="field.state.value" :options="principals" :label="t('availability.principal')" class="w-full" @update:model-value="field.handleChange" />
          <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
        </Field>
      </form.Field>
      <form.Field v-slot="{ field }" name="target">
        <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
          <FieldLabel for="rule-target">
            {{ t('availability.target') }}
          </FieldLabel>
          <Tabs :model-value="kind" @update:model-value="(value) => pick(value as Kind)">
            <TabsList class="h-8">
              <TabsTrigger v-for="option in kinds" :key="option.value" :value="option.value" class="px-2.5 text-xs">
                {{ option.label }}
              </TabsTrigger>
            </TabsList>
          </Tabs>
          <Picker id="rule-target" :key="kind" :model-value="field.state.value" :options="targets" :label="t('availability.target')" class="w-full" @update:model-value="field.handleChange" />
          <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
          <FieldDescription v-else-if="field.state.value">
            {{ impact }}
          </FieldDescription>
        </Field>
      </form.Field>
      <form.Field v-slot="{ field }" name="tier">
        <Field>
          <FieldLabel for="rule-tier">
            {{ t('term.tier') }}
          </FieldLabel>
          <Picker id="rule-tier" :model-value="field.state.value" :options="tiers" :label="t('term.tier')" class="w-full" @update:model-value="field.handleChange" />
          <FieldDescription v-if="existing">
            {{ t('availability.replace', { tier: t(`tier.${existing.tier}`) }) }}
          </FieldDescription>
        </Field>
      </form.Field>
    </FieldGroup>
  </Modal>
</template>
