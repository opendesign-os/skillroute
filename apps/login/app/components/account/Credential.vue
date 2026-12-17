<script setup lang="ts">
import { Button, Field, FieldError, FieldLabel } from '@skillroute/shadcn'

const props = defineProps<{ credential?: boolean, email: string }>()

const { t } = useI18n()
const { pending, failure, run } = useRequest()
const address = useState('email', () => '')
const current = ref('')
const next = ref('')
const done = ref(false)

async function change() {
  done.value = false
  const { error } = await run(() => auth.changePassword({ currentPassword: current.value, newPassword: next.value, revokeOtherSessions: true }))
  if (error) return
  current.value = ''
  next.value = ''
  done.value = true
}
</script>

<template>
  <AccountSection :title="t('auth.account.password.title')" :detail="credential === false ? t('auth.account.password.none') : undefined">
    <template v-if="credential === false" #action>
      <Button variant="outline" size="sm" as-child>
        <NuxtLink to="/reset" @click="address = props.email">
          {{ t('auth.account.password.set') }}
        </NuxtLink>
      </Button>
    </template>
    <form v-if="credential" class="flex flex-col gap-4" @submit.prevent="change">
      <div class="grid gap-4 sm:grid-cols-2">
        <Field class="gap-2">
          <FieldLabel for="current" class="text-xs">
            {{ t('auth.account.password.current') }}
          </FieldLabel>
          <Password id="current" v-model="current" autocomplete="current-password" />
        </Field>
        <Field class="gap-2">
          <FieldLabel for="next" class="text-xs">
            {{ t('auth.reset.choose.password') }}
          </FieldLabel>
          <Password id="next" v-model="next" autocomplete="new-password" rules />
        </Field>
      </div>
      <FieldError v-if="failure">
        {{ failure }}
      </FieldError>
      <div class="flex items-center gap-3">
        <Button type="submit" size="sm" :disabled="pending">
          {{ t('auth.account.password.submit') }}
        </Button>
        <span v-if="done" class="text-xs text-muted-foreground">{{ t('auth.account.password.done') }}</span>
      </div>
    </form>
  </AccountSection>
</template>
