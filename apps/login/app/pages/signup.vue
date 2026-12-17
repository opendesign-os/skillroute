<script setup lang="ts">
import { Field, FieldError, FieldLabel } from '@skillroute/shadcn'

const { t } = useI18n()
const route = useRoute()
const { pending, failure, run } = useRequest()
const email = useState('email', () => '')
const password = ref('')

async function submit() {
  const { error } = await run(() => auth.signUp.email({ email: email.value, password: password.value, name: '' }))
  if (!error) await navigateTo({ path: '/verify', query: route.query })
}
</script>

<template>
  <Frame :title="t('auth.signup.title')" :detail="t('auth.signup.detail')" notice>
    <Social />
    <form class="flex flex-col gap-6" @submit.prevent="submit">
      <Field class="gap-2">
        <FieldLabel for="email" class="text-xs">
          {{ t('auth.email') }}
        </FieldLabel>
        <Email id="email" v-model="email" />
      </Field>
      <Field class="gap-2">
        <FieldLabel for="password" class="text-xs">
          {{ t('auth.password') }}
        </FieldLabel>
        <Password id="password" v-model="password" autocomplete="new-password" rules />
      </Field>
      <FieldError v-if="failure">
        {{ failure }}
      </FieldError>
      <div class="flex flex-col gap-3">
        <Action :pending="pending">
          {{ t('auth.signup.submit') }}
        </Action>
        <p class="text-center text-xs text-muted-foreground">
          {{ t('auth.signup.existing') }}
          <NuxtLink :to="{ path: '/signin', query: route.query }" class="font-medium text-foreground underline-offset-4 hover:underline">
            {{ t('auth.signin.title') }}
          </NuxtLink>
        </p>
      </div>
    </form>
  </Frame>
</template>
