<script setup lang="ts">
import { CircleCheck, CircleX, MonitorSmartphone, TriangleAlert } from '@lucide/vue'
import { Button, Field, FieldError, FieldLabel, Input } from '@skillroute/shadcn'

const { t } = useI18n()
const route = useRoute()
const url = useRequestURL()
const { pending, failure, run } = useRequest()
const { data: session } = await auth.useSession(useFetch)
const code = ref(typeof route.query.user_code === 'string' ? route.query.user_code : '')
const step = ref<'code' | 'review' | 'approved' | 'denied'>('code')
const grant = ref<{ client: string, name?: string, scopes: string[], resources: string[] }>()

if (!session.value) await navigateTo({ path: '/signin', query: { callbackURL: url.pathname + url.search } })

async function lookup() {
  const { data } = await run(() => auth.device({ query: { user_code: code.value } }))
  if (!data) return
  if (data.status !== 'pending') {
    failure.value = t('auth.device.used')
    return
  }
  const client = data.client_id ?? ''
  const { data: details } = await auth.oauth2.publicClient({ query: { client_id: client } })
  grant.value = { client, name: details?.client_name, scopes: data.scope?.split(' ').filter(Boolean) ?? [], resources: [data.resource ?? []].flat() }
  step.value = 'review'
}

async function decide(approve: boolean) {
  const { error } = await run(() => (approve ? auth.device.approve({ userCode: code.value }) : auth.device.deny({ userCode: code.value })))
  if (!error) step.value = approve ? 'approved' : 'denied'
}
</script>

<template>
  <Frame v-if="step === 'approved'" :icon="CircleCheck" tone="green" :title="t('auth.device.approved.title')" :detail="t('auth.device.approved.detail')" />
  <Frame v-else-if="step === 'denied'" :icon="CircleX" :title="t('auth.device.denied.title')" :detail="t('auth.device.denied.detail')" />
  <Frame
    v-else
    :icon="MonitorSmartphone"
    :title="step === 'code' ? t('auth.device.title') : t('auth.device.review.title')"
    :detail="step === 'code' ? t('auth.device.detail') : t('auth.device.review.detail', { code: code.toUpperCase() })"
  >
    <template #action>
      <span class="text-xs text-muted-foreground">{{ session?.user.email }}</span>
    </template>
    <form class="flex flex-col gap-6" @submit.prevent="step === 'code' ? lookup() : decide(true)">
      <Field v-if="step === 'code'" class="gap-2">
        <FieldLabel for="code" class="text-xs">
          {{ t('auth.device.code') }}
        </FieldLabel>
        <Input id="code" v-model="code" class="h-9 font-mono uppercase tracking-widest" autocomplete="off" autocapitalize="characters" spellcheck="false" autofocus required />
      </Field>
      <Grant v-else-if="grant" :client="grant.client" :name="grant.name" :scopes="grant.scopes" :resources="grant.resources" />
      <p class="flex items-start gap-2 text-xs text-muted-foreground">
        <TriangleAlert class="mt-0.5 size-3.5 shrink-0 text-tone-orange-foreground" />
        {{ t('auth.device.warning') }}
      </p>
      <FieldError v-if="failure">
        {{ failure }}
      </FieldError>
      <div class="flex flex-col gap-3">
        <Action :pending="pending">
          {{ step === 'code' ? t('auth.next') : t('auth.device.approve') }}
        </Action>
        <Button v-if="step === 'review'" type="button" variant="outline" class="h-9 w-full rounded-full" :disabled="pending" @click="decide(false)">
          {{ t('auth.device.deny') }}
        </Button>
      </div>
    </form>
  </Frame>
</template>
