<script setup lang="ts">
import { Picker, Titlebar } from '@skillroute/components'
import { useLabel, useOptions, useTime } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { ingest, violations } from '@skillroute/queries'
import { Button, Field, FieldDescription, FieldError, FieldGroup, FieldLabel, Input, Sheet, SheetContent, SheetFooter, Spinner, Textarea } from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { computed, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { z } from 'zod'
import { useDirectory, useMe } from '../../../../composables'
import { affected } from '../../../../utils'
import { details, useRequestText } from './request'

type Decision = z.input<typeof Decision>

const request = defineModel<models.ingest.Request | null>('request', { required: true })

const { t } = useI18n()

const range = { error: () => t('apply.daysNote') }
const Decision = models.ingest.ApproveRequestBody.required({ comment: true }).extend({
  decision: models.ingest.ReviewVersionBody.shape.decision,
  details: z.object({ days: z.number().int(range).min(1, range).max(90, range), principal: z.string().min(1, { error: () => t('ui.required') }), tier: models.ingest.SetAvailabilityBody.shape.tier }),
})
const display = useLabel()
const time = useTime()
const { name, groups } = useDirectory()
const { tenant } = useMe()
const { object, content } = useRequestText()
const tiers = useOptions('tier', ['optional', 'enabled', 'required'] as const)

const principals = computed(() => [
  { value: `node:${tenant.value?.id ?? ''}`, label: t('availability.tenant') },
  ...(groups.data.value?.groups ?? []).map((group) => ({ value: `group:${group.id}`, label: group.name })),
])
const longest = computed(() => (request.value ? (details(request.value).days ?? 90) : 90))

const meta = { invalidates: [['requests'], ...affected] }
const approve = reactive(ingest.useApproveRequest({ mutation: { meta: { ...meta, success: { key: 'requests.approved' } } } }))
const reject = reactive(ingest.useRejectRequest({ mutation: { meta: { ...meta, success: { key: 'requests.rejected' } } } }))
const busy = computed(() => approve.isPending || reject.isPending)

const blank = (found: models.ingest.Request): Decision => ({
  decision: 'approved',
  comment: '',
  details: { days: details(found).days ?? 30, principal: `node:${tenant.value?.id ?? ''}`, tier: 'optional' },
})

const form = useForm({
  defaultValues: { decision: 'approved', comment: '', details: { days: 30, principal: '', tier: 'optional' } } as Decision,
  validators: { onSubmit: Decision },
  onSubmit: ({ value }) => {
    const found = request.value
    if (!found) return
    const comment = value.comment.trim() || undefined
    const done = { onSuccess: () => (request.value = null), onError: (error: unknown) => form.setErrorMap({ onSubmit: { fields: violations(error) } }) }
    if (value.decision === 'rejected') reject.mutate({ request: found.id, data: { comment } }, done)
    else approve.mutate({ request: found.id, data: { comment, details: found.type === 'iam.access' ? { days: value.details.days } : { principal: value.details.principal, tier: value.details.tier } } }, done)
  },
})

watch(request, (value) => {
  if (!value) return
  form.reset(blank(value))
  approve.reset()
  reject.reset()
})

function decide(decision: Decision['decision']) {
  form.setFieldValue('decision', decision)
  void form.handleSubmit()
}

const comment = ({ value }: { value: string }) => (form.getFieldValue('decision') === 'rejected' && !value.trim() ? t('reviews.required') : undefined)
const shorter = ({ value }: { value: number }) => (value > longest.value ? t('requests.shorten') : undefined)
</script>

<template>
  <Sheet :open="request !== null" @update:open="(open) => !open && !busy && (request = null)">
    <SheetContent class="w-full gap-0 sm:max-w-md" :show-close-button="false">
      <Titlebar :title="request ? t('requests.sheet', { type: display('request', request.type), member: name(request.member_id) }) : ''" :description="request ? t('requests.sheetNote', { time: time(request.created_at), object: object(request) }) : ''" />
      <div v-if="request" class="flex-1 space-y-5 overflow-y-auto p-4">
        <dl class="grid grid-cols-[5rem_1fr] gap-x-3 gap-y-2 text-[13px]">
          <dt class="text-muted-foreground">{{ t('requests.object') }}</dt>
          <dd class="break-all">{{ object(request) }}</dd>
          <dt class="text-muted-foreground">{{ t('requests.content') }}</dt>
          <dd>{{ content(request) || t('ui.none') }}</dd>
          <dt class="text-muted-foreground">{{ t('requests.reason') }}</dt>
          <dd class="whitespace-pre-wrap">{{ request.reason || t('ui.none') }}</dd>
        </dl>
        <FieldGroup>
          <form.Field v-if="request.type === 'iam.access'" v-slot="{ field }" name="details.days" :validators="{ onChange: shorter }">
            <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
              <FieldLabel for="days">
                {{ t('apply.days') }}
              </FieldLabel>
              <Input
                id="days"
                :model-value="field.state.value"
                type="number"
                min="1"
                :max="longest"
                class="w-32 shadow-none"
                :aria-invalid="field.state.meta.errors.length > 0"
                @update:model-value="(value) => field.handleChange(Number(value))"
                @blur="field.handleBlur"
              />
              <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
              <FieldDescription v-else>
                {{ t('requests.shorten') }}
              </FieldDescription>
            </Field>
          </form.Field>
          <template v-else>
            <form.Field v-slot="{ field }" name="details.principal">
              <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
                <FieldLabel for="principal">
                  {{ t('requests.principal') }}
                </FieldLabel>
                <Picker id="principal" :model-value="field.state.value" :options="principals" :label="t('requests.principal')" class="w-full" @update:model-value="field.handleChange" />
                <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
              </Field>
            </form.Field>
            <form.Field v-slot="{ field }" name="details.tier">
              <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
                <FieldLabel for="tier">
                  {{ t('term.tier') }}
                </FieldLabel>
                <Picker id="tier" :model-value="field.state.value" :options="tiers" :label="t('term.tier')" class="w-full" @update:model-value="field.handleChange" />
                <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
                <FieldDescription v-else>
                  {{ t('requests.tierNote') }}
                </FieldDescription>
              </Field>
            </form.Field>
          </template>
          <form.Field v-slot="{ field }" name="comment" :validators="{ onSubmit: comment }">
            <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
              <FieldLabel :for="field.name">
                {{ t('reviews.comment') }}
              </FieldLabel>
              <Textarea :id="field.name" :model-value="field.state.value" rows="3" maxlength="2000" class="shadow-none" :aria-invalid="field.state.meta.errors.length > 0" @update:model-value="(value) => field.handleChange(String(value))" @blur="field.handleBlur" />
              <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
              <FieldDescription v-else>
                {{ t('reviews.commentHint') }}
              </FieldDescription>
            </Field>
          </form.Field>
        </FieldGroup>
      </div>
      <SheetFooter class="flex-row justify-end border-t">
        <Button variant="outline" :disabled="busy" @click="decide('rejected')">
          <Spinner v-if="reject.isPending" />
          {{ t('reviews.reject') }}
        </Button>
        <Button :disabled="busy" @click="decide('approved')">
          <Spinner v-if="approve.isPending" />
          {{ t('reviews.approve') }}
        </Button>
      </SheetFooter>
    </SheetContent>
  </Sheet>
</template>
