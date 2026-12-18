<script setup lang="ts">
import { Picker } from '@skillroute/components'
import * as models from '@skillroute/models'
import { ingest, violations } from '@skillroute/queries'
import { Field, FieldError, FieldLabel } from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { computed, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'
import { Modal } from '../../../../../components'
import { affected, label } from '../../../../../utils'
import { useSkill } from './skill'

const Withdrawal = models.ingest.WithdrawVersionBody.extend({ version: z.string().min(1) })
type Withdrawal = z.input<typeof Withdrawal>

const props = defineProps<{ skill: string }>()

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const { key, versions, caption } = useSkill(() => props.skill)

const revocable = computed(() => versions.value.filter((version) => version.state === 'published' || version.state === 'yanked'))
const options = computed(() => revocable.value.map((version) => ({ value: version.id, label: label(version), detail: t(`state.${version.state}`) })))

const withdraw = reactive(ingest.useWithdrawVersion({
  mutation: {
    meta: {
      invalidates: affected,
      success: (_result: unknown, variables: { version: string }) => ({ key: 'version.done.revoke', params: { version: caption(variables.version) } }),
    },
  },
}))

const blank = (): Withdrawal => ({ state: 'revoked', version: revocable.value[0]?.id ?? '' })

const form = useForm({
  defaultValues: blank(),
  validators: { onSubmit: Withdrawal },
  onSubmit: ({ value }) =>
    withdraw.mutate({ skill: key.value, version: value.version, data: { state: value.state } }, {
      onSuccess: () => (open.value = false),
      onError: (error) => form.setErrorMap({ onSubmit: { fields: violations(error) } }),
    }),
})
const target = form.useSelector((state) => state.values.version)
const ready = form.useSelector((state) => state.canSubmit)

watch(open, (value) => {
  if (!value) return
  form.reset(blank())
  withdraw.reset()
})
</script>

<template>
  <Modal
    v-model:open="open"
    :title="t('skill.menu.revoke')"
    :description="t('version.confirm.revokeNote')"
    :action="t('version.revoke')"
    :busy="withdraw.isPending"
    :disabled="!target || !ready"
    destructive
    @submit="form.handleSubmit()"
  >
    <form.Field v-slot="{ field }" name="version">
      <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
        <FieldLabel for="revoke-version">
          {{ t('term.version') }}
        </FieldLabel>
        <Picker id="revoke-version" :model-value="field.state.value" :options="options" :label="t('term.version')" class="w-full" @update:model-value="field.handleChange" />
        <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
      </Field>
    </form.Field>
  </Modal>
</template>
