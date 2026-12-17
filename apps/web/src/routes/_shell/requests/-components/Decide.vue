<script setup lang="ts">
import type * as models from '@skillroute/models'
import { Picker } from '@skillroute/components'
import { useOptions, useTime } from '@skillroute/composables'
import { ingest } from '@skillroute/queries'
import { Button, Field, FieldDescription, FieldError, FieldLabel, Input, Sheet, SheetContent, SheetDescription, SheetFooter, SheetHeader, SheetTitle, Spinner, Textarea } from '@skillroute/shadcn'
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDirectory, useMe } from '../../../../composables'
import { affected } from '../../../../utils'
import { details, useRequestText } from './request'

const request = defineModel<models.ingest.Request | null>('request', { required: true })

const { t } = useI18n()
const time = useTime()
const { name, groups } = useDirectory()
const { tenant } = useMe()
const { object, content } = useRequestText()
const tiers = useOptions('tier', ['optional', 'enabled', 'required'] as const)

const principals = computed(() => [
  { value: `node:${tenant.value?.id ?? ''}`, label: t('availability.tenant') },
  ...(groups.data.value?.groups ?? []).map((group) => ({ value: `group:${group.id}`, label: group.name })),
])

const days = ref(30)
const principal = ref('')
const tier = ref<'optional' | 'enabled' | 'required'>('optional')
const comment = ref('')
const missing = ref(false)

watch(request, (value) => {
  if (!value) return
  days.value = details(value).days ?? 30
  principal.value = `node:${tenant.value?.id ?? ''}`
  tier.value = 'optional'
  comment.value = ''
  missing.value = false
})

const meta = { invalidates: [['requests'], ...affected] }
const approve = reactive(ingest.useApproveRequest({ mutation: { meta: { ...meta, success: { key: 'requests.approved' } } } }))
const reject = reactive(ingest.useRejectRequest({ mutation: { meta: { ...meta, success: { key: 'requests.rejected' } } } }))
const busy = computed(() => approve.isPending || reject.isPending)
const close = { onSuccess: () => (request.value = null) }

function allow() {
  const found = request.value
  if (!found) return
  const choice = found.type === 'iam.access' ? { days: days.value } : { principal: principal.value, tier: tier.value }
  approve.mutate({ request: found.id, data: { comment: comment.value.trim() || undefined, details: choice } }, close)
}

function deny() {
  const found = request.value
  if (!found) return
  missing.value = !comment.value.trim()
  if (!missing.value) reject.mutate({ request: found.id, data: { comment: comment.value.trim() } }, close)
}
</script>

<template>
  <Sheet :open="request !== null" @update:open="(open) => !open && !busy && (request = null)">
    <SheetContent class="w-full gap-0 sm:max-w-md">
      <SheetHeader class="border-b">
        <SheetTitle>{{ request ? t('requests.sheet', { type: t(`request.${request.type}`), member: name(request.member_id) }) : '' }}</SheetTitle>
        <SheetDescription>{{ request ? t('requests.sheetNote', { time: time(request.created_at), object: object(request) }) : '' }}</SheetDescription>
      </SheetHeader>
      <div v-if="request" class="flex-1 space-y-5 overflow-y-auto p-4">
        <dl class="grid grid-cols-[5rem_1fr] gap-x-3 gap-y-2 text-[13px]">
          <dt class="text-muted-foreground">{{ t('requests.object') }}</dt>
          <dd class="break-all">{{ object(request) }}</dd>
          <dt class="text-muted-foreground">{{ t('requests.content') }}</dt>
          <dd>{{ content(request) || t('ui.none') }}</dd>
          <dt class="text-muted-foreground">{{ t('requests.reason') }}</dt>
          <dd class="whitespace-pre-wrap">{{ request.reason || t('ui.none') }}</dd>
        </dl>
        <Field v-if="request.type === 'iam.access'">
          <FieldLabel for="days">
            {{ t('apply.days') }}
          </FieldLabel>
          <Input id="days" v-model.number="days" type="number" min="1" :max="details(request).days ?? 90" class="w-32 shadow-none" />
          <FieldDescription>{{ t('requests.shorten') }}</FieldDescription>
        </Field>
        <template v-else>
          <Field>
            <FieldLabel for="principal">
              {{ t('requests.principal') }}
            </FieldLabel>
            <Picker id="principal" v-model="principal" :options="principals" :label="t('requests.principal')" class="w-full" />
          </Field>
          <Field>
            <FieldLabel for="tier">
              {{ t('term.tier') }}
            </FieldLabel>
            <Picker id="tier" v-model="tier" :options="tiers" :label="t('term.tier')" class="w-full" />
            <FieldDescription>{{ t('requests.tierNote') }}</FieldDescription>
          </Field>
        </template>
        <Field :data-invalid="missing || undefined">
          <FieldLabel for="comment">
            {{ t('reviews.comment') }}
          </FieldLabel>
          <Textarea id="comment" v-model="comment" rows="3" maxlength="2000" class="shadow-none" :aria-invalid="missing" />
          <FieldError v-if="missing" :errors="[t('reviews.required')]" />
          <FieldDescription v-else>
            {{ t('reviews.commentHint') }}
          </FieldDescription>
        </Field>
      </div>
      <SheetFooter class="flex-row justify-end border-t">
        <Button variant="outline" :disabled="busy" @click="deny">
          {{ t('reviews.reject') }}
        </Button>
        <Button :disabled="busy" @click="allow">
          <Spinner v-if="approve.isPending" />
          {{ t('reviews.approve') }}
        </Button>
      </SheetFooter>
    </SheetContent>
  </Sheet>
</template>
