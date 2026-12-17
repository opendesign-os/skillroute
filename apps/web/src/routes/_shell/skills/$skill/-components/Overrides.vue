<script setup lang="ts">
import type { Field } from '../../../../../utils'
import { Pencil, TriangleAlert } from '@lucide/vue'
import { Enum, Panel } from '@skillroute/components'
import { ingest, violations } from '@skillroute/queries'
import { Alert, AlertDescription, AlertTitle, Badge, Button, FieldDescription, FieldError, Input, Textarea } from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { Link } from '@tanstack/vue-router'
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { Modal, Uri } from '../../../../../components'
import { affected, fields, label } from '../../../../../utils'
import { list, useSkill } from './skill'

const props = defineProps<{ skill: string }>()

const { t } = useI18n()
const { path, key, detail, stable, newest } = useSkill(() => props.skill)

const latestQuery = ingest.useGetVersion(key, () => newest.value ?? '', { query: { enabled: () => Boolean(newest.value) } })
const stableQuery = ingest.useGetVersion(key, () => stable.value ?? '', { query: { enabled: () => Boolean(stable.value) } })
const latest = computed(() => (newest.value ? latestQuery.data.value : undefined))
const current = computed(() => (stable.value ? stableQuery.data.value : undefined) ?? latest.value)
const generated = computed(() => current.value?.annotation)
const overridden = (field: Field) => detail.value?.overrides[field] !== undefined

const editing = ref<Field | null>(null)
const save = reactive(ingest.useSetOverride({
  mutation: {
    meta: {
      invalidates: affected,
      success: (_result: unknown, variables: { field: Field }) => ({ key: 'skill.saved', params: { field: t(`field.${variables.field}`) } }),
    },
  },
}))
const restore = reactive(ingest.useRemoveOverride({ mutation: { meta: { invalidates: affected } } }))
const form = useForm({
  defaultValues: { value: '' },
  onSubmit: ({ value: { value: text } }) => {
    const field = editing.value
    if (!field) return
    const value = field === 'domain' ? text.trim() : text.split('\n').map((line) => line.trim()).filter(Boolean)
    save.mutate({ skill: key.value, field, data: { value } }, {
      onSuccess: () => (editing.value = null),
      onError: (error) => form.setErrorMap({ onSubmit: { fields: violations(error) } }),
    })
  },
})
const draft = form.useStore((state) => state.values.value)

function edit(field: Field) {
  form.reset({ value: list(detail.value?.overrides[field] ?? current.value?.effective[field]).join('\n') })
  save.reset()
  editing.value = field
}

function reset(field: Field) {
  const previous = detail.value?.overrides[field]
  if (previous === undefined) return
  restore.mutate(
    { skill: key.value, field },
    {
      onSuccess: () =>
        toast.success(t('skill.restored', { field: t(`field.${field}`) }), {
          action: { label: t('ui.undo'), onClick: () => save.mutate({ skill: key.value, field, data: { value: previous } }) },
        }),
    },
  )
}

const conflicts = computed(() => (latest.value?.conflicts ?? []).map((field) => t(`field.${field}`)).join(t('ui.separator')))
const lines = computed(() => draft.value.split('\n').filter((line) => line.trim()).length)
</script>

