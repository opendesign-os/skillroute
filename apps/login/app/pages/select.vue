<script setup lang="ts">
import { Building2, MailOpen } from '@lucide/vue'
import { Button, Field, FieldDescription, FieldError, FieldLabel, Input, Skeleton } from '@skillroute/shadcn'

interface Tenant {
  id: number
  name: string
  slug: string
  status: 'invited' | 'active'
}

const { t, locale } = useI18n()
const route = useRoute()
const reason = useReason()
const { data: session } = await auth.useSession(useFetch)
const tenants = ref<Tenant[]>()
const installed = ref(true)
const pending = ref(false)
const failure = ref('')
const draft = reactive({ name: '', slug: '', token: '' })

if (!session.value) await navigateTo({ path: '/signin', query: route.query })

const active = computed(() => tenants.value?.filter((tenant) => tenant.status === 'active') ?? [])
const invited = computed(() => tenants.value?.filter((tenant) => tenant.status === 'invited') ?? [])

async function call<T>(path: string, method = 'GET', body?: object): Promise<T> {
  const response = await fetch(path, {
    method,
    headers: { 'Accept-Language': locale.value, ...(body ? { 'Content-Type': 'application/json' } : {}) },
    body: body ? JSON.stringify(body) : undefined,
  })
  const data = await response.json().catch(() => ({}))
  if (!response.ok) throw new Error(typeof data.detail === 'string' ? data.detail : t('ui.failed'))
  return data as T
}

async function attempt(action: () => Promise<void>) {
  failure.value = ''
  pending.value = true
  try {
    await action()
  }
  catch (error) {
    failure.value = error instanceof Error ? error.message : t('ui.failed')
  }
  pending.value = false
}

async function choose(tenant: number) {
  await call(`/tenants/${tenant}/select`, 'POST')
  const { error } = await auth.$fetch('/tenant', { method: 'POST', body: { tenant: String(tenant) } })
  if (error) throw new Error(reason(error))
  const { data } = await auth.oauth2.continue({ postLogin: true })
  if (data && 'url' in data && typeof data.url === 'string') window.location.assign(data.url)
  else proceed(data)
}

const create = () => attempt(async () => {
  const tenant = await call<Tenant>('/tenants', 'POST', { name: draft.name, slug: draft.slug, ...(installed.value ? {} : { token: draft.token }) })
  await choose(tenant.id)
})

onMounted(() => attempt(async () => {
  const found = await call<{ installed: boolean, tenants: Tenant[] }>('/tenants')
  installed.value = found.installed
  tenants.value = found.tenants
  if (active.value.length === 1 && invited.value.length === 0) await choose(active.value[0]!.id)
}))
</script>

<template>
  <Frame :icon="Building2" :title="t('auth.select.title')" :detail="t('auth.select.detail')">
    <template #action>
      <span class="text-xs text-muted-foreground">{{ session?.user.email }}</span>
    </template>
    <Skeleton v-if="!tenants" class="h-28 w-full" />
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
          <Input id="name" v-model="draft.name" required maxlength="200" />
        </Field>
        <Field>
          <FieldLabel for="slug">{{ t('auth.select.create.slug') }}</FieldLabel>
          <Input id="slug" v-model="draft.slug" required maxlength="64" pattern="[a-z0-9]+(-[a-z0-9]+)*" />
          <FieldDescription>{{ t('auth.select.create.hint') }}</FieldDescription>
        </Field>
        <Field v-if="!installed">
          <FieldLabel for="token">{{ t('auth.select.create.token') }}</FieldLabel>
          <Input id="token" v-model="draft.token" required autocomplete="off" />
          <FieldDescription>{{ t('auth.select.create.install') }}</FieldDescription>
        </Field>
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
