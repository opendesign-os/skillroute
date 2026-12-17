<script setup lang="ts">
import { ShieldAlert } from '@lucide/vue'
import { Button, FieldError, Skeleton } from '@skillroute/shadcn'

const { t } = useI18n()
const route = useRoute()
const { pending, failure, run } = useRequest()
const query = new URLSearchParams(useRequestURL().search)
const id = query.get('client_id') ?? ''
const scopes = query.get('scope')?.split(' ').filter(Boolean) ?? []
const resources = query.getAll('resource')
const { data: session } = await auth.useSession(useFetch)
const client = ref<{ name?: string } | null>()

if (!session.value) await navigateTo({ path: '/signin', query: route.query })

onMounted(async () => {
  const { data } = await auth.oauth2.publicClientPrelogin({ client_id: id })
  client.value = data ? { name: data.client_name } : null
})

const decide = (accept: boolean) => run(() => auth.oauth2.consent({ accept }))
</script>

<template>
  <Frame v-if="client === null" :icon="ShieldAlert" tone="orange" :title="t('auth.consent.invalid.title')" :detail="t('auth.consent.invalid.detail')" />
  <Frame v-else :title="t('auth.consent.title')" :detail="t('auth.consent.detail')">
    <template #action>
      <span class="text-xs text-muted-foreground">{{ session?.user.email }}</span>
    </template>
    <Grant v-if="client" :client="id" :name="client.name" :scopes="scopes" :resources="resources" />
    <Skeleton v-else class="h-28 w-full" />
    <FieldError v-if="failure">
      {{ failure }}
    </FieldError>
    <form class="flex flex-col gap-3" @submit.prevent="decide(true)">
      <Action :pending="pending" :disabled="!client">
        {{ t('auth.consent.allow') }}
      </Action>
      <Button type="button" variant="outline" class="h-9 w-full rounded-full" :disabled="pending || !client" @click="decide(false)">
        {{ t('auth.consent.deny') }}
      </Button>
    </form>
  </Frame>
</template>