<template>
  <div class="flex flex-col gap-4">
    <Alert v-if="latest?.conflicts.length">
      <TriangleAlert />
      <AlertTitle>{{ t('skill.conflict') }}</AlertTitle>
      <AlertDescription>
        {{ t('skill.conflictNote', { version: label(latest), fields: conflicts }) }}
        <Link to="/skills/$skill/versions/$version" :params="{ skill: path, version: latest.id }" class="font-medium text-primary hover:underline">
          {{ t('skill.review') }}
        </Link>
      </AlertDescription>
    </Alert>
    <Panel :title="t('skill.tabs.overrides')" :description="t('skill.overrideNote')">
      <div class="divide-y">
        <div class="hidden grid-cols-[7rem_1fr_1fr_10rem] gap-4 pb-2 text-xs text-muted-foreground lg:grid">
          <span>{{ t('version.field') }}</span>
          <span>{{ t('skill.generated') }}</span>
          <span>{{ t('skill.override') }}</span>
          <span />
        </div>
        <div v-for="field in fields" :key="field" class="grid gap-x-4 gap-y-2 py-3.5 last:pb-0 lg:grid-cols-[7rem_1fr_1fr_10rem]">
          <span class="flex flex-col items-start gap-1 font-medium">
            {{ t(`field.${field}`) }}
            <Badge v-if="latest?.conflicts.includes(field)" variant="orange">
              {{ t('version.conflict') }}
            </Badge>
          </span>
          <div class="min-w-0">
            <ul v-if="field === 'requires'" class="space-y-1.5">
              <li v-for="item in generated?.requires" :key="item.ref" class="flex items-center gap-2">
                <Uri v-if="item.uri" :uri="item.uri" />
                <span v-else class="text-muted-foreground">{{ item.ref }}</span>
                <Enum kind="basis" :value="item.from" :title="item.from === 'model' ? t('skill.recheck') : undefined" />
              </li>
              <li v-if="!generated?.requires.length" class="text-muted-foreground">
                {{ t('ui.none') }}
              </li>
            </ul>
            <span v-else-if="field === 'domain'">{{ generated?.domain || t('ui.none') }}</span>
            <span v-else-if="field === 'tags'" class="flex flex-wrap gap-1">
              <Badge v-for="value in generated?.tags" :key="value" variant="gray">{{ value }}</Badge>
            </span>
            <ul v-else class="space-y-1 text-[13px]">
              <li v-for="value in generated?.questions" :key="value" class="truncate">
                {{ value }}
              </li>
            </ul>
          </div>
          <div class="min-w-0">
            <span v-if="!overridden(field)" class="text-muted-foreground">{{ t('skill.unset') }}</span>
            <span v-else class="flex flex-wrap gap-1">
              <Badge v-for="value in list(detail?.overrides[field])" :key="value" variant="blue">{{ value }}</Badge>
              <span v-if="!list(detail?.overrides[field]).length" class="text-muted-foreground">{{ t('skill.emptied') }}</span>
            </span>
          </div>
          <div class="flex items-start gap-1.5 lg:justify-end">
            <Button variant="outline" size="xs" @click="edit(field)">
              <Pencil />
              {{ t('skill.fix') }}
            </Button>
            <Button v-if="overridden(field)" variant="ghost" size="xs" :disabled="restore.isPending" @click="reset(field)">
              {{ t('skill.reset') }}
            </Button>
          </div>
        </div>
      </div>
    </Panel>

    <Modal
      :open="editing !== null"
      :title="t('skill.edit', { field: editing ? t(`field.${editing}`) : '' })"
      :description="t('skill.editNote')"
      :action="t('ui.save')"
      :busy="save.isPending"
      :disabled="editing === 'domain' && !draft.trim()"
      @update:open="editing = null"
      @submit="form.handleSubmit()"
    >
      <form.Field v-slot="{ field }" name="value">
        <div class="grid gap-2">
          <Input
            v-if="editing === 'domain'"
            :model-value="field.state.value"
            class="shadow-none"
            :aria-invalid="field.state.meta.errors.length > 0"
            :aria-label="t('field.domain')"
            @update:model-value="(value) => field.handleChange(String(value))"
          />
          <Textarea
            v-else
            :model-value="field.state.value"
            rows="8"
            class="font-mono text-[13px] shadow-none"
            :aria-invalid="field.state.meta.errors.length > 0"
            :aria-label="editing ? t(`field.${editing}`) : ''"
            @update:model-value="(value) => field.handleChange(String(value))"
          />
          <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
          <FieldDescription v-else-if="editing !== 'domain'">
            {{ t('skill.lines', { n: lines }) }}
          </FieldDescription>
        </div>
      </form.Field>
    </Modal>
  </div>
</template>
