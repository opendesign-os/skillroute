<script setup lang="ts">
import { Badge, Button, FieldError } from '@skillroute/shadcn'

defineProps<{ current: string }>()

const { t, d } = useI18n()
const reason = useReason()
const { pending, failure, run } = useRequest()
const { data: sessions, refresh } = useAsyncData('sessions', () => auth.listSessions(), { server: false })
const problem = computed(() => (sessions.value?.error ? reason(sessions.value.error) : failure.value))

async function revoke(token?: string) {
  const { error } = await run(() => (token ? auth.revokeSession({ token }) : auth.revokeOtherSessions()))
  if (!error) await refresh()
}
</script>

<template>
  <AccountSection :title="t('auth.account.sessions.title')" :detail="t('auth.account.sessions.detail')">
    <template #action>
      <Button type="button" variant="outline" size="sm" :disabled="pending || (sessions?.data?.length ?? 0) < 2" @click="revoke()">
        {{ t('auth.account.sessions.others') }}
      </Button>
    </template>
    <ul v-if="sessions?.data?.length" class="divide-y rounded-md border">
      <li v-for="session in sessions.data" :key="session.id" class="flex items-center justify-between gap-4 px-3 py-2">
        <div class="flex min-w-0 flex-col">
          <span class="truncate text-sm" :title="session.userAgent ?? undefined">{{ session.userAgent || t('auth.account.sessions.unknown') }}</span>
          <span class="text-xs text-muted-foreground">
            {{ [session.ipAddress, t('auth.account.sessions.active', { time: d(session.updatedAt, 'time') })].filter(Boolean).join(' · ') }}
          </span>
        </div>
        <Badge v-if="session.token === current" variant="green">
          {{ t('auth.account.sessions.current') }}
        </Badge>
        <Button v-else type="button" variant="ghost" size="sm" :disabled="pending" @click="revoke(session.token)">
          {{ t('auth.account.sessions.revoke') }}
        </Button>
      </li>
    </ul>
    <FieldError v-if="problem">
      {{ problem }}
      <NuxtLink v-if="sessions?.error?.code === 'SESSION_NOT_FRESH'" :to="{ path: '/signin', query: { callbackURL: '/auth/account' } }" class="font-medium underline underline-offset-4">
        {{ t('auth.account.renew') }}
      </NuxtLink>
    </FieldError>
  </AccountSection>
</template>
