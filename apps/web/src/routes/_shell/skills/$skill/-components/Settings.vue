<script setup lang="ts">
import { CircleCheck, CircleOff, Trash2 } from '@lucide/vue'
import { Panel } from '@skillroute/components'
import * as models from '@skillroute/models'
import { ingest, violations } from '@skillroute/queries'
import { Button, Field, FieldContent, FieldDescription, FieldError, FieldLabel, Input, Item, ItemActions, ItemContent, ItemDescription, ItemMedia, ItemTitle, Spinner, Switch } from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Confirm } from '../../../../../components'
import { absolute, affected, isUri, short } from '../../../../../utils'
import { useSkill } from './skill'

const props = defineProps<{ skill: string }>()

const emit = defineEmits<{ remove: [] }>()

const { t } = useI18n()
const { path, key, detail } = useSkill(() => props.skill)

const update = reactive(ingest.useUpdateSkill({
  mutation: {
    meta: {
      invalidates: affected,
      success: (_result: unknown, { data }: { data: { listed?: boolean; status?: string } }) => {
        if (data.status === 'deprecated') return { key: 'skill.settings.deprecated' }
        if (data.status === 'active') return { key: 'skill.settings.reactivated' }
        return { key: data.listed ? 'skill.settings.shown' : 'skill.settings.hidden' }
      },
    },
  },
}))
const deprecating = ref(false)
const form = useForm({
  defaultValues: { successor: detail.value?.successor ? short(detail.value.successor) : '' },
  validators: { onSubmit: models.ingest.UpdateSkillBody.pick({ successor: true }).required() },
  onSubmit: ({ value }) => {
    const target = value.successor.trim()
    update.mutate({ skill: key.value, data: { status: 'deprecated', successor: target ? absolute(target) : undefined } }, {
      onError: (error) => form.setErrorMap({ onSubmit: { fields: violations(error) } }),
      onSettled: () => (deprecating.value = false),
    })
  },
})
const ready = form.useSelector((state) => state.canSubmit)
const malformed = ({ value }: { value: string }) => (value.trim() && !isUri(value) ? t('skill.settings.malformed') : undefined)

function list(listed: boolean) {
  update.mutate({ skill: key.value, data: { listed } })
}

function reactivate() {
  update.mutate({ skill: key.value, data: { status: 'active', successor: '' } })
}
</script>

<template>
  <div v-if="detail" class="flex flex-col gap-4">
    <Panel :title="t('skill.settings.listed')">
      <Field orientation="horizontal">
        <FieldContent>
          <FieldLabel for="listed">
            {{ t('skill.settings.listed') }}
          </FieldLabel>
          <FieldDescription>{{ t('skill.settings.listedNote') }}</FieldDescription>
        </FieldContent>
        <Switch id="listed" :model-value="detail.listed" :disabled="update.isPending" @update:model-value="list" />
      </Field>
    </Panel>

    <Item v-if="detail.status === 'active'" variant="outline" class="flex-wrap items-start border-bad/25 bg-card">
      <ItemMedia class="grid size-9 place-items-center rounded-full bg-bad/10 text-bad">
        <CircleOff class="size-4" />
      </ItemMedia>
      <ItemContent>
        <ItemTitle class="text-[15px] font-semibold">
          {{ t('skill.settings.deprecate') }}
        </ItemTitle>
        <ItemDescription>{{ t('skill.settings.deprecateNote') }}</ItemDescription>
      </ItemContent>
      <ItemActions class="items-start">
        <form.Field v-slot="{ field }" name="successor" :validators="{ onChange: malformed }">
          <Field class="w-64" :data-invalid="field.state.meta.errors.length > 0 || undefined">
            <Input
              :model-value="field.state.value"
              class="h-8 text-[13px] shadow-none"
              :placeholder="t('skill.settings.successorHint')"
              :aria-label="t('skill.settings.successor')"
              :aria-invalid="field.state.meta.errors.length > 0"
              @update:model-value="(value) => field.handleChange(String(value))"
              @blur="field.handleBlur"
            />
            <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
          </Field>
        </form.Field>
        <Button variant="outline" size="sm" class="border-bad/30 text-bad hover:bg-bad/5 hover:text-bad" :disabled="!ready" @click="deprecating = true">
          {{ t('skill.settings.deprecate') }}
        </Button>
      </ItemActions>
    </Item>
    <Item v-else variant="outline" class="bg-card">
      <ItemMedia class="grid size-9 place-items-center rounded-full bg-good/10 text-good">
        <CircleCheck class="size-4" />
      </ItemMedia>
      <ItemContent>
        <ItemTitle class="text-[15px] font-semibold">
          {{ t('skill.settings.reactivate') }}
        </ItemTitle>
        <ItemDescription>{{ t('skill.settings.reactivateNote') }}</ItemDescription>
      </ItemContent>
      <ItemActions>
        <Button variant="outline" size="sm" :disabled="update.isPending" @click="reactivate">
          <Spinner v-if="update.isPending" />
          {{ t('skill.settings.reactivate') }}
        </Button>
      </ItemActions>
    </Item>

    <Item variant="outline" class="flex-wrap border-bad/25 bg-card">
      <ItemMedia class="grid size-9 place-items-center rounded-full bg-bad/10 text-bad">
        <Trash2 class="size-4" />
      </ItemMedia>
      <ItemContent>
        <ItemTitle class="text-[15px] font-semibold">
          {{ t('skill.remove.title') }}
        </ItemTitle>
        <ItemDescription>{{ t('skill.remove.note') }}</ItemDescription>
      </ItemContent>
      <ItemActions>
        <Button variant="destructive" size="sm" @click="emit('remove')">
          {{ t('skill.remove.title') }}
        </Button>
      </ItemActions>
    </Item>

    <Confirm
      v-model:open="deprecating"
      :title="t('skill.settings.confirm', { uri: path })"
      :description="t('skill.settings.confirmNote')"
      :action="t('skill.settings.deprecate')"
      :busy="update.isPending"
      @confirm="form.handleSubmit()"
    />
  </div>
</template>
