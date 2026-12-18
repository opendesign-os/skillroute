<script setup lang="ts">
import { ArrowRight, ChevronRight, Power } from '@lucide/vue'
import { accent, wash } from '@skillroute/components'
import { router } from '@skillroute/queries'
import { Avatar, AvatarFallback, Card, Progress, Sidebar, SidebarContent, SidebarFooter, SidebarGroup, SidebarGroupLabel, SidebarHeader, SidebarMenu, SidebarMenuBadge, SidebarMenuButton, SidebarMenuItem, SidebarMenuSub, SidebarMenuSubButton, SidebarMenuSubItem, SidebarRail, Tooltip, TooltipContent, TooltipTrigger, useSidebar } from '@skillroute/shadcn'
import { Link, useParams, useRouterState } from '@tanstack/vue-router'
import { useStorage } from '@vueuse/core'
import { computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useCatalog, useDirectory, useMe, useServices } from '../../../composables'
import { short } from '../../../utils'
import { gates, useMenu, usePage, useQueue } from './menu'
import Switcher from './Switcher.vue'

const { t, n } = useI18n()
const access = useMe()
const { state, setOpenMobile } = useSidebar()
const menu = useMenu()
const queue = useQueue()
const page = usePage()
const params = useParams({ strict: false })
const { skills, diagnoses } = useCatalog()
const { members } = useDirectory()
const stats = router.useGetStats(undefined, { query: { staleTime: 5 * 60_000 } })
const { states } = useServices(() => gates.ops!(access))
const path = useRouterState({ select: (current) => current.location.pathname })
const recent = useStorage<string[]>('skillroute.recent', [])

watch(path, () => setOpenMobile(false))
watch(
  () => [page.value, params.value.skill] as const,
  ([current, skill]) => {
    if ((current === 'skill' || current === 'version') && skill) recent.value = [skill, ...recent.value.filter((item) => item !== skill)].slice(0, 4)
  },
  { immediate: true },
)

type Badge = { text?: string; tone: string }

const badges = computed<Partial<Record<string, Badge>>>(() => {
  const pending = queue.value.versions.length + queue.value.visibility.length + queue.value.decisions.length
  const invited = (members.data.value ?? []).filter((item) => item.status === 'invited').length
  const listed = skills.data.value?.length ?? 0
  const status = states.value.includes('down') ? 'down' : states.value.every((state) => state === 'ok') ? 'ok' : undefined
  return {
    ...(listed ? { library: { text: n(listed, 'integer'), tone: 'bg-sidebar-accent text-sidebar-foreground/70' } } : {}),
    ...(pending ? { approvals: { text: n(pending, 'integer'), tone: 'bg-tone-blue text-tone-blue-foreground' } } : {}),
    ...(diagnoses.value.length ? { health: { tone: 'bg-tone-orange-foreground' } } : {}),
    ...(invited ? { people: { text: n(invited, 'integer'), tone: 'bg-tone-orange text-tone-orange-foreground' } } : {}),
    ...(status ? { ops: status === 'ok' ? { text: t('shell.live.ok'), tone: 'bg-tone-green text-tone-green-foreground' } : { text: t('shell.live.down'), tone: 'bg-tone-red text-tone-red-foreground' } } : {}),
  }
})

const tallies = computed(() => new Map((stats.data.value?.skills ?? []).map((item) => [short(item.uri), item])))
const recents = computed(() =>
  recent.value.map((skill) => {
    const found = tallies.value.get(skill)
    const segments = skill.split('/')
    return {
      skill,
      name: segments.at(-1) ?? skill,
      place: segments.slice(0, -1).join('/'),
      recommended: found?.recommended ?? 0,
      adoption: found?.recommended ? found.adopted / found.recommended : undefined,
    }
  }),
)
const meter = computed(() => {
  const all = skills.data.value ?? []
  const on = all.filter((skill) => skill.availability?.on).length
  return { on, off: all.length - on, total: all.length, share: all.length ? on / all.length : 0 }
})

const row = 'text-[13px] text-sidebar-foreground/85 [&>svg]:text-sidebar-foreground/60 data-[active=true]:text-sidebar-accent-foreground data-[active=true]:[&>svg]:text-sidebar-primary'
const heading = 'h-7 text-[11px] tracking-wider uppercase'
</script>

