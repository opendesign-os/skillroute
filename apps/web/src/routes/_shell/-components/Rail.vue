<script setup lang="ts">
import { Logo } from '@skillroute/components'
import { Button, Tooltip, TooltipContent, TooltipTrigger } from '@skillroute/shadcn'
import { Link } from '@tanstack/vue-router'
import { useI18n } from 'vue-i18n'
import { useArea, useAreas } from './menu'

const { t } = useI18n()
const area = useArea()
const areas = useAreas()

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
    <Link to="/" class="mt-auto grid size-9 place-items-center rounded-xl bg-foreground text-background outline-none focus-visible:ring-3 focus-visible:ring-ring/50" :aria-label="t('app.name')">
      <Logo class="size-6" />
    </Link>
  </nav>
</template>
