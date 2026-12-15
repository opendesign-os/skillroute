<script setup lang="ts">
import { Languages, LogOut, Moon, PanelLeftOpen, Search, ShieldCheck, Sun, Zap } from '@lucide/vue'
import { useLanguage, useTheme } from '@skillroute/composables'
import { Avatar, AvatarFallback } from '@skillroute/shadcn/components/avatar'
import { Breadcrumb, BreadcrumbItem, BreadcrumbLink, BreadcrumbList, BreadcrumbPage, BreadcrumbSeparator } from '@skillroute/shadcn/components/breadcrumb'
import { Button } from '@skillroute/shadcn/components/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@skillroute/shadcn/components/dropdown-menu'
import { Kbd } from '@skillroute/shadcn/components/kbd'
import { useSidebar } from '@skillroute/shadcn/components/sidebar'
import { Link } from '@tanstack/vue-router'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useViewer } from '../../../composables'
import { signout } from '../../../utils'
import { useActions, useArea, usePage } from './menu'

const emit = defineEmits<{ search: [] }>()

const { t } = useI18n()
const { open, setOpen } = useSidebar()
const area = useArea()
const page = usePage()
const actions = useActions()
const { language, languages } = useLanguage()
const theme = useTheme()
const toggle = () => (theme.value = theme.value === 'dark' ? 'light' : 'dark')
const { profile, platform, reviewer, owned } = useViewer()
const persona = computed(() => {
  if (platform.value) return 'platform'
  if (reviewer.value) return 'reviewer'
  if (owned.value.some((item) => item.role === 'admin' && item.prefix !== profile.value.user)) return 'admin'
  return owned.value.some((item) => item.prefix !== profile.value.user) ? 'write' : 'read'
})
</script>

<template>
  <header class="flex h-14 shrink-0 items-center gap-3 border-b px-5">
    <Button v-if="!open" variant="ghost" size="icon-sm" class="text-muted-foreground" :aria-label="t('shell.expand')" @click="setOpen(true)">
      <PanelLeftOpen />
    </Button>
    <Breadcrumb>
      <BreadcrumbList class="flex-nowrap text-[13px]">
        <BreadcrumbItem>
          <BreadcrumbLink as-child>
            <Link v-bind="area.home" class="flex items-center gap-1.5 text-muted-foreground/80">
              <component :is="area.icon" class="size-3.5" />
              {{ area.label }}
            </Link>
          </BreadcrumbLink>
        </BreadcrumbItem>
        <BreadcrumbSeparator />
        <BreadcrumbItem>
          <BreadcrumbPage class="rounded-md bg-muted px-2 py-1 font-medium">
            {{ page ? t(`shell.pages.${page}`) : '' }}
          </BreadcrumbPage>
        </BreadcrumbItem>
      </BreadcrumbList>
    </Breadcrumb>
    <button
      type="button"
      class="ml-3 flex h-8 w-56 items-center gap-2 rounded-lg border border-input px-2.5 text-[13px] text-muted-foreground transition-colors outline-none hover:bg-muted/60 focus-visible:ring-3 focus-visible:ring-ring/50"
      @click="emit('search')"
    >
      <Search class="size-3.5 shrink-0" aria-hidden="true" />
      <span class="truncate">{{ t('shell.search') }}</span>
      <Kbd class="ml-auto bg-transparent">⌘+K</Kbd>
    </button>
    <div class="ml-auto flex items-center gap-1.5">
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
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <button type="button" class="rounded-full outline-none focus-visible:ring-3 focus-visible:ring-ring/50" :aria-label="t('shell.account')">
            <Avatar class="size-8 border">
              <AvatarFallback class="bg-tone-blue text-xs font-semibold text-tone-blue-foreground">
                {{ [...profile.name][0] ?? '?' }}
              </AvatarFallback>
            </Avatar>
          </button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="w-64">
          <DropdownMenuLabel class="font-normal">
            <span class="block font-semibold">{{ profile.name }}</span>
            <span class="block text-xs text-muted-foreground">{{ profile.email || profile.user }}</span>
          </DropdownMenuLabel>
          <DropdownMenuSeparator />
          <DropdownMenuLabel class="flex items-center gap-2 text-xs font-normal text-muted-foreground">
            <ShieldCheck class="size-3.5" />
            {{ t(`persona.${persona}`) }}
          </DropdownMenuLabel>
          <DropdownMenuSeparator />
          <DropdownMenuItem @select="signout()">
            <LogOut />
            {{ t('shell.logout') }}
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
      <Button variant="ghost" size="icon-sm" :aria-label="t('shell.theme')" @click="toggle">
        <Sun v-if="theme === 'dark'" />
        <Moon v-else />
      </Button>
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <Button size="icon-sm" class="bg-foreground bg-none text-background hover:bg-foreground/90" :aria-label="t('shell.quick')">
            <Zap />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="w-52">
          <DropdownMenuLabel>{{ t('shell.quick') }}</DropdownMenuLabel>
          <DropdownMenuSeparator />
          <DropdownMenuItem v-for="item in actions" :key="item.key" as-child>
            <Link v-bind="item.link">
              <component :is="item.icon" />
              {{ item.label }}
            </Link>
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </div>
  </header>
</template>
