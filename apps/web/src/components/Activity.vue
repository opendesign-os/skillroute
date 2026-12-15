<script setup lang="ts">
import type { Event } from '@skillroute/models/ingest'
import { useTime } from '@skillroute/composables'
import { Item, ItemContent, ItemDescription, ItemGroup, ItemTitle } from '@skillroute/shadcn/components/item'
import { Link } from '@tanstack/vue-router'
import { createReusableTemplate } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { short, subject, versionOf } from '../utils'

defineProps<{ events: Event[] }>()

const { t } = useI18n()
const time = useTime()
const [Define, Reuse] = createReusableTemplate<{ event: Event }>()
</script>

<template>
  <ItemGroup class="gap-0.5">
    <Define v-slot="{ event }">
      <ItemContent class="min-w-0 gap-0.5">
        <ItemTitle class="w-full min-w-0 font-normal">
          <span class="shrink-0 font-medium">{{ t(`action.${event.action}`) }}</span>
          <span class="truncate text-foreground/80">{{ subject(event) }}</span>
          <span v-if="event.version" class="shrink-0 font-mono text-xs text-muted-foreground" :title="event.version">{{ versionOf({ id: event.version, label: event.label }) }}</span>
        </ItemTitle>
        <ItemDescription class="truncate text-xs">
          {{ event.actor }} · {{ time(event.at) }}
        </ItemDescription>
      </ItemContent>
    </Define>
    <template v-for="event in events" :key="event.id">
      <Item v-if="event.uri" size="sm" class="px-2 py-2" as-child>
        <Link to="/skills/$skill" :params="{ skill: short(event.uri) }" :search="{ tab: 'events' }">
          <Reuse :event="event" />
        </Link>
      </Item>
      <Item v-else size="sm" class="px-2 py-2">
        <Reuse :event="event" />
      </Item>
    </template>
  </ItemGroup>
</template>
