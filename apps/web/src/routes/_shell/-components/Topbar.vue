<script setup lang="ts">
import { ArrowLeftRight, Building2, Languages, LogOut, Moon, PanelLeftOpen, Search, Settings, Sun } from '@lucide/vue'
import { useLanguage, useTheme } from '@skillroute/composables'
import { Avatar, AvatarFallback, Breadcrumb, BreadcrumbItem, BreadcrumbLink, BreadcrumbList, BreadcrumbPage, BreadcrumbSeparator, Button, DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuRadioGroup, DropdownMenuRadioItem, DropdownMenuSeparator, DropdownMenuTrigger, Kbd, useSidebar } from '@skillroute/shadcn'
import { Link } from '@tanstack/vue-router'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useMe } from '../../../composables'
import { account, signin, signout } from '../../../utils'
import Inbox from './Inbox.vue'
import { useArea, useCrumbs } from './menu'

const emit = defineEmits<{ search: [] }>()

const { t } = useI18n()
const { open, setOpen } = useSidebar()
const area = useArea()
const crumbs = useCrumbs()
const { language, languages } = useLanguage()
const theme = useTheme()
const toggle = () => (theme.value = theme.value === 'dark' ? 'light' : 'dark')
const { tenant } = useMe()

const profile = computed(() => {
  const claims = account.value?.profile
  const user = claims?.preferred_username ?? ''
  return { name: claims?.name ?? user, detail: claims?.email ?? user }
})
</script>

<template>
  <header class="flex h-14 shrink-0 items-center gap-3 border-b px-5">
    <Button v-if="!open" variant="ghost" size="icon-sm" class="text-muted-foreground" :aria-label="t('shell.expand')" @click="setOpen(true)">
      <PanelLeftOpen />
    </Button>
    <Breadcrumb class="min-w-0">
      <BreadcrumbList class="flex-nowrap text-[13px]">
        <BreadcrumbItem>
          <BreadcrumbLink as-child>
            <Link v-bind="area.home" class="flex items-center gap-1.5 text-muted-foreground/80">
              <component :is="area.icon" class="size-3.5" />
              {{ area.label }}
            </Link>
          </BreadcrumbLink>
        </BreadcrumbItem>
        <template v-for="(crumb, index) in crumbs" :key="index">
          <BreadcrumbSeparator />
          <BreadcrumbItem class="min-w-0">
            <BreadcrumbLink v-if="crumb.link" as-child>
              <Link v-bind="crumb.link" class="truncate text-muted-foreground/80">
                {{ crumb.label }}
              </Link>
            </BreadcrumbLink>
            <BreadcrumbPage v-else class="truncate rounded-md bg-muted px-2 py-1 font-medium">
              {{ crumb.label }}
            </BreadcrumbPage>
          </BreadcrumbItem>
        </template>
      </BreadcrumbList>
    </Breadcrumb>
    <button
      type="button"
      class="ml-3 hidden h-8 w-56 shrink-0 items-center gap-2 rounded-lg border border-input px-2.5 text-[13px] text-muted-foreground transition-colors outline-none hover:bg-muted/60 focus-visible:ring-3 focus-visible:ring-ring/50 md:flex"
      @click="emit('search')"
    >
      <Search class="size-3.5 shrink-0" aria-hidden="true" />
      <span class="truncate">{{ t('shell.search') }}</span>
      <Kbd class="ml-auto bg-transparent">⌘K</Kbd>
    </button>
    <div class="ml-auto flex items-center gap-1.5">
      <span v-if="tenant" class="mr-1 hidden max-w-40 items-center gap-1.5 truncate rounded-md bg-muted px-2 py-1 text-xs text-muted-foreground lg:flex" :title="tenant.address">
        <Building2 class="size-3.5 shrink-0" aria-hidden="true" />
        <span class="truncate">{{ tenant.name }}</span>
      </span>
      <Inbox />
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <Button variant="ghost" size="icon-sm" :aria-label="t('shell.language')">
            <Languages />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="w-40">
          <DropdownMenuLabel class="text-xs font-normal text-muted-foreground">
            {{ t('shell.language') }}
          </DropdownMenuLabel>
          <DropdownMenuSeparator />
          <DropdownMenuRadioGroup v-model="language">
            <DropdownMenuRadioItem v-for="item in languages" :key="item.value" :value="item.value">
              {{ item.label }}
            </DropdownMenuRadioItem>
          </DropdownMenuRadioGroup>
        </DropdownMenuContent>
      </DropdownMenu>
      <Button variant="ghost" size="icon-sm" :aria-label="t('shell.theme')" @click="toggle">
        <Sun v-if="theme === 'dark'" />
        <Moon v-else />
      </Button>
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
        <DropdownMenuContent align="end" class="w-64">
          <DropdownMenuLabel class="font-normal">
            <span class="block truncate font-semibold">{{ profile.name }}</span>
            <span class="block truncate text-xs text-muted-foreground">{{ profile.detail }}</span>
          </DropdownMenuLabel>
          <DropdownMenuSeparator />
          <DropdownMenuLabel v-if="tenant" class="flex items-center gap-2 text-xs font-normal text-muted-foreground">
            <Building2 class="size-3.5" />
            <span class="truncate">{{ tenant.name }}</span>
          </DropdownMenuLabel>
          <DropdownMenuItem @select="signin(undefined, 'select_account')">
            <ArrowLeftRight />
            {{ t('shell.switch') }}
          </DropdownMenuItem>
          <DropdownMenuItem as-child>
            <Link to="/account">
              <Settings />
              {{ t('shell.pages.account') }}
            </Link>
          </DropdownMenuItem>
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
