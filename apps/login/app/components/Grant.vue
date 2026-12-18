<script setup lang="ts">
import { Check } from '@lucide/vue'

const props = defineProps<{ client: string, name?: string, scopes: string[], resources: string[] }>()

const { t, te } = useI18n()
const host = computed(() => (URL.canParse(props.client) ? new URL(props.client).host : undefined))
</script>

<template>
  <div class="flex flex-col gap-5">
    <div class="flex flex-col gap-0.5">
      <span class="text-sm font-semibold">{{ te(`client.${client}`) ? t(`client.${client}`) : (name ?? client) }}</span>
      <span v-if="host" class="font-mono text-xs text-muted-foreground">{{ host }}</span>
    </div>
    <section v-if="resources.length" class="flex flex-col gap-2">
      <h2 class="text-xs text-muted-foreground">
        {{ t('auth.grant.resources') }}
      </h2>
      <ul class="flex flex-col gap-1">
        <li v-for="resource in resources" :key="resource" class="break-all font-mono text-xs">
          {{ resource }}
        </li>
      </ul>
    </section>
    <section class="flex flex-col gap-2">
      <h2 class="text-xs text-muted-foreground">
        {{ t('auth.grant.scopes') }}
      </h2>
      <ul class="flex flex-col gap-1.5">
        <li v-for="scope in scopes" :key="scope" class="flex items-start gap-2 text-sm">
          <Check class="mt-0.5 size-3.5 shrink-0 text-muted-foreground" />
          {{ te(`auth.scopes.${scope}`) ? t(`auth.scopes.${scope}`) : scope }}
        </li>
      </ul>
    </section>
  </div>
</template>
