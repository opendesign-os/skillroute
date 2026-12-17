<script setup lang="ts">
import { Lock } from '@lucide/vue'
import { Alert, AlertDescription, Separator } from '@skillroute/shadcn'

const { t } = useI18n()
const { data: session } = await auth.useSession(useFetch)
const { data: accounts } = useAsyncData('accounts', () => auth.listAccounts(), { server: false })
const credential = computed(() => accounts.value?.data?.some((account) => account.providerId === 'credential'))
const locked = computed(() => Boolean(session.value && 'impersonatedBy' in session.value.session && session.value.session.impersonatedBy))

if (!session.value) await navigateTo({ path: '/signin', query: { callbackURL: useRequestURL().pathname } })
</script>

<template>
  <Frame v-if="session" wide :title="t('auth.account.title')" :detail="t('auth.account.detail')">
    <template #action>
      <span class="text-xs text-muted-foreground">{{ session.user.email }}</span>
    </template>
    <Alert v-if="locked" variant="info">
      <Lock />
      <AlertDescription>{{ t('auth.account.locked') }}</AlertDescription>
    </Alert>
    <fieldset :disabled="locked" class="flex min-w-0 flex-col gap-8">
      <AccountProfile :name="session.user.name" :username="session.user.username" />
      <Separator />
      <AccountAddress :email="session.user.email" />
      <Separator />
      <AccountCredential :credential="credential" :email="session.user.email" />
      <Separator />
      <AccountFactor :enabled="session.user.twoFactorEnabled" :credential="credential" />
      <Separator />
      <AccountPasskeys />
      <Separator />
      <AccountSessions :current="session.session.token" />
    </fieldset>
  </Frame>
</template>
