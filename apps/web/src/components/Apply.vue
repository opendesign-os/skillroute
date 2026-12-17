<script setup lang="ts">
import { Picker } from '@skillroute/components'
import { useLabel } from '@skillroute/composables'
import { ingest } from '@skillroute/queries'
import { Field, FieldDescription, FieldGroup, FieldLabel, Input, Textarea } from '@skillroute/shadcn'
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useMe } from '../composables'
import Modal from './Modal.vue'

const props = withDefaults(defineProps<{ node?: number; role?: string }>(), { node: undefined, role: undefined })

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const label = useLabel()
const { tenant } = useMe()

const registry = ingest.useGetRegistry({ query: { staleTime: Infinity, enabled: open } })
const custom = ingest.useListRoles(undefined, { query: { enabled: open } })
const nodes = ingest.useListNodes(undefined, { query: { enabled: open } })

const roles = computed(() => [
  ...(registry.data.value?.roles ?? []).map((item) => ({ value: `preset:${item.slug}`, label: label('role', item.slug) })),
  ...(custom.data.value?.roles ?? []).map((item) => ({ value: `role:${item.id}`, label: item.name })),
])
const places = computed(() => (nodes.data.value?.nodes ?? []).filter((item) => item.status === 'active' && item.address !== '*').map((item) => ({ value: String(item.id), label: item.address, detail: item.name })))

const node = ref('')
const role = ref('')
const days = ref(30)
const reason = ref('')

watch(open, (value) => {
  if (!value) return
  node.value = String(props.node ?? tenant.value?.id ?? '')
  role.value = props.role ? (roles.value.find((item) => item.value.endsWith(`:${props.role}`))?.value ?? '') : ''
  days.value = 30
  reason.value = ''
})

const create = reactive(ingest.useCreateRequest({ mutation: { meta: { invalidates: [['requests']], success: { key: 'apply.done' } } } }))

const ready = computed(() => Boolean(node.value && role.value && days.value >= 1 && days.value <= 90))

function submit() {
  const [type = '', id = ''] = role.value.split(':')
  create.mutate(
    { data: { type: 'iam.access', object_type: 'node', object_id: node.value, details: { role_type: type, role_id: id, days: days.value }, reason: reason.value.trim() || undefined } },
    { onSuccess: () => (open.value = false) },
  )
}
</script>

<template>
  <Modal v-model:open="open" :title="t('apply.title')" :description="t('apply.description')" :action="t('apply.submit')" :busy="create.isPending" :disabled="!ready" @submit="submit">
    <FieldGroup>
      <Field>
        <FieldLabel for="node">
          {{ t('apply.node') }}
        </FieldLabel>
        <Picker id="node" v-model="node" :options="places" :label="t('apply.node')" class="w-full" />
      </Field>
      <Field>
        <FieldLabel for="role">
          {{ t('apply.role') }}
        </FieldLabel>
        <Picker id="role" v-model="role" :options="roles" :label="t('apply.role')" class="w-full" />
      </Field>
      <Field>
        <FieldLabel for="days">
          {{ t('apply.days') }}
        </FieldLabel>
        <Input id="days" v-model.number="days" type="number" min="1" max="90" class="w-32 shadow-none" />
        <FieldDescription>{{ t('apply.daysNote') }}</FieldDescription>
      </Field>
      <Field>
        <FieldLabel for="reason">
          {{ t('apply.reason') }}
        </FieldLabel>
        <Textarea id="reason" v-model="reason" rows="3" maxlength="2000" class="shadow-none" />
      </Field>
    </FieldGroup>
  </Modal>
</template>
