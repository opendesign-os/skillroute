<script setup lang="ts">
import { Command, PanelLeftClose, Search } from '@lucide/vue'
import { Button, Kbd, Sidebar, SidebarContent, SidebarGroup, SidebarGroupLabel, SidebarHeader, SidebarMenu, SidebarMenuBadge, SidebarMenuButton, SidebarMenuItem, useSidebar } from '@skillroute/shadcn'
import { Link } from '@tanstack/vue-router'
import { useI18n } from 'vue-i18n'
import { useActions, useArea } from './menu'

const emit = defineEmits<{ command: [] }>()

const { t, n } = useI18n()
const { open, setOpen } = useSidebar()
const area = useArea()
const actions = useActions()

const row = 'h-8 gap-2.5 rounded-md px-2 text-[13px] text-foreground/80 [&>svg]:text-foreground/60'
const heading = 'h-6 px-2 text-[11px] font-medium tracking-wider text-muted-foreground uppercase'
</script>

<template>
  <Sidebar v-if="open" collapsible="none" class="w-60 shrink-0 border-r">
    <SidebarHeader class="px-3 pt-3.5 pb-1">
      <div class="flex items-center justify-between pl-1">
        <h2 class="truncate text-[15px] font-semibold tracking-tight">
          {{ area.label }}
        </h2>
        <div class="flex items-center text-foreground/60">
          <Button variant="ghost" size="icon-sm" class="size-7" :aria-label="t('shell.command')" @click="emit('command')">
            <Search class="size-4" />
          </Button>
          <Button variant="ghost" size="icon-sm" class="size-7" :aria-label="t('shell.collapse')" @click="setOpen(false)">
            <PanelLeftClose class="size-4" />
          </Button>
        </div>
      </div>
    </SidebarHeader>
    <SidebarContent class="gap-0 scrollbar-none">
      <SidebarGroup class="px-3 py-2">
        <SidebarMenu class="gap-0.5">
          <SidebarMenuItem v-for="entry in area.pages" :key="entry.key">
            <SidebarMenuButton
              as-child
              :class="[row, 'data-[status=active]:bg-primary/8 data-[status=active]:font-medium data-[status=active]:text-foreground data-[status=active]:[&>svg]:text-primary']"
            >
              <Link v-bind="entry.link">
                <component :is="entry.icon" :stroke-width="1.75" />
                <span>{{ entry.label }}</span>
              </Link>
            </SidebarMenuButton>
            <SidebarMenuBadge v-if="entry.count" class="top-1.5 right-2 h-5 rounded-full bg-tone-red px-1.5 text-[11px] font-medium text-tone-red-foreground">
              {{ n(entry.count, 'integer') }}
            </SidebarMenuBadge>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarGroup>
      <SidebarGroup class="mt-auto px-3 py-1.5">
        <SidebarGroupLabel :class="[heading, 'h-7']">
          {{ t('shell.quick') }}
        </SidebarGroupLabel>
        <SidebarMenu class="gap-0.5">
          <SidebarMenuItem v-for="entry in actions" :key="entry.key">
            <SidebarMenuButton as-child :class="row">
              <Link v-bind="entry.link">
                <component :is="entry.icon" :stroke-width="1.75" />
                <span>{{ entry.label }}</span>
              </Link>
            </SidebarMenuButton>
          </SidebarMenuItem>
          <SidebarMenuItem>
            <SidebarMenuButton :class="row" @click="emit('command')">
              <Command :stroke-width="1.75" />
              <span>{{ t('shell.command') }}</span>
            </SidebarMenuButton>
            <Kbd class="pointer-events-none absolute top-1.5 right-2">
              ⌘K
            </Kbd>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarGroup>
    </SidebarContent>
  </Sidebar>
</template>
