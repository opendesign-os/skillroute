<script setup lang="ts">
import { Fingerprint, KeyRound } from '@lucide/vue'
import { Button, FieldError, FieldSeparator } from '@skillroute/shadcn'
import { siGithub, siGoogle } from 'simple-icons'

defineProps<{ onSso?: () => void, onPasskey?: () => void }>()

const icons = { google: siGoogle, github: siGithub }

const { t } = useI18n()
const { failure, run } = useRequest()
const { data } = await useFetch('/api/providers')
const providers = computed(() => data.value?.providers ?? [])

function start(provider: keyof typeof icons) {
  const here = window.location.pathname + window.location.search
  return run(() => auth.signIn.social({ provider, callbackURL: destination(), errorCallbackURL: here }))
}
</script>

<template>
  <template v-if="providers.length || onSso || onPasskey">
    <div class="flex flex-col gap-3">
      <div class="flex gap-2">
        <Button v-for="provider in providers" :key="provider" type="button" variant="outline" class="h-9 flex-1 rounded-full text-xs" @click="start(provider)">
          <svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
            <path :d="icons[provider].path" />
          </svg>
          {{ icons[provider].title }}
        </Button>
        <Button v-if="onPasskey" type="button" variant="outline" class="h-9 flex-1 rounded-full text-xs" @click="onPasskey">
          <Fingerprint />
          {{ t('auth.passkey') }}
        </Button>
        <Button v-if="onSso" type="button" variant="outline" class="h-9 flex-1 rounded-full text-xs" @click="onSso">
          <KeyRound />
          {{ t('auth.sso.label') }}
        </Button>
      </div>
      <FieldError v-if="failure">
        {{ failure }}
      </FieldError>
    </div>
    <FieldSeparator class="my-0 text-xs">
      {{ t('auth.or') }}
    </FieldSeparator>
  </template>
</template>
