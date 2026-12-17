<script setup lang="ts">
import type * as models from '@skillroute/models'
import { Inbox } from '@lucide/vue'
import { Enum, Notice } from '@skillroute/components'
import { useTime } from '@skillroute/composables'
import { Badge, Button, Item, ItemContent, ItemDescription, ItemGroup, ItemTitle, Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle, SheetTrigger } from '@skillroute/shadcn'
import { Link, linkOptions } from '@tanstack/vue-router'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDirectory } from '../../../composables'
import { label, short } from '../../../utils'
import { useQueue } from './menu'

const { t, n } = useI18n()
const time = useTime()
const queue = useQueue()
const { name } = useDirectory()
const open = ref(false)

const link = (item: models.ingest.Approval) =>
  item.version
    ? linkOptions({ to: '/skills/$skill/versions/$version', params: { skill: short(item.uri), version: item.version } })
    : linkOptions({ to: '/reviews', search: { tab: 'visibility' } })

const groups = computed(() => [
  { key: 'versions', label: t('shell.inbox.versions'), items: queue.value.versions },
  { key: 'visibility', label: t('shell.inbox.visibility'), items: queue.value.visibility },
])
const total = computed(() => queue.value.versions.length + queue.value.visibility.length + queue.value.decisions.length)
</script>

<template>
  <Sheet v-model:open="open">
    <SheetTrigger as-child>
      <Button variant="ghost" size="icon-sm" class="relative" :aria-label="t('shell.inbox.title')">
        <Inbox />
        <span v-if="total" class="absolute -top-0.5 -right-0.5 grid h-4 min-w-4 place-items-center rounded-full bg-bad px-1 text-[10px] font-semibold text-white tabular-nums">
          {{ n(total, 'integer') }}
        </span>
      </Button>
    </SheetTrigger>
    <SheetContent class="w-full gap-0 sm:max-w-md">
      <SheetHeader class="border-b">
        <SheetTitle>{{ t('shell.inbox.title') }}</SheetTitle>
        <SheetDescription>{{ t('shell.inbox.description') }}</SheetDescription>
      </SheetHeader>
      <div class="flex-1 space-y-5 overflow-y-auto p-4">
        <Notice v-if="!total" :icon="Inbox" :description="t('shell.inbox.empty')" class="border-0 shadow-none" />
        <template v-for="group in groups" v-else :key="group.key">
          <section v-if="group.items.length" class="space-y-2">
            <h3 class="flex items-center gap-2 text-[13px] font-semibold">
              {{ group.label }}
              <Badge variant="count">{{ n(group.items.length, 'integer') }}</Badge>
            </h3>
            <ItemGroup class="-mx-2 gap-0.5">
              <Item v-for="item in group.items" :key="`${item.uri}@${item.version ?? item.visibility}`" size="sm" class="px-2 py-2.5" as-child>
                <Link v-bind="link(item)" @click="open = false">
                  <ItemContent class="min-w-0 gap-0.5">
                    <ItemTitle class="w-full min-w-0">
                      <span class="truncate">{{ short(item.uri) }}</span>
                      <span v-if="item.version" class="shrink-0 font-mono text-xs text-muted-foreground">{{ label({ id: item.version, label: item.label }) }}</span>
                      <Enum v-else kind="visibility" :value="item.visibility" />
                    </ItemTitle>
                    <ItemDescription class="truncate text-xs">
                      {{ item.created_by }} · {{ time(item.created_at) }}
                    </ItemDescription>
                  </ItemContent>
                  <Enum v-if="item.scan" kind="verdict" :value="item.scan" dot />
                </Link>
              </Item>
            </ItemGroup>
          </section>
        </template>
        <section v-if="queue.decisions.length" class="space-y-2">
          <h3 class="flex items-center gap-2 text-[13px] font-semibold">
            {{ t('shell.inbox.decisions') }}
            <Badge variant="count">{{ n(queue.decisions.length, 'integer') }}</Badge>
          </h3>
          <ItemGroup class="-mx-2 gap-0.5">
            <Item v-for="item in queue.decisions" :key="item.id" size="sm" class="px-2 py-2.5" as-child>
              <Link to="/requests" @click="open = false">
                <ItemContent class="min-w-0 gap-0.5">
                  <ItemTitle class="w-full min-w-0">
                    <span class="truncate">{{ name(item.member_id) }}</span>
                    <span class="shrink-0 text-xs text-muted-foreground">{{ t(`request.${item.type}`) }}</span>
                  </ItemTitle>
                  <ItemDescription class="truncate text-xs">
                    {{ item.reason || item.object_type }} · {{ time(item.created_at) }}
                  </ItemDescription>
                </ItemContent>
              </Link>
            </Item>
          </ItemGroup>
        </section>
      </div>
    </SheetContent>
  </Sheet>
</template>
