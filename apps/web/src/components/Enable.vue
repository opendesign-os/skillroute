<script setup lang="ts">
import * as models from '@skillroute/models'
import { ingest, violations } from '@skillroute/queries'
import { Field, FieldError, FieldLabel, Textarea } from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { short } from '../utils'
import Modal from './Modal.vue'

const Reason = models.ingest.CreateRequestBody.pick({ reason: true }).required()

const props = defineProps<{ skill: string }>()

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()

const create = reactive(ingest.useCreateRequest({ mutation: { meta: { invalidates: [['requests']], success: { key: 'enable.done', params: { uri: short(props.skill) } } } } }))

const form = useForm({
  defaultValues: { reason: '' },
  validators: { onSubmit: Reason },
  onSubmit: ({ value }) => {
    const path = short(props.skill)
    create.mutate(
      { data: { type: 'skills.enable', object_type: 'skill', object_id: path, details: { uri: path }, reason: value.reason.trim() || undefined } },
      { onSuccess: () => (open.value = false), onError: (error) => form.setErrorMap({ onSubmit: { fields: violations(error) } }) },
    )
  },
})
const ready = form.useSelector((state) => state.canSubmit)

watch(open, () => {
  form.reset({ reason: '' })
  create.reset()
})
</script>

<template>
  <Modal v-model:open="open" :title="t('enable.title', { uri: short(skill) })" :description="t('enable.description')" :action="t('enable.submit')" :busy="create.isPending" :disabled="!ready" @submit="form.handleSubmit()">
    <form.Field v-slot="{ field }" name="reason">
      <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
        <FieldLabel for="enable-reason">
          {{ t('apply.reason') }}
        </FieldLabel>
        <Textarea
          id="enable-reason"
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
  </Modal>
</template>
