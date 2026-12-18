<script setup lang="ts">
import { BookOpen, ChevronDown, Languages, LogOut, Monitor, Moon, PanelLeft, Plus, Search, Settings, Sun } from '@lucide/vue'
import { useLanguage, useTheme } from '@skillroute/composables'
import { Avatar, AvatarFallback, Breadcrumb, BreadcrumbItem, BreadcrumbLink, BreadcrumbList, BreadcrumbPage, BreadcrumbSeparator, Button, DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuRadioGroup, DropdownMenuRadioItem, DropdownMenuSeparator, DropdownMenuSub, DropdownMenuSubContent, DropdownMenuSubTrigger, DropdownMenuTrigger, ItemMedia, Kbd, Separator, useSidebar } from '@skillroute/shadcn'
import { Link } from '@tanstack/vue-router'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { account, signout } from '../../../utils'
import Inbox from './Inbox.vue'
import { useAccount, useActions, useCrumbs } from './menu'

const emit = defineEmits<{ search: [] }>()

const { t } = useI18n()
const { toggleSidebar } = useSidebar()
const crumbs = useCrumbs()
const settings = useAccount()
const actions = useActions()
const { language, languages } = useLanguage()
const { store: mode } = useTheme()

const modes = [
  { value: 'light', icon: Sun },
  { value: 'dark', icon: Moon },
  { value: 'auto', icon: Monitor },
] as const

const profile = computed(() => {
  const claims = account.value?.profile
  const user = claims?.preferred_username ?? ''
  return { name: claims?.name ?? user, detail: claims?.email ?? user }
})
</script>

<template>
  <header class="flex h-14 shrink-0 items-center gap-2 border-b bg-card px-4">
    <Button variant="ghost" size="icon-sm" class="-ml-1 text-muted-foreground" :aria-label="t('shell.toggle')" @click="toggleSidebar">
      <PanelLeft />
    </Button>
    <Separator orientation="vertical" class="mr-1 data-[orientation=vertical]:h-4" />
    <Breadcrumb class="min-w-0">
      <BreadcrumbList class="flex-nowrap text-[13px]">
        <template v-for="(crumb, index) in crumbs" :key="index">
          <BreadcrumbSeparator v-if="index" />
          <BreadcrumbItem class="min-w-0">
            <BreadcrumbLink v-if="crumb.link" as-child>
              <Link v-bind="crumb.link" class="truncate text-muted-foreground/80">
                {{ crumb.label }}
              </Link>
            </BreadcrumbLink>
            <BreadcrumbPage v-else class="truncate font-medium">
              {{ crumb.label }}
            </BreadcrumbPage>
          </BreadcrumbItem>
        </template>
      </BreadcrumbList>
    </Breadcrumb>
    <div class="ml-auto flex items-center gap-1.5">
      <button
        type="button"
        class="mr-1 hidden h-8 w-56 shrink-0 items-center gap-2 rounded-lg border border-input px-2.5 text-[13px] text-muted-foreground transition-colors outline-none hover:bg-muted/60 focus-visible:ring-3 focus-visible:ring-ring/50 md:flex"
        @click="emit('search')"
      >
        <Search class="size-3.5 shrink-0" aria-hidden="true" />
        <span class="truncate">{{ t('shell.search') }}</span>
        <Kbd class="ml-auto bg-transparent">⌘K</Kbd>
      </button>
      <Button variant="ghost" size="icon-sm" class="md:hidden" :aria-label="t('shell.search')" @click="emit('search')">
        <Search />
      </Button>
      <DropdownMenu v-if="actions.length">
        <DropdownMenuTrigger as-child>
          <Button size="sm" class="gap-1.5" :aria-label="t('shell.quick.create')">
            <Plus />
            <span class="hidden sm:inline">{{ t('shell.quick.create') }}</span>
            <ChevronDown class="hidden opacity-70 sm:block" />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" :side-offset="8" class="w-80 p-1.5">
          <template v-for="(section, index) in actions" :key="section.key">
            <DropdownMenuSeparator v-if="index" />
            <DropdownMenuItem v-for="entry in section.items" :key="entry.key" as-child class="items-start gap-3 rounded-lg px-2.5 py-2">
              <Link v-bind="entry.link">
                <ItemMedia variant="icon" class="size-8 rounded-lg border-0" :class="entry.tone">
                  <component :is="entry.icon" class="text-current" />
                </ItemMedia>
                <span class="grid min-w-0 gap-0.5">
                  <span class="text-[13px] font-medium">{{ entry.label }}</span>
                  <span class="text-xs leading-snug text-muted-foreground">{{ entry.note }}</span>
                </span>
              </Link>
            </DropdownMenuItem>
          </template>
        </DropdownMenuContent>
      </DropdownMenu>
      <Inbox />
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <button type="button" class="ml-1 rounded-full outline-none focus-visible:ring-3 focus-visible:ring-ring/50" :aria-label="t('shell.account')">
            <Avatar class="size-8 border">
              <AvatarFallback class="bg-tone-blue text-xs font-semibold text-tone-blue-foreground">
                {{ [...profile.name][0] ?? '?' }}
              </AvatarFallback>
            </Avatar>
          </button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="w-60">
          <DropdownMenuLabel class="font-normal">
            <span class="block truncate font-semibold">{{ profile.name }}</span>
            <span class="block truncate text-xs text-muted-foreground">{{ profile.detail }}</span>
          </DropdownMenuLabel>
          <DropdownMenuSeparator />
          <DropdownMenuItem as-child>
            <Link v-bind="settings.link">
              <Settings />
              {{ settings.label }}
            </Link>
          </DropdownMenuItem>
          <DropdownMenuItem as-child>
            <Link to="/docs" target="_blank">
              <BookOpen />
              {{ t('docs.title') }}
            </Link>
          </DropdownMenuItem>
          <DropdownMenuSub>
            <DropdownMenuSubTrigger>
              <Languages />
              {{ t('shell.language') }}
            </DropdownMenuSubTrigger>
            <DropdownMenuSubContent class="w-40">
              <DropdownMenuRadioGroup v-model="language">
                <DropdownMenuRadioItem v-for="item in languages" :key="item.value" :value="item.value">
                  {{ item.label }}
                </DropdownMenuRadioItem>
              </DropdownMenuRadioGroup>
            </DropdownMenuSubContent>
          </DropdownMenuSub>
          <DropdownMenuSub>
            <DropdownMenuSubTrigger>
              <Sun class="dark:hidden" />
              <Moon class="hidden dark:block" />
              {{ t('shell.theme') }}
            </DropdownMenuSubTrigger>
            <DropdownMenuSubContent class="w-40">
              <DropdownMenuRadioGroup v-model="mode">
                <DropdownMenuRadioItem v-for="item in modes" :key="item.value" :value="item.value">
                  <component :is="item.icon" class="text-muted-foreground" />
                  {{ t(`shell.modes.${item.value}`) }}
                </DropdownMenuRadioItem>
              </DropdownMenuRadioGroup>
            </DropdownMenuSubContent>
          </DropdownMenuSub>
          <DropdownMenuSeparator />
          <DropdownMenuItem @select="signout()">
            <LogOut />
            {{ t('shell.logout') }}
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </div>
  </header>
</template>
