<script setup lang="ts">
import { Fingerprint, Trash2 } from '@lucide/vue'
import { Button, FieldError } from '@skillroute/shadcn'

const { t, d } = useI18n()
const { pending, failure, run } = useRequest()
const passkeys = auth.useListPasskeys()
const stale = ref(false)

async function add() {
  const { error } = await run(() => auth.passkey.addPasskey())
  stale.value = Boolean(error && 'code' in error && error.code === 'SESSION_NOT_FRESH')
}

function remove(id: string) {
  return run(() => auth.passkey.deletePasskey({ id }))
}
</script>

<template>
  <AccountSection :title="t('auth.account.passkeys.title')" :detail="t('auth.account.passkeys.detail')">
    <template #action>
      <Button type="button" variant="outline" size="sm" :disabled="pending" @click="add">
        <Fingerprint />
        {{ t('auth.account.passkeys.add') }}
      </Button>
    </template>
    <ul v-if="passkeys.data?.length" class="divide-y rounded-md border">
      <li v-for="passkey in passkeys.data" :key="passkey.id" class="flex items-center justify-between gap-4 px-3 py-2">
        <div class="flex min-w-0 flex-col">
          <span class="truncate text-sm">{{ passkey.name ?? t('auth.passkey') }}</span>
          <span class="text-xs text-muted-foreground">{{ t('auth.account.passkeys.created', { time: d(passkey.createdAt, 'date') }) }}</span>
        </div>
        <Button type="button" variant="ghost" size="icon-sm" :aria-label="t('ui.remove')" :disabled="pending" @click="remove(passkey.id)">
          <Trash2 />
        </Button>
      </li>
    </ul>
    <p v-else-if="passkeys.data" class="text-xs text-muted-foreground">
      {{ t('auth.account.passkeys.empty') }}
    </p>
    <FieldError v-if="failure">
      {{ failure }}
      <NuxtLink v-if="stale" :to="{ path: '/signin', query: { callbackURL: '/auth/account' } }" class="font-medium underline underline-offset-4">
        {{ t('auth.account.renew') }}
      </NuxtLink>
    </FieldError>
  </AccountSection>
</template>
