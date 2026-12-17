<script setup lang="ts">
import { UserRoundCog } from '@lucide/vue'
import { ingest } from '@skillroute/queries'
import { Button, Spinner } from '@skillroute/shadcn'
import { useIntervalFn, useNow } from '@vueuse/core'
import { computed, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useMe } from '../../../composables'
import { signin } from '../../../utils'

const { t, n } = useI18n()
const { me, tenant } = useMe()
const now = useNow({ scheduler: (callback) => useIntervalFn(callback, 30_000) })

const impersonation = computed(() => me.value?.impersonation)
const minutes = computed(() => (impersonation.value ? Math.max(0, Math.ceil((Date.parse(impersonation.value.ends_at) - now.value.getTime()) / 60_000)) : 0))

const end = reactive(ingest.useEndImpersonation({ mutation: { onSuccess: () => signin('/') } }))

watch(minutes, (value) => impersonation.value && value === 0 && signin('/'))
</script>

<template>
  <div v-if="impersonation" class="flex shrink-0 flex-wrap items-center gap-3 border-b bg-tone-orange px-5 py-2 text-[13px] text-tone-orange-foreground" role="status">
    <UserRoundCog class="size-4 shrink-0" aria-hidden="true" />
    <span class="min-w-0 flex-1">
      {{ t('shell.impersonation.notice', { member: me?.account?.name || me?.member?.email || '', tenant: tenant?.name ?? '', minutes: n(minutes, 'integer') }) }}
    </span>
    <Button variant="outline" size="xs" class="border-current/30 bg-transparent text-current hover:bg-current/10" :disabled="end.isPending" @click="end.mutate({ impersonation: impersonation.id })">
      <Spinner v-if="end.isPending" />
      {{ t('shell.impersonation.end') }}
    </Button>
  </div>
</template>
