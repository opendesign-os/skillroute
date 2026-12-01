<script setup lang="ts">
import type { Version } from '@skillroute/models'
import { Picker } from '@skillroute/components'
import { Button } from '@skillroute/shadcn/components/button'
import { Field, FieldDescription, FieldGroup, FieldLabel } from '@skillroute/shadcn/components/field'
import { useMutation } from '@tanstack/vue-query'
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import Confirm from '../../../../../components/Confirm.vue'
import Modal from '../../../../../components/Modal.vue'
import { channelOptions, versionOf } from '../../../../../display'
import { reviews } from '../../../../../samples'
import { store } from '../../../../../store'
import { useSkill } from './skill'

const props = defineProps<{ skill: string }>()

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const { path, detail, versions, label } = useSkill(() => props.skill)

const channel = ref('stable')
const target = ref('')
const clearing = ref(false)

watch(open, (value) => {
  if (!value) return
  channel.value = 'stable'
  target.value = detail.value?.channels.find((item) => item.name === 'stable')?.version ?? ''
})

const approved = (version: Version) => (reviews[version.id] ?? []).some((review) => review.kind === 'platform' && review.verdict === 'approved')

function blocked(version: Version) {
  if (version.state !== 'published') return t('skill.move.blocked', { state: t(`state.${version.state}`) })
  if (detail.value?.visibility === 'public' && !approved(version)) return t('skill.move.unreviewed')
  return ''
}

const options = computed(() => versions.value.map((version) => ({ value: version.id, label: versionOf(version), disabled: !!blocked(version), hint: blocked(version) })))
const pointed = computed(() => detail.value?.channels.some((item) => item.name === channel.value) ?? false)

const move = reactive(useMutation({ mutationFn: store.channels.move }))
const clear = reactive(useMutation({ mutationFn: store.channels.remove }))

function submit() {
  move.mutate({ skill: path.value, channel: channel.value, version: target.value }, {
    onSuccess: () => {
      toast.success(t('skill.move.done', { channel: channel.value, version: label(target.value) }))
      open.value = false
    },
  })
}

function empty() {
  clear.mutate({ skill: path.value, channel: channel.value }, {
    onSuccess: () => {
      toast.success(t('skill.move.cleared', { channel: channel.value }))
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
        <Picker id="channel" v-model="channel" :options="channelOptions" class="w-full" />
      </Field>
      <Field>
        <FieldLabel for="version">
          {{ t('term.version') }}
        </FieldLabel>
        <Picker id="version" v-model="target" :options="options" :placeholder="t('skill.move.pick')" class="w-full" />
        <FieldDescription>{{ detail?.visibility === 'public' ? t('skill.move.public') : t('skill.move.note') }}</FieldDescription>
      </Field>
    </FieldGroup>
    <template #footer>
      <Button v-if="pointed" type="button" variant="ghost" class="text-bad hover:text-bad sm:mr-auto" :disabled="move.isPending" @click="clearing = true">
        {{ t('skill.move.clear', { channel }) }}
      </Button>
    </template>
  </Modal>
  <Confirm
    v-model:open="clearing"
    :title="t('skill.move.clearTitle', { channel })"
    :detail="t('skill.move.clearDetail')"
    :action="t('skill.move.clear', { channel })"
    :busy="clear.isPending"
    @confirm="empty"
  />
</template>
