<script setup lang="ts">
import type { ApiError } from '@skillroute/queries'
import { Building2, CircleAlert, MailOpen, RotateCw, ShieldCheck } from '@lucide/vue'
import * as models from '@skillroute/models'
import { ingest } from '@skillroute/queries'
import { Alert, AlertDescription, Button, Field, FieldDescription, FieldError, FieldLabel, Input, Skeleton } from '@skillroute/shadcn'

const { t, locale } = useI18n()
const route = useRoute()
const reason = useReason()
const { data: session } = await auth.useSession(useFetch)
const tenants = ref<models.ingest.Tenants['tenants']>()
const installed = ref(true)
const pending = ref(false)
const failure = ref('')
const draft = reactive<models.ingest.TenantDraft>({ name: '', slug: '' })

if (!session.value) await navigateTo({ path: '/signin', query: route.query })

const active = computed(() => tenants.value?.filter((tenant) => tenant.status === 'active') ?? [])
const invited = computed(() => tenants.value?.filter((tenant) => tenant.status === 'invited') ?? [])
const options = () => ({ headers: { 'Accept-Language': locale.value } })

async function attempt(action: () => Promise<void>) {
  failure.value = ''
  pending.value = true
  try {
    await action()
  }
  catch (error) {
    failure.value = (error as ApiError).info?.detail || (error as Error).message || t('ui.failed')
  }
  pending.value = false
}

async function choose(tenant: number) {
  await ingest.selectTenant(tenant, options())
  const { error } = await auth.$fetch('/tenant', { method: 'POST', body: { tenant: String(tenant) } })
  if (error) throw new Error(reason(error))
  const { data } = await auth.oauth2.continue({ postLogin: true })
  if (data && 'url' in data && typeof data.url === 'string') window.location.assign(data.url)
  else proceed(data)
}

const create = () => attempt(async () => {
  const tenant = await ingest.createTenant({ name: draft.name.trim(), slug: draft.slug.trim() }, options())
  await choose(tenant.id)
})

const load = () => attempt(async () => {
  const found = await ingest.listTenants(options())
  installed.value = found.installed
  tenants.value = found.tenants
  if (active.value.length === 1 && invited.value.length === 0) await choose(active.value[0]!.id)
})

onMounted(load)
</script>

<template>
  <Frame :icon="Building2" :title="t('auth.select.title')" :detail="t('auth.select.detail')">
    <template #action>
      <span class="text-xs text-muted-foreground">{{ session?.user.email }}</span>
    </template>
    <template v-if="!tenants">
      <Alert v-if="failure && !pending" variant="destructive">
        <CircleAlert />
        <AlertDescription>{{ failure }}</AlertDescription>
        <Button variant="outline" size="sm" class="col-start-2 mt-2 justify-self-start" @click="load">
          <RotateCw />
          {{ t('ui.retry') }}
        </Button>
      </Alert>
      <Skeleton v-else class="h-28 w-full" />
    </template>
    <div v-else class="flex flex-col gap-4">
      <div v-if="active.length" class="flex flex-col gap-2">
        <Button v-for="tenant in active" :key="tenant.id" variant="outline" class="h-11 w-full justify-between rounded-xl" :disabled="pending" @click="attempt(() => choose(tenant.id))">
          <span class="font-medium">{{ tenant.name }}</span>
          <span class="text-xs text-muted-foreground">{{ tenant.slug }}</span>
        </Button>
      </div>
      <div v-if="invited.length" class="flex flex-col gap-2">
        <span class="text-xs font-medium text-muted-foreground">{{ t('auth.select.invited') }}</span>
        <Button v-for="tenant in invited" :key="tenant.id" variant="outline" class="h-11 w-full justify-between rounded-xl" :disabled="pending" @click="attempt(() => choose(tenant.id))">
          <span class="flex items-center gap-2 font-medium"><MailOpen class="size-4" />{{ tenant.name }}</span>
          <span class="text-xs text-primary">{{ t('auth.select.accept') }}</span>
        </Button>
      </div>
      <p v-if="!active.length && !invited.length" class="text-sm text-muted-foreground">
        {{ t('auth.select.empty') }}
      </p>
      <form class="flex flex-col gap-3 border-t pt-4" @submit.prevent="create">
        <span class="text-sm font-medium">{{ t('auth.select.create.title') }}</span>
        <Field>
          <FieldLabel for="name">{{ t('auth.select.create.name') }}</FieldLabel>
          <Input id="name" v-model="draft.name" required :maxlength="models.ingest.tenantDraftNameMax" />
        </Field>
        <Field>
          <FieldLabel for="slug">{{ t('auth.select.create.slug') }}</FieldLabel>
          <Input id="slug" v-model="draft.slug" required :maxlength="models.ingest.tenantDraftSlugMax" :pattern="models.ingest.tenantDraftSlugRegExp.source" />
          <FieldDescription>{{ t('ui.slug') }}</FieldDescription>
        </Field>
        <Alert v-if="!installed" variant="info">
          <ShieldCheck />
          <AlertDescription>{{ t('auth.select.create.first') }}</AlertDescription>
        </Alert>
        <Action :pending="pending">
          {{ t('auth.select.create.submit') }}
        </Action>
      </form>
      <FieldError v-if="failure">
        {{ failure }}
      </FieldError>
    </div>
  </Frame>
</template>
