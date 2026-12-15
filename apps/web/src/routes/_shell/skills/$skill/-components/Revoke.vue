<script setup lang="ts">
import { Picker } from '@skillroute/components'
import { Field, FieldLabel } from '@skillroute/shadcn/components/field'
import { useWithdrawVersion } from '@skillroute/queries/ingest'
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { Modal } from '../../../../../components'
import { refresh, versionOf } from '../../../../../utils'
import { useSkill } from './skill'

const props = defineProps<{ skill: string }>()

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const { key, versions, label } = useSkill(() => props.skill)

const revocable = computed(() => versions.value.filter((version) => version.state === 'published' || version.state === 'yanked'))
const options = computed(() => revocable.value.map((version) => ({ value: version.id, label: versionOf(version), detail: t(`state.${version.state}`) })))
const target = ref('')

watch(open, (value) => value && (target.value = revocable.value[0]?.id ?? ''))

const withdraw = reactive(useWithdrawVersion({ mutation: { onSuccess: refresh } }))

function submit() {
  withdraw.mutate({ skill: key.value, version: target.value, data: { state: 'revoked' } }, {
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
      <Picker id="revoked" v-model="target" :options="options" :label="t('term.version')" class="w-full" />
    </Field>
  </Modal>
</template>
