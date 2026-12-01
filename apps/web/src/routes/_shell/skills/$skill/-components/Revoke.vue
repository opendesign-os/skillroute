<script setup lang="ts">
import { Picker } from '@skillroute/components'
import { Field, FieldLabel } from '@skillroute/shadcn/components/field'
import { useMutation } from '@tanstack/vue-query'
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import Modal from '../../../../../components/Modal.vue'
import { versionOf } from '../../../../../display'
import { store } from '../../../../../store'
import { useSkill } from './skill'

const props = defineProps<{ skill: string }>()

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const { path, versions, label } = useSkill(() => props.skill)

const revocable = computed(() => versions.value.filter((version) => version.state === 'published' || version.state === 'yanked'))
const options = computed(() => revocable.value.map((version) => ({ value: version.id, label: versionOf(version), hint: t(`state.${version.state}`) })))
const target = ref('')

watch(open, (value) => value && (target.value = revocable.value[0]?.id ?? ''))

const withdraw = reactive(useMutation({ mutationFn: store.versions.withdraw }))

function submit() {
  withdraw.mutate({ skill: path.value, version: target.value, state: 'revoked' }, {
    onSuccess: () => {
      toast.success(t('version.done.revoke', { version: label(target.value) }))
      open.value = false
    },
  })
}
</script>

<template>
  <Modal
    v-model:open="open"
    :title="t('skill.menu.revoke')"
    :description="t('version.confirm.revokeDetail')"
    :action="t('version.revoke')"
    :busy="withdraw.isPending"
    :disabled="!target"
    destructive
    @submit="submit"
  >
    <Field>
      <FieldLabel for="revoked">
        {{ t('term.version') }}
      </FieldLabel>
      <Picker id="revoked" v-model="target" :options="options" class="w-full" />
    </Field>
  </Modal>
</template>
