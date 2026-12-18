<script setup lang="ts">
import type { Component } from 'vue'
import { FileCheck2, Globe, Inbox, KeyRound } from '@lucide/vue'
import { Notice } from '@skillroute/components'
import { useTime } from '@skillroute/composables'
import { Badge, Button, Item, ItemContent, ItemDescription, ItemGroup, ItemMedia, ItemTitle, Popover, PopoverContent, PopoverTrigger, Tabs, TabsList, TabsTrigger } from '@skillroute/shadcn'
import { Link, linkOptions } from '@tanstack/vue-router'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDirectory } from '../../../composables'
import { label, short } from '../../../utils'
import { useQueue } from './menu'

type Kind = 'versions' | 'visibility' | 'decisions'

const { t, n } = useI18n()
const time = useTime()
const queue = useQueue()
const { name } = useDirectory()
const open = ref(false)
const tab = ref<'all' | Kind>('all')

const looks: Record<Kind, { icon: Component; tone: string }> = {
  versions: { icon: FileCheck2, tone: 'bg-tone-blue text-tone-blue-foreground' },
  visibility: { icon: Globe, tone: 'bg-tone-orange text-tone-orange-foreground' },
  decisions: { icon: KeyRound, tone: 'bg-tone-green text-tone-green-foreground' },
}

const entries = computed(() =>
  [
    ...queue.value.versions.map((item) => ({
      key: `version:${item.uri}@${item.version}`,
      kind: 'versions' as const,
      title: `${short(item.uri)} ${label({ id: item.version!, label: item.label })}`,
      detail: item.created_by,
      at: item.created_at,
      link: linkOptions({ to: '/skills/$skill/versions/$version', params: { skill: short(item.uri), version: item.version! } }),
    })),
    ...queue.value.visibility.map((item) => ({
      key: `visibility:${item.uri}`,
      kind: 'visibility' as const,
      title: `${short(item.uri)} → ${t(`visibility.${item.visibility}`)}`,
      detail: item.created_by,
      at: item.created_at,
      link: linkOptions({ to: '/reviews', search: { tab: 'visibility' } }),
    })),
    ...queue.value.decisions.map((item) => ({
      key: `decision:${item.id}`,
      kind: 'decisions' as const,
      title: `${name(item.member_id)} · ${t(`request.${item.type}`)}`,
      detail: item.reason || item.object_type,
      at: item.created_at,
      link: linkOptions({ to: '/requests' }),
    })),
  ].sort((a, b) => Date.parse(b.at) - Date.parse(a.at)),
)

const tabs = computed(() => (['all', 'versions', 'visibility', 'decisions'] as const).map((key) => ({ key, count: key === 'all' ? entries.value.length : entries.value.filter((entry) => entry.kind === key).length })))
const shown = computed(() => (tab.value === 'all' ? entries.value : entries.value.filter((entry) => entry.kind === tab.value)))
const total = computed(() => entries.value.length)
const more = computed(() => (queue.value.versions.length + queue.value.visibility.length ? linkOptions({ to: '/reviews' }) : linkOptions({ to: '/requests' })))
</script>

<template>
  <Popover v-model:open="open">
    <PopoverTrigger as-child>
      <Button variant="ghost" size="icon-sm" class="relative" :aria-label="t('shell.inbox.title')">
        <Inbox />
        <span v-if="total" class="absolute -top-0.5 -right-0.5 grid h-4 min-w-4 place-items-center rounded-full bg-bad px-1 text-[10px] font-semibold text-white tabular-nums">
          {{ n(total, 'integer') }}
        </span>
      </Button>
    </PopoverTrigger>
    <PopoverContent align="end" :side-offset="8" class="w-[min(24rem,calc(100vw-2rem))] gap-0 p-0">
      <header class="flex items-center justify-between px-4 pt-3.5 pb-2">
        <h2 class="text-sm font-semibold">
          {{ t('shell.inbox.title') }}
        </h2>
        <Badge variant="count">{{ n(total, 'integer') }}</Badge>
      </header>
      <Tabs v-model="tab" class="px-4 pb-2">
        <TabsList class="h-8">
          <TabsTrigger v-for="item in tabs" :key="item.key" :value="item.key" class="px-2 text-xs">
            {{ t(`shell.inbox.tabs.${item.key}`) }}
            <Badge variant="count">{{ n(item.count, 'integer') }}</Badge>
          </TabsTrigger>
        </TabsList>
      </Tabs>
      <div class="max-h-[26rem] overflow-y-auto border-t">
        <Notice v-if="!shown.length" :icon="Inbox" :description="t('shell.inbox.empty')" />
        <ItemGroup v-else class="divide-y">
          <Item v-for="entry in shown" :key="entry.key" size="sm" class="items-start rounded-none px-4" as-child>
            <Link v-bind="entry.link" @click="open = false">
              <ItemMedia variant="icon" class="size-8 rounded-lg border-0" :class="looks[entry.kind].tone">
                <component :is="looks[entry.kind].icon" />
              </ItemMedia>
              <ItemContent class="min-w-0 gap-0.5">
                <ItemTitle class="w-full truncate text-[13px]">{{ entry.title }}</ItemTitle>
                <ItemDescription class="truncate text-xs">{{ entry.detail }}</ItemDescription>
                <ItemDescription class="text-[11px]">{{ time(entry.at) }}</ItemDescription>
              </ItemContent>
              <Badge variant="blue" dot class="mt-0.5 shrink-0 px-1" :aria-label="t('shell.inbox.title')" />
            </Link>
          </Item>
        </ItemGroup>
      </div>
      <footer class="border-t p-1.5">
        <Button variant="ghost" size="sm" class="w-full" as-child>
          <Link v-bind="more" @click="open = false">
            {{ t('shell.inbox.view') }}
          </Link>
        </Button>
      </footer>
    </PopoverContent>
  </Popover>
</template>
