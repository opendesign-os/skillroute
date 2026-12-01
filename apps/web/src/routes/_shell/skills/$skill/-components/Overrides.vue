<script setup lang="ts">
import type { Field } from '@skillroute/models'
import { Pencil, TriangleAlert } from '@lucide/vue'
import { Panel, Tag } from '@skillroute/components'
import { invalid } from '@skillroute/queries'
import { Alert, AlertDescription, AlertTitle } from '@skillroute/shadcn/components/alert'
import { Button } from '@skillroute/shadcn/components/button'
import { FieldDescription, FieldError } from '@skillroute/shadcn/components/field'
import { Input } from '@skillroute/shadcn/components/input'
import { Textarea } from '@skillroute/shadcn/components/textarea'
import { useMutation } from '@tanstack/vue-query'
import { Link } from '@tanstack/vue-router'
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import Modal from '../../../../../components/Modal.vue'
import Uri from '../../../../../components/Uri.vue'
import { bases, versionOf } from '../../../../../display'
import { annotations, detailOfVersion, effectiveOf } from '../../../../../samples'
import { store } from '../../../../../store'
import { fields, list, useSkill } from './skill'

const props = defineProps<{ skill: string }>()

const { t } = useI18n()
const { path, detail, versions } = useSkill(() => props.skill)

const latest = computed(() => (versions.value[0] ? detailOfVersion(path.value, versions.value[0].id) : undefined))
const generated = computed(() => annotations[path.value])
const overridden = (field: Field) => detail.value?.overrides[field] !== undefined

const editing = ref<Field | null>(null)
const draft = ref('')
const save = reactive(useMutation({ mutationFn: store.skills.override }))
const restore = reactive(useMutation({ mutationFn: store.skills.restore }))

function edit(field: Field) {
  draft.value = list(detail.value?.overrides[field] ?? effectiveOf(path.value)[field]).join('\n')
  save.reset()
  editing.value = field
}

function submit() {
  const field = editing.value
  if (!field) return
  const value = field === 'domain' ? draft.value.trim() : draft.value.split('\n').map((line) => line.trim()).filter(Boolean)
  save.mutate(
    { skill: path.value, field, value },
    {
      onSuccess: () => {
        toast.success(t('skill.saved', { field: t(`field.${field}`) }))
        editing.value = null
      },
    },
  )
}

function reset(field: Field) {
  const previous = detail.value?.overrides[field]
  if (previous === undefined) return
  restore.mutate(
    { skill: path.value, field },
    {
      onSuccess: () =>
        toast.success(t('skill.restored', { field: t(`field.${field}`) }), {
          action: { label: t('ui.undo'), onClick: () => save.mutate({ skill: path.value, field, value: previous }) },
        }),
    },
  )
}

const lines = computed(() => draft.value.split('\n').filter((line) => line.trim()).length)
</script>

<template>
  <div class="flex flex-col gap-4">
    <Alert v-if="latest?.conflicts.length">
      <TriangleAlert />
      <AlertTitle>{{ t('skill.conflict') }}</AlertTitle>
      <AlertDescription>
        {{ t('skill.conflictDetail', { version: versionOf(latest) }) }}
        <Link to="/skills/$skill/versions/$version" :params="{ skill: path, version: versionOf(latest) }" class="font-medium text-primary hover:underline">
          {{ t('skill.review') }}
        </Link>
      </AlertDescription>
    </Alert>
    <Panel :title="t('skill.tabs.overrides')">
      <template #actions>
        <span class="text-xs text-muted-foreground">{{ t('skill.overrideNote', { model: latest?.annotation?.model ?? '' }) }}</span>
      </template>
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
            <Tag v-if="latest?.conflicts.includes(field)" tone="orange">
              {{ t('version.conflict') }}
            </Tag>
          </span>
          <div class="min-w-0">
            <ul v-if="field === 'requires'" class="space-y-1.5">
              <li v-for="item in generated?.requires" :key="item.ref" class="flex items-center gap-2">
                <Uri v-if="item.uri" :uri="item.uri" />
                <span v-else class="text-muted-foreground">{{ item.ref }}</span>
                <Tag :tone="bases[item.from]" :title="item.from === 'model' ? t('skill.recheck') : undefined">
                  {{ t(`basis.${item.from}`) }}
                </Tag>
              </li>
              <li v-if="!generated?.requires.length" class="text-muted-foreground">
                {{ t('ui.none') }}
              </li>
            </ul>
            <span v-else-if="field === 'domain'">{{ generated?.domain }}</span>
            <span v-else-if="field === 'tags'" class="flex flex-wrap gap-1">
              <Tag v-for="value in generated?.tags" :key="value">{{ value }}</Tag>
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
              <Tag v-for="value in list(detail?.overrides[field])" :key="value" tone="blue">{{ value }}</Tag>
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
      @submit="submit"
    >
      <div class="grid gap-2">
        <Input v-if="editing === 'domain'" v-model="draft" class="shadow-none" :aria-invalid="!!invalid(save.error)['body.value']" :aria-label="t('field.domain')" />
        <Textarea v-else v-model="draft" rows="8" class="font-mono text-[13px] shadow-none" :aria-label="editing ? t(`field.${editing}`) : ''" />
        <FieldError v-if="invalid(save.error)['body.value']" :errors="[invalid(save.error)['body.value']]" />
        <FieldDescription v-else-if="editing !== 'domain'">
          {{ t('skill.lines', { n: lines }) }}
        </FieldDescription>
      </div>
    </Modal>
  </div>
</template>
