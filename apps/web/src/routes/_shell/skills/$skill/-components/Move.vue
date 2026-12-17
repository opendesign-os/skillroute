<script setup lang="ts">
import type * as models from '@skillroute/models'
import { Picker } from '@skillroute/components'
import { useLabel, useOptions } from '@skillroute/composables'
import { ingest } from '@skillroute/queries'
import { Button, Field, FieldDescription, FieldGroup, FieldLabel } from '@skillroute/shadcn'
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Confirm, Modal } from '../../../../../components'
import { affected, channels, label } from '../../../../../utils'
import { useSkill } from './skill'

const props = defineProps<{ skill: string }>()

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const display = useLabel()
const choices = useOptions('channel', channels)
const { key, detail, versions, caption } = useSkill(() => props.skill)

const channel = ref('stable')
const target = ref('')
const clearing = ref(false)

watch(open, (value) => {
  if (!value) return
  channel.value = 'stable'
  target.value = detail.value?.channels.find((item) => item.name === 'stable')?.version ?? ''
})

function blocked(version: models.ingest.Version) {
  if (version.state !== 'published') return t('skill.move.blocked', { state: t(`state.${version.state}`) })
  if (detail.value?.visibility === 'public' && !detail.value.certified.includes(version.id)) return t('skill.move.uncertified')
  return ''
}

const options = computed(() => versions.value.map((version) => ({ value: version.id, label: label(version), disabled: !!blocked(version), detail: blocked(version) })))
const pointed = computed(() => detail.value?.channels.some((item) => item.name === channel.value) ?? false)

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

function submit() {
  move.mutate({ skill: key.value, channel: channel.value, data: { version: target.value } }, { onSuccess: () => (open.value = false) })
}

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
    :disabled="!target"
    @submit="submit"
  >
    <FieldGroup>
      <Field>
        <FieldLabel for="channel">
          {{ t('term.channel') }}
        </FieldLabel>
        <Picker id="channel" v-model="channel" :options="choices" :label="t('term.channel')" class="w-full" />
      </Field>
      <Field>
        <FieldLabel for="version">
          {{ t('term.version') }}
        </FieldLabel>
        <Picker id="version" v-model="target" :options="options" :label="t('skill.move.pick')" class="w-full" />
        <FieldDescription>{{ detail?.visibility === 'public' ? t('skill.move.public') : t('skill.move.note') }}</FieldDescription>
      </Field>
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
