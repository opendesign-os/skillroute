<script setup lang="ts">
import type { Tone } from '@skillroute/components'
import { Command, HeartPulse, PanelLeftClose, Search } from '@lucide/vue'
import { Button } from '@skillroute/shadcn/components/button'
import { Kbd } from '@skillroute/shadcn/components/kbd'
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuBadge,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarSeparator,
  useSidebar,
} from '@skillroute/shadcn/components/sidebar'
import { Link } from '@tanstack/vue-router'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useCatalog, useViewer } from '../../../composables'
import { useActions, useArea } from './menu'

const emit = defineEmits<{ command: [] }>()

const { t, n } = useI18n()
const { open, setOpen } = useSidebar()
const area = useArea()

const tones: Record<Tone, string> = {
  gray: 'bg-tone-gray text-tone-gray-foreground',
  orange: 'bg-tone-orange text-tone-orange-foreground',
  blue: 'bg-tone-blue text-tone-blue-foreground',
  green: 'bg-tone-green text-tone-green-foreground',
  red: 'bg-tone-red text-tone-red-foreground',
}

const actions = useActions()

const { allowed } = useViewer()
const { skills, diagnoses, covered } = useCatalog()
const total = computed(() => skills.data.value?.length ?? 0)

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
      <template v-for="(section, index) in area.sections" :key="section.key">
        <SidebarSeparator v-if="index" class="mx-4 w-auto" />
        <SidebarGroup class="px-3 py-2">
          <SidebarGroupLabel :class="heading">
            {{ section.label }}
          </SidebarGroupLabel>
          <SidebarMenu class="gap-0.5">
            <SidebarMenuItem v-for="entry in section.entries" :key="entry.key">
              <SidebarMenuButton
                as-child
                :class="[row, 'data-[status=active]:bg-primary/8 data-[status=active]:font-medium data-[status=active]:text-foreground data-[status=active]:[&>svg]:text-primary']"
              >
                <Link v-bind="entry.link">
                  <component :is="entry.icon" :stroke-width="1.75" />
                  <span>{{ entry.label }}</span>
                </Link>
              </SidebarMenuButton>
              <SidebarMenuBadge v-if="entry.badge?.count" class="top-1.5 right-2 h-5 rounded-full px-1.5 text-[11px] font-medium" :class="tones[entry.badge.tone]">
                {{ n(entry.badge.count, 'integer') }}
              </SidebarMenuBadge>
            </SidebarMenuItem>
          </SidebarMenu>
        </SidebarGroup>
      </template>
      <SidebarGroup class="mt-auto px-3 py-1.5">
        <SidebarGroupLabel :class="[heading, 'h-7']">
          {{ t('shell.sections.quick') }}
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
    <SidebarFooter v-if="allowed('/health')" class="p-3">
      <div class="space-y-2.5 rounded-xl bg-muted p-3">
        <div class="flex items-center gap-2">
          <span class="grid size-6 shrink-0 place-items-center rounded-md bg-card text-bad shadow-xs" aria-hidden="true">
            <HeartPulse class="size-3.5" />
          </span>
          <span class="min-w-0 flex-1 truncate text-[13px] font-medium">{{ t('shell.fitness.title') }}</span>
          <span class="rounded-md border bg-card px-1.5 py-px text-[11px] font-medium tabular-nums">{{ t('shell.fitness.issues', { n: n(diagnoses.length, 'integer') }) }}</span>
        </div>
        <div class="flex items-center justify-between gap-2 text-xs">
          <span class="truncate text-muted-foreground">{{ t('shell.fitness.covered', { n: covered, total }) }}</span>
          <Link to="/health" class="shrink-0 font-medium text-primary hover:underline">
            {{ t('shell.fitness.go') }}
          </Link>
        </div>
      </div>
    </SidebarFooter>
  </Sidebar>
</template>
