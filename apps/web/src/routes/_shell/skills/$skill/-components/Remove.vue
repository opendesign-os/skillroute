<script setup lang="ts">
import { ingest } from '@skillroute/queries'
import { Field, FieldDescription, FieldError, FieldLabel, Input } from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { useNavigate } from '@tanstack/vue-router'
import { computed, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'
import { Modal } from '../../../../../components'
import { affected, basename } from '../../../../../utils'
import { useSkill } from './skill'

const props = defineProps<{ skill: string }>()

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const navigate = useNavigate()
const { path, key } = useSkill(() => props.skill)

const name = computed(() => basename(path.value))
const Confirmation = z.object({ name: z.string().trim().refine((value) => value === name.value) })

const remove = reactive(ingest.useDeleteSkill({ mutation: { meta: { invalidates: affected, success: () => ({ key: 'skill.remove.done', params: { uri: path.value } }) } } }))

const form = useForm({
  defaultValues: { name: '' },
  validators: { onSubmit: Confirmation },
  onSubmit: () =>
    remove.mutate({ skill: key.value }, {
      onSuccess: () => {
        open.value = false
        void navigate({ to: '/skills' })
      },
    }),
})
const typed = form.useSelector((state) => state.values.name)

watch(open, () => form.reset({ name: '' }))
</script>

<template>
  <Modal
    v-model:open="open"
    :title="t('skill.remove.confirm', { uri: path })"
    :description="t('skill.remove.confirmNote')"
    :action="t('skill.remove.title')"
    :busy="remove.isPending"
    :disabled="typed.trim() !== name"
    destructive
    @submit="form.handleSubmit()"
  >
    <form.Field v-slot="{ field }" name="name">
      <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
        <FieldLabel :for="`remove-${field.name}`">
          {{ t('skill.remove.type', { name }) }}
        </FieldLabel>
        <Input
          :id="`remove-${field.name}`"
          :model-value="field.state.value"
          class="font-mono shadow-none"
          autocomplete="off"
          :placeholder="name"
          :aria-invalid="field.state.meta.errors.length > 0"
          @update:model-value="(value) => field.handleChange(String(value))"
          @blur="field.handleBlur"
        />
        <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
        <FieldDescription v-else>
          {{ t('skill.remove.hint') }}
        </FieldDescription>
      </Field>
    </form.Field>
  </Modal>
</template>
