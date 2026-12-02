<script setup lang="ts">
import type { Event } from '@skillroute/models/ingest'
import { useAgo } from '@skillroute/composables'
import { Item, ItemContent, ItemDescription, ItemGroup, ItemTitle } from '@skillroute/shadcn/components/item'
import { Link } from '@tanstack/vue-router'
import { useI18n } from 'vue-i18n'
import { labelOf, now, short } from '../utils'

defineProps<{ events: Array<Event & { uri: string }> }>()

const { t } = useI18n()
const ago = useAgo(() => now)
</script>

<template>
  <ItemGroup class="gap-0.5">
    <Item v-for="event in events" :key="event.id" size="sm" class="px-2 py-2" as-child>
      <Link to="/skills/$skill" :params="{ skill: short(event.uri) }" :search="{ tab: 'events' }">
        <ItemContent class="min-w-0 gap-0.5">
          <ItemTitle class="w-full min-w-0 font-normal">
            <span class="shrink-0 font-medium">{{ t(`action.${event.action}`) }}</span>
            <span class="truncate text-foreground/80">{{ short(event.uri) }}</span>
            <span v-if="event.version" class="shrink-0 font-mono text-xs text-muted-foreground">{{ labelOf(event.uri, event.version) }}</span>
          </ItemTitle>
          <ItemDescription class="truncate text-xs">
            {{ event.actor }} · {{ ago(event.at) }}
          </ItemDescription>
        </ItemContent>
      </Link>
    </Item>
  </ItemGroup>
</template>
