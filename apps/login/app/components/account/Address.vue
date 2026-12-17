<script setup lang="ts">
import { Button, Field, FieldError, FieldLabel } from '@skillroute/shadcn'

defineProps<{ email: string }>()

const { t } = useI18n()
const { pending, failure, run } = useRequest()
const target = ref('')
const code = ref('')
const step = ref<'idle' | 'email' | 'code'>('idle')

function choose(next: typeof step.value) {
  failure.value = ''
  code.value = ''
  step.value = next
}

async function send() {
  const { error } = await run(() => auth.emailOtp.requestEmailChange({ newEmail: target.value }))
  if (!error) choose('code')
}

async function confirm() {
  const { error } = await run(() => auth.emailOtp.changeEmail({ newEmail: target.value, otp: code.value }))
  if (error) code.value = ''
  else choose('idle')
}
</script>

<template>
  <AccountSection :title="t('auth.account.email.title')" :detail="step === 'code' ? t('auth.verify.detail', { email: target }) : email">
    <template v-if="step === 'idle'" #action>
      <Button type="button" variant="outline" size="sm" @click="choose('email')">
        {{ t('auth.account.email.change') }}
      </Button>
    </template>
    <form v-if="step === 'email'" class="flex flex-col gap-4" @submit.prevent="send">
      <Field class="gap-2 sm:max-w-sm">
        <FieldLabel for="target" class="text-xs">
          {{ t('auth.account.email.next') }}
        </FieldLabel>
        <Email id="target" v-model="target" />
      </Field>
      <FieldError v-if="failure">
        {{ failure }}
      </FieldError>
      <div class="flex gap-2">
        <Button type="submit" size="sm" :disabled="pending">
          {{ t('auth.reset.send') }}
        </Button>
        <Button type="button" variant="ghost" size="sm" @click="choose('idle')">
          {{ t('ui.cancel') }}
        </Button>
      </div>
    </form>
    <form v-else-if="step === 'code'" class="flex flex-col gap-4 sm:max-w-sm" @submit.prevent="confirm">
      <Code v-model="code" @complete="confirm" />
      <FieldError v-if="failure">
        {{ failure }}
      </FieldError>
      <div class="flex gap-2">
        <Button type="submit" size="sm" :disabled="pending || code.length < 6">
          {{ t('auth.account.email.submit') }}
        </Button>
        <Button type="button" variant="ghost" size="sm" @click="choose('idle')">
          {{ t('ui.cancel') }}
        </Button>
      </div>
    </form>
  </AccountSection>
</template>
