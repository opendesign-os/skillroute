<script setup lang="ts">
import { ingest } from '@skillroute/queries'
import { Field, FieldDescription, FieldLabel, Input } from '@skillroute/shadcn'
import { useNavigate } from '@tanstack/vue-router'
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Modal } from '../../../../../components'
import { affected, basename } from '../../../../../utils'
import { useSkill } from './skill'

const props = defineProps<{ skill: string }>()

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const navigate = useNavigate()
const { path, key } = useSkill(() => props.skill)

const name = computed(() => basename(path.value))
const typed = ref('')

watch(open, () => (typed.value = ''))

const remove = reactive(ingest.useDeleteSkill({ mutation: { meta: { invalidates: affected, success: () => ({ key: 'skill.remove.done', params: { uri: path.value } }) } } }))

function submit() {
  remove.mutate({ skill: key.value }, {
    onSuccess: () => {
      open.value = false
      void navigate({ to: '/skills' })
    },
  })
}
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
    @submit="submit"
  >
    <Field>
      <FieldLabel for="name">
        {{ t('skill.remove.type', { name }) }}
      </FieldLabel>
      <Input id="name" v-model="typed" class="font-mono shadow-none" autocomplete="off" :placeholder="name" />
      <FieldDescription>{{ t('skill.remove.hint') }}</FieldDescription>
    </Field>
  </Modal>
</template>
