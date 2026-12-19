<script setup lang="ts">
import { CircleCheck, Mail } from '@lucide/vue'
import { Button, Field, FieldError, FieldLabel } from '@skillroute/shadcn'

const { t } = useI18n()
const route = useRoute()
const { pending, failure, run } = useRequest()
const email = useState('email', () => '')
const code = ref('')
const password = ref('')
const step = ref<'email' | 'code' | 'password' | 'done'>('email')

async function advance(action: () => Promise<{ error: object | null }>, next: typeof step.value) {
  const { error } = await run(action)
  if (!error) step.value = next
}

const send = () => advance(() => auth.emailOtp.sendVerificationOtp({ email: email.value, type: 'forget-password' }), 'code')

const check = () => advance(() => auth.emailOtp.checkVerificationOtp({ email: email.value, type: 'forget-password', otp: code.value }), 'password')

const update = () => advance(() => auth.emailOtp.resetPassword({ email: email.value, otp: code.value, password: password.value }), 'done')

async function finish() {
  const { data, error } = await run(() => auth.signIn.email({ email: email.value, password: password.value }))
  if (data && 'twoFactorRedirect' in data) return navigateTo({ path: '/signin', query: route.query })
  if (!error) proceed(data)
}
</script>

<template>
  <Frame v-if="step === 'email'" :title="t('auth.reset.title')" :detail="t('auth.reset.detail')">
    <form class="flex flex-col gap-6" @submit.prevent="send">
      <Field class="gap-2">
        <FieldLabel for="email" class="text-xs">
          {{ t('auth.email') }}
        </FieldLabel>
        <Email id="email" v-model="email" />
      </Field>
      <FieldError v-if="failure">
        {{ failure }}
      </FieldError>
      <div class="flex flex-col gap-3">
        <Action :pending="pending">
          {{ t('auth.reset.send') }}
        </Action>
        <NuxtLink :to="{ path: '/signin', query: route.query }" class="self-center text-xs font-medium underline-offset-4 hover:underline">
          {{ t('auth.back') }}
        </NuxtLink>
      </div>
    </form>
  </Frame>
  <Frame v-else-if="step === 'code'" :icon="Mail" :title="t('auth.verify.title')" :detail="t('auth.verify.detail', { email })">
    <form class="flex flex-col gap-6" @submit.prevent="check">
      <Code v-model="code" @complete="check" />
      <FieldError v-if="failure">
        {{ failure }}
      </FieldError>
      <div class="flex flex-col gap-3">
        <Action :pending="pending" :disabled="code.length < 6">
          {{ t('auth.next') }}
        </Action>
        <div class="flex flex-col items-center gap-2">
          <Resend :email="email" type="forget-password" @failure="failure = $event" />
          <Button type="button" variant="link" class="h-auto p-0 text-xs text-foreground" @click="step = 'email'">
            {{ t('auth.other') }}
          </Button>
        </div>
      </div>
    </form>
  </Frame>
  <Frame v-else-if="step === 'password'" :title="t('auth.reset.choose.title')" :detail="t('auth.reset.choose.detail')">
    <form class="flex flex-col gap-6" @submit.prevent="update">
      <Field class="gap-2">
        <FieldLabel for="password" class="text-xs">
          {{ t('auth.reset.choose.password') }}
        </FieldLabel>
        <Password id="password" v-model="password" autocomplete="new-password" autofocus rules />
      </Field>
      <FieldError v-if="failure">
        {{ failure }}
      </FieldError>
      <Action :pending="pending">
        {{ t('auth.reset.choose.submit') }}
      </Action>
    </form>
  </Frame>
  <Frame v-else :icon="CircleCheck" tone="green" :title="t('auth.reset.done.title')" :detail="t('auth.reset.done.detail')">
    <form class="flex flex-col gap-6" @submit.prevent="finish">
      <FieldError v-if="failure">
        {{ failure }}
      </FieldError>
      <Action :pending="pending">
        {{ t('auth.reset.done.submit') }}
      </Action>
    </form>
  </Frame>
</template>
