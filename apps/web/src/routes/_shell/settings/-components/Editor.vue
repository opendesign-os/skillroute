<script setup lang="ts">
import * as models from '@skillroute/models'
import { ingest, violations } from '@skillroute/queries'
import { Button, Field, FieldError, Input, Spinner, Textarea } from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { computed, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'

const props = defineProps<{
  node: string
  name: string
  label: string
  schema: { type?: string; minimum?: number; maximum?: number }
  value: unknown
  disabled: boolean
}>()

const { t, n } = useI18n()

const text = (value: unknown) => (Array.isArray(value) ? value.join('\n') : String(value ?? ''))
const lines = (value: string) => value.split('\n').map((line) => line.trim()).filter(Boolean)
const list = props.schema.type === 'array'
const lowest = props.schema.minimum ?? Number.MIN_SAFE_INTEGER
const highest = props.schema.maximum ?? Number.MAX_SAFE_INTEGER
const range = { error: () => t('settings.range', { min: n(lowest, 'integer'), max: n(highest, 'integer') }) }

const Setting = models.ingest.PutSettingBody.extend({
  value: list
    ? z.string().trim().min(1, { error: () => t('ui.required') })
    : z
        .string()
        .trim()
        .regex(/^-?\d+$/, { error: () => t('settings.integer') })
        .pipe(z.coerce.number<string>().int(range).min(lowest, range).max(highest, range)),
})

const save = reactive(ingest.usePutSetting({ mutation: { meta: { invalidates: [['nodes'], ['bindings']], success: { key: 'settings.saved', params: { name: props.label } } } } }))

const form = useForm({
  defaultValues: { value: text(props.value) },
  validators: { onChange: Setting },
  onSubmit: ({ value }) =>
    save.mutate({ node: props.node, name: props.name, data: { value: list ? lines(value.value) : Number(value.value) } }, { onError: (error) => form.setErrorMap({ onSubmit: { fields: violations(error) } }) }),
})
const draft = form.useSelector((state) => state.values.value)
const ready = form.useSelector((state) => state.canSubmit)
const changed = computed(() => draft.value !== text(props.value))

watch(() => text(props.value), (value) => form.reset({ value }))
</script>

<template>
  <form class="contents" @submit.prevent="form.handleSubmit()">
    <form.Field v-slot="{ field }" name="value">
      <Field class="w-auto gap-1.5" :data-invalid="field.state.meta.errors.length > 0 || undefined">
        <div class="flex items-start gap-2">
          <Textarea
            v-if="list"
            :model-value="field.state.value"
            rows="3"
            class="w-72 font-mono text-xs"
            :disabled="disabled"
            :aria-label="label"
            :aria-invalid="field.state.meta.errors.length > 0 || undefined"
            @update:model-value="(value) => field.handleChange(String(value))"
            @blur="field.handleBlur"
          />
          <Input
            v-else
            type="number"
            :min="schema.minimum"
            :max="schema.maximum"
            :model-value="field.state.value"
            class="w-28"
            :disabled="disabled"
            :aria-label="label"
            :aria-invalid="field.state.meta.errors.length > 0 || undefined"
            @update:model-value="(value) => field.handleChange(String(value))"
            @blur="field.handleBlur"
          />
          <Button v-if="changed" type="submit" size="sm" :disabled="!ready || save.isPending">
            <Spinner v-if="save.isPending" />
            {{ t('ui.save') }}
          </Button>
        </div>
        <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" class="text-right" />
      </Field>
    </form.Field>
  </form>
</template>