<template>
  <Sidebar collapsible="icon">
    <SidebarHeader class="p-2">
      <Switcher />
    </SidebarHeader>
    <SidebarContent class="gap-0 scrollbar-none">
      <SidebarGroup v-for="section in menu" :key="section.key" class="py-1.5">
        <SidebarGroupLabel :class="heading">
          {{ section.label }}
        </SidebarGroupLabel>
        <SidebarMenu class="gap-0.5">
          <SidebarMenuItem v-for="item in section.items" :key="item.key">
            <SidebarMenuButton
              as-child
              :tooltip="item.label"
              :is-active="item.active && (item.pages.length === 1 || state === 'collapsed')"
              :class="[row, item.active && 'font-medium text-sidebar-accent-foreground [&>svg]:text-sidebar-primary']"
            >
              <Link v-bind="item.link!">
                <component :is="item.icon" :stroke-width="1.75" />
                <span>{{ item.label }}</span>
                <ChevronRight v-if="item.pages.length > 1" class="ml-auto size-3.5! transition-transform" :class="item.active && 'rotate-90'" />
              </Link>
            </SidebarMenuButton>
            <SidebarMenuBadge v-if="badges[item.key]" :class="item.pages.length > 1 && 'right-7'">
              <span v-if="badges[item.key]!.text" class="rounded-full px-1.5 py-px text-[11px] font-medium" :class="badges[item.key]!.tone">{{ badges[item.key]!.text }}</span>
              <span v-else class="size-1.5 rounded-full" :class="badges[item.key]!.tone" />
            </SidebarMenuBadge>
            <SidebarMenuSub v-if="item.active && item.pages.length > 1">
              <SidebarMenuSubItem v-for="entry in item.pages" :key="entry.key">
                <SidebarMenuSubButton as-child :is-active="entry.active" class="text-[13px] data-[active=true]:font-medium">
                  <Link v-bind="entry.link">
                    <span>{{ entry.label }}</span>
                  </Link>
                </SidebarMenuSubButton>
              </SidebarMenuSubItem>
            </SidebarMenuSub>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarGroup>
    </SidebarContent>
    <SidebarFooter v-if="meter.total || recents.length" class="gap-0 border-t p-0 group-data-[collapsible=icon]:hidden">
      <div v-if="meter.total" class="p-2 pb-0">
        <Card class="gap-2.5 p-3 shadow-none">
          <Tooltip>
            <TooltipTrigger as-child>
              <div class="flex cursor-default items-center gap-2.5 rounded-sm outline-none focus-visible:ring-2 focus-visible:ring-ring/50" tabindex="0">
                <span class="grid size-8 shrink-0 place-items-center rounded-md bg-primary/10 text-primary">
                  <Power class="size-4" aria-hidden="true" />
                </span>
                <span class="grid min-w-0 leading-tight">
                  <span class="truncate text-xs text-muted-foreground">{{ t('shell.meter.title') }}</span>
                  <span class="text-sm font-semibold tabular-nums">{{ t('shell.meter.count', { on: n(meter.on, 'integer'), total: n(meter.total, 'integer') }) }}</span>
                </span>
                <span class="ml-auto text-xs font-medium text-primary tabular-nums">{{ n(meter.share, 'percent') }}</span>
              </div>
            </TooltipTrigger>
            <TooltipContent side="right" class="max-w-56">
              {{ t('shell.meter.note') }}
            </TooltipContent>
          </Tooltip>
          <Progress :model-value="meter.share * 100" class="h-1.5" :aria-label="t('shell.meter.title')" />
          <Link v-if="meter.off" to="/skills" :search="{ tab: 'off' }" class="inline-flex items-center gap-1 self-start rounded-sm text-xs font-medium text-primary outline-none hover:underline focus-visible:ring-2 focus-visible:ring-ring/50">
            {{ t('shell.meter.action', { n: n(meter.off, 'integer') }, meter.off) }}
            <ArrowRight class="size-3" aria-hidden="true" />
          </Link>
        </Card>
      </div>
      <SidebarGroup v-if="recents.length" class="py-1.5">
        <SidebarGroupLabel :class="heading">
          {{ t('shell.recent') }}
        </SidebarGroupLabel>
        <SidebarMenu class="gap-0.5">
          <SidebarMenuItem v-for="item in recents" :key="item.skill">
            <SidebarMenuButton as-child class="h-10 text-[13px]">
              <Link to="/skills/$skill" :params="{ skill: item.skill }">
                <Avatar class="size-6" aria-hidden="true">
                  <AvatarFallback class="text-[11px] font-semibold uppercase" :style="{ background: wash(accent(item.name)), color: accent(item.name) }">
                    {{ [...item.name][0] }}
                  </AvatarFallback>
                </Avatar>
                <span class="grid min-w-0 flex-1 leading-tight">
                  <span class="truncate">{{ item.name }}</span>
                  <span class="truncate text-[11px] text-muted-foreground">{{ item.place }}</span>
                </span>
                <span class="grid shrink-0 text-right leading-tight tabular-nums">
                  <span class="text-[12px] font-medium">{{ n(item.recommended, 'integer') }}</span>
                  <span class="text-[11px]" :class="item.adoption === undefined ? 'text-muted-foreground' : item.adoption >= 0.5 ? 'text-good' : 'text-tone-orange-foreground'">{{ item.adoption === undefined ? '—' : n(item.adoption, 'percent') }}</span>
                </span>
              </Link>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarGroup>
    </SidebarFooter>
    <SidebarRail :aria-label="t('shell.toggle')" :title="t('shell.toggle')" />
  </Sidebar>
</template>
