<script setup lang="ts">
import { ingest } from '@skillroute/queries'
import { Field, FieldLabel, Textarea } from '@skillroute/shadcn'
import { reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { short } from '../utils'
import Modal from './Modal.vue'

const props = defineProps<{ skill: string }>()

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const reason = ref('')

watch(open, () => (reason.value = ''))

const create = reactive(ingest.useCreateRequest({ mutation: { meta: { invalidates: [['requests']], success: { key: 'enable.done', params: { uri: short(props.skill) } } } } }))

function submit() {
  const path = short(props.skill)
  create.mutate({ data: { type: 'skills.enable', object_type: 'skill', object_id: path, details: { uri: path }, reason: reason.value.trim() || undefined } }, { onSuccess: () => (open.value = false) })
}
</script>

<template>
  <Modal v-model:open="open" :title="t('enable.title', { uri: short(skill) })" :description="t('enable.description')" :action="t('enable.submit')" :busy="create.isPending" @submit="submit">
    <Field>
      <FieldLabel for="reason">
        {{ t('apply.reason') }}
      </FieldLabel>
      <Textarea id="reason" v-model="reason" rows="3" maxlength="2000" class="shadow-none" />
    </Field>
  </Modal>
</template>
