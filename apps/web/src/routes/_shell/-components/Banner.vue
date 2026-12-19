<script setup lang="ts">
import { UserRoundCog } from '@lucide/vue'
import { minute } from '@skillroute/composables'
import { ingest } from '@skillroute/queries'
import { Button, Spinner } from '@skillroute/shadcn'
import { useMutation } from '@tanstack/vue-query'
import { useIntervalFn, useNow } from '@vueuse/core'
import { computed, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useMe } from '../../../composables'
import { restore } from '../../../utils'

const { t, n } = useI18n()
const { me, tenant } = useMe()
const now = useNow({ scheduler: (callback) => useIntervalFn(callback, 30_000) })

const impersonation = computed(() => me.value?.impersonation)
const minutes = computed(() => (impersonation.value ? Math.max(0, Math.ceil((Date.parse(impersonation.value.ends_at) - now.value.getTime()) / minute)) : 0))

const leave = reactive(useMutation({ mutationFn: restore }))
const end = reactive(ingest.useEndImpersonation({ mutation: { onSuccess: () => leave.mutate() } }))
const busy = computed(() => end.isPending || leave.isPending)

watch(minutes, (value) => impersonation.value && value === 0 && leave.mutate())
</script>

<template>
  <div v-if="impersonation" class="flex shrink-0 flex-wrap items-center gap-3 border-b bg-tone-orange px-5 py-2 text-[13px] text-tone-orange-foreground" role="status">
    <UserRoundCog class="size-4 shrink-0" aria-hidden="true" />
    <span class="min-w-0 flex-1">
      {{ t('shell.impersonation.notice', { member: me?.account?.name || me?.member?.email || '', tenant: tenant?.name ?? '', minutes: n(minutes, 'integer') }) }}
    </span>
    <Button variant="outline" size="xs" class="border-current/30 bg-transparent text-current hover:bg-current/10" :disabled="busy" @click="end.mutate({ impersonation: impersonation.id })">
      <Spinner v-if="busy" />
      {{ t('shell.impersonation.end') }}
    </Button>
  </div>
</template>
