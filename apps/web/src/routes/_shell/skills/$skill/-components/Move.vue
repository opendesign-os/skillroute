<script setup lang="ts">
import { Picker } from '@skillroute/components'
import { useLabel, useOptions } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { ingest, violations } from '@skillroute/queries'
import { Button, Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'
import { Confirm, Modal } from '../../../../../components'
import { affected, channels, label } from '../../../../../utils'
import { useSkill } from './skill'

const Pointer = models.ingest.MoveChannelBody.extend({ version: models.ingest.MoveChannelBody.shape.version.min(1), channel: z.string().min(1) })
type Pointer = z.input<typeof Pointer>

const props = defineProps<{ skill: string }>()

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const display = useLabel()
const choices = useOptions('channel', channels)
const { key, detail, versions, caption } = useSkill(() => props.skill)

const clearing = ref(false)

function blocked(version: models.ingest.Version) {
  if (version.state !== 'published') return t('skill.move.blocked', { state: t(`state.${version.state}`) })
  if (detail.value?.visibility === 'public' && !detail.value.certified.includes(version.id)) return t('skill.move.uncertified')
  return ''
}

const options = computed(() => versions.value.map((version) => ({ value: version.id, label: label(version), disabled: !!blocked(version), detail: blocked(version) })))

const move = reactive(ingest.useMoveChannel({
  mutation: {
    meta: {
      invalidates: affected,
      success: (_result: unknown, variables: { channel: string; data: { version: string } }) => ({ key: 'skill.move.done', params: { channel: display('channel', variables.channel), version: caption(variables.data.version) } }),
    },
  },
}))
const clear = reactive(ingest.useRemoveChannel({
  mutation: {
    meta: {
      invalidates: affected,
      success: (_result: unknown, variables: { channel: string }) => ({ key: 'skill.move.cleared', params: { channel: display('channel', variables.channel) } }),
    },
  },
}))

const blank = (): Pointer => ({ channel: 'stable', version: detail.value?.channels.find((item) => item.name === 'stable')?.version ?? '' })

const form = useForm({
  defaultValues: blank(),
  validators: { onSubmit: Pointer },
  onSubmit: ({ value }) =>
    move.mutate({ skill: key.value, channel: value.channel, data: { version: value.version } }, {
      onSuccess: () => (open.value = false),
      onError: (error) => form.setErrorMap({ onSubmit: { fields: violations(error) } }),
    }),
})
const channel = form.useSelector((state) => state.values.channel)
const target = form.useSelector((state) => state.values.version)
const ready = form.useSelector((state) => state.canSubmit)
const pointed = computed(() => detail.value?.channels.some((item) => item.name === channel.value) ?? false)

watch(open, (value) => {
  if (!value) return
  form.reset(blank())
  move.reset()
})

function empty() {
  clear.mutate({ skill: key.value, channel: channel.value }, {
    onSuccess: () => {
      clearing.value = false
      open.value = false
    },
  })
}
</script>

<template>
  <Modal
    v-model:open="open"
    :title="t('skill.move.title')"
    :description="t('skill.move.description')"
    :action="t('skill.move.submit')"
    :busy="move.isPending"
    :disabled="!target || !ready"
    @submit="form.handleSubmit()"
  >
    <FieldGroup>
      <form.Field v-slot="{ field }" name="channel">
        <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
          <FieldLabel for="move-channel">
            {{ t('term.channel') }}
          </FieldLabel>
          <Picker id="move-channel" :model-value="field.state.value" :options="choices" :label="t('term.channel')" class="w-full" @update:model-value="field.handleChange" />
          <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
        </Field>
      </form.Field>
      <form.Field v-slot="{ field }" name="version">
        <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
          <FieldLabel for="move-version">
            {{ t('term.version') }}
          </FieldLabel>
          <Picker id="move-version" :model-value="field.state.value" :options="options" :label="t('skill.move.pick')" class="w-full" @update:model-value="field.handleChange" />
          <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
          <FieldDescription v-else>
            {{ detail?.visibility === 'public' ? t('skill.move.public') : t('skill.move.note') }}
          </FieldDescription>
        </Field>
      </form.Field>
    </FieldGroup>
    <template #footer>
      <Button v-if="pointed" type="button" variant="ghost" class="text-bad hover:text-bad sm:mr-auto" :disabled="move.isPending" @click="clearing = true">
        {{ t('skill.move.clear', { channel: display('channel', channel) }) }}
      </Button>
    </template>
  </Modal>
  <Confirm
    v-model:open="clearing"
    :title="t('skill.move.clearTitle', { channel: display('channel', channel) })"
    :description="t('skill.move.clearNote')"
    :action="t('skill.move.clear', { channel: display('channel', channel) })"
    :busy="clear.isPending"
    @confirm="empty"
  />
</template>
