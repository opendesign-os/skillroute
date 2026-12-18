<script setup lang="ts">
import { Picker } from '@skillroute/components'
import { useLabel } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { ingest, violations } from '@skillroute/queries'
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel, Input, Textarea } from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { computed, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'
import { useMe } from '../composables'
import Modal from './Modal.vue'

type Application = z.input<typeof Application>

const props = withDefaults(defineProps<{ node?: number; role?: string }>(), { node: undefined, role: undefined })

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()

const required = { error: () => t('ui.required') }
const range = { error: () => t('apply.daysNote') }
const Application = models.ingest.CreateRequestBody.pick({ reason: true })
  .required()
  .extend({
    object_id: z.string().min(models.ingest.createRequestBodyObjectIdMin, required),
    details: z.object({ role: z.string().min(models.ingest.createBindingBodyRoleIdMin, required), days: z.number().int(range).min(1, range).max(90, range) }),
  })
const label = useLabel()
const { tenant } = useMe()

const registry = ingest.useGetRegistry({ query: { staleTime: Infinity, enabled: open } })
const custom = ingest.useListRoles(undefined, { query: { enabled: open } })
const nodes = ingest.useListNodes(undefined, { query: { enabled: open } })

const roles = computed(() => [
  ...(registry.data.value?.roles ?? []).map((item) => ({ value: `preset:${item.slug}`, label: label('role', item.slug) })),
  ...(custom.data.value?.roles ?? []).map((item) => ({ value: `role:${item.id}`, label: item.name })),
])
const places = computed(() => (nodes.data.value?.nodes ?? []).filter((item) => item.status === 'active' && item.address !== '*').map((item) => ({ value: String(item.id), label: item.address, detail: item.name })))

const create = reactive(ingest.useCreateRequest({ mutation: { meta: { invalidates: [['requests']], success: { key: 'apply.done' } } } }))

const renamed: Record<string, string> = { 'details.role_type': 'details.role', 'details.role_id': 'details.role' }

const blank = (): Application => ({
  object_id: String(props.node ?? tenant.value?.id ?? ''),
  details: { role: props.role ? (roles.value.find((item) => item.value.endsWith(`:${props.role}`))?.value ?? '') : '', days: 30 },
  reason: '',
})

const form = useForm({
  defaultValues: blank(),
  validators: { onSubmit: Application },
  onSubmit: ({ value }) => {
    const [type = '', id = ''] = value.details.role.split(':')
    create.mutate(
      { data: { type: 'iam.access', object_type: 'node', object_id: value.object_id, details: { role_type: type, role_id: id, days: value.details.days }, reason: value.reason.trim() || undefined } },
      {
        onSuccess: () => (open.value = false),
        onError: (error) => form.setErrorMap({ onSubmit: { fields: Object.fromEntries(Object.entries(violations(error)).map(([name, message]) => [renamed[name] ?? name, message])) } }),
      },
    )
  },
})
const ready = form.useSelector((state) => state.canSubmit)

watch(open, (value) => {
  if (!value) return
  form.reset(blank())
  create.reset()
})
</script>

<template>
  <Modal v-model:open="open" :title="t('apply.title')" :description="t('apply.description')" :action="t('apply.submit')" :busy="create.isPending" :disabled="!ready" @submit="form.handleSubmit()">
    <FieldGroup>
      <form.Field v-slot="{ field }" name="object_id">
        <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
          <FieldLabel for="apply-node">
            {{ t('apply.node') }}
          </FieldLabel>
          <Picker id="apply-node" :model-value="field.state.value" :options="places" :label="t('apply.node')" class="w-full" @update:model-value="field.handleChange" />
          <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
        </Field>
      </form.Field>
      <form.Field v-slot="{ field }" name="details.role">
        <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
          <FieldLabel for="apply-role">
            {{ t('apply.role') }}
          </FieldLabel>
          <Picker id="apply-role" :model-value="field.state.value" :options="roles" :label="t('apply.role')" class="w-full" @update:model-value="field.handleChange" />
          <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
        </Field>
      </form.Field>
      <form.Field v-slot="{ field }" name="details.days">
        <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
          <FieldLabel for="apply-days">
            {{ t('apply.days') }}
          </FieldLabel>
          <Input
            id="apply-days"
            :model-value="field.state.value"
            type="number"
            min="1"
            max="90"
            class="w-32 shadow-none"
            :aria-invalid="field.state.meta.errors.length > 0"
            @update:model-value="(value) => field.handleChange(Number(value))"
            @blur="field.handleBlur"
          />
          <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
          <FieldDescription v-else>
            {{ t('apply.daysNote') }}
          </FieldDescription>
        </Field>
      </form.Field>
      <form.Field v-slot="{ field }" name="reason">
        <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
          <FieldLabel for="apply-reason">
            {{ t('apply.reason') }}
          </FieldLabel>
          <Textarea
            id="apply-reason"
            :model-value="field.state.value"
            rows="3"
            maxlength="2000"
            class="shadow-none"
            :aria-invalid="field.state.meta.errors.length > 0"
            @update:model-value="(value) => field.handleChange(String(value))"
            @blur="field.handleBlur"
          />
          <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
        </Field>
      </form.Field>
    </FieldGroup>
  </Modal>
</template>
