<script setup lang="ts">
import { Bell, BookOpen, CircleHelp, Command, LifeBuoy } from '@lucide/vue'
import { useTime } from '@skillroute/composables'
import { Badge } from '@skillroute/shadcn/components/badge'
import { Button } from '@skillroute/shadcn/components/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuShortcut,
  DropdownMenuTrigger,
} from '@skillroute/shadcn/components/dropdown-menu'
import { Popover, PopoverContent, PopoverTrigger } from '@skillroute/shadcn/components/popover'
import { Tooltip, TooltipContent, TooltipTrigger } from '@skillroute/shadcn/components/tooltip'
import { Link } from '@tanstack/vue-router'
import { useStorage } from '@vueuse/core'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Logo } from '../../../components'
import { useRecent } from '../../../composables'
import { subject, versionOf } from '../../../utils'
import { useArea, useAreas } from './menu'

const emit = defineEmits<{ command: [] }>()

const { t } = useI18n()
const time = useTime()
const area = useArea()
const areas = useAreas()

const recent = useRecent()
const seen = useStorage('skillroute.seen', 0)
const events = computed(() => recent.data.value?.events ?? [])
const unread = computed(() => events.value.filter((event) => event.id > seen.value).length)
const notifications = computed(() =>
  events.value.slice(0, 4).map((event) => ({
    id: event.id,
    title: [event.actor, t(`action.${event.action}`), subject(event), event.version && versionOf({ id: event.version, label: event.label })].filter(Boolean).join(' · '),
    meta: time(event.at),
  })),
)
const read = () => {
  seen.value = events.value[0]?.id ?? seen.value
}

const button = 'size-9 rounded-xl text-foreground/60 hover:bg-card hover:text-foreground'
</script>

<template>
  <nav class="flex w-14 shrink-0 flex-col items-center gap-2 py-3" :aria-label="t('shell.navigation')">
    <Tooltip v-for="item in areas" :key="item.key">
      <TooltipTrigger as-child>
        <Button
          variant="ghost"
          size="icon"
          as-child
          :class="[button, item.key === area.key && 'bg-primary/10 text-primary hover:bg-primary/10 hover:text-primary']"
        >
          <Link v-bind="item.home" :aria-label="item.label" :aria-current="item.key === area.key ? 'true' : undefined">
            <component :is="item.icon" />
          </Link>
        </Button>
      </TooltipTrigger>
      <TooltipContent side="right">
        {{ item.label }}
      </TooltipContent>
    </Tooltip>
    <div class="mt-auto flex flex-col items-center gap-2">
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <Button variant="ghost" size="icon" :class="button" :aria-label="t('shell.help')">
            <CircleHelp />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent side="right" align="end" class="w-52">
          <DropdownMenuLabel>{{ t('shell.help') }}</DropdownMenuLabel>
          <DropdownMenuSeparator />
          <DropdownMenuItem>
            <BookOpen />
            {{ t('shell.docs') }}
          </DropdownMenuItem>
          <DropdownMenuItem @select="emit('command')">
            <Command />
            {{ t('shell.command') }}
            <DropdownMenuShortcut>⌘K</DropdownMenuShortcut>
          </DropdownMenuItem>
          <DropdownMenuItem>
            <LifeBuoy />
            {{ t('shell.support') }}
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
      <Popover>
        <PopoverTrigger as-child>
          <Button variant="ghost" size="icon" class="relative" :class="button" :aria-label="t('shell.notifications')">
            <Bell />
            <span v-if="unread" class="absolute top-2 right-2.5 size-1.5 rounded-full bg-bad ring-2 ring-background" aria-hidden="true" />
          </Button>
        </PopoverTrigger>
        <PopoverContent side="right" align="end" class="w-80 p-0">
          <div class="flex items-center justify-between gap-2 border-b px-4 py-3">
            <span class="flex items-center gap-2 font-semibold">
              {{ t('shell.notifications') }}
              <Badge v-if="unread" variant="blue">
                {{ t('shell.unread', { n: unread }) }}
              </Badge>
            </span>
            <Button variant="ghost" size="xs" :disabled="!unread" @click="read">
              {{ t('shell.read') }}
            </Button>
          </div>
          <div class="p-4">
            <ul v-if="notifications.length" class="divide-y">
              <li v-for="item in notifications" :key="item.id" class="py-2.5 first:pt-0 last:pb-0">
                <p class="truncate font-medium">
                  {{ item.title }}
                </p>
                <p class="truncate text-xs text-muted-foreground">
                  {{ item.meta }}
                </p>
              </li>
            </ul>
            <p v-else class="py-6 text-center text-muted-foreground">
              {{ t('ui.quiet') }}
            </p>
          </div>
        </PopoverContent>
      </Popover>
      <Link to="/" class="mt-1 grid size-9 place-items-center rounded-xl bg-foreground text-background outline-none focus-visible:ring-3 focus-visible:ring-ring/50" :aria-label="t('app.name')">
        <Logo class="size-6" />
      </Link>
    </div>
  </nav>
</template>
