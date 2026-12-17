<script setup lang="ts">
import { ArrowRight, Boxes } from '@lucide/vue'
import { ingest } from '@skillroute/queries'
import { CommandEmpty, CommandGroup, CommandInput, CommandItem, CommandList, Kbd, useCommand } from '@skillroute/shadcn'
import { keepPreviousData } from '@tanstack/vue-query'
import { useNavigate } from '@tanstack/vue-router'
import { refDebounced } from '@vueuse/core'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { isUri, short } from '../../../utils'
import { useActions, useAreas } from './menu'

const emit = defineEmits<{ done: [] }>()

const { t } = useI18n()
const navigate = useNavigate()
const { filterState } = useCommand()
const areas = useAreas()
const actions = useActions()

const term = refDebounced(computed(() => filterState.search.trim()), 200)
const found = ingest.useListSkills(() => ({ q: term.value, limit: 8 }), { query: { enabled: () => term.value.length > 0, placeholderData: keepPreviousData } })
const skills = computed(() => (term.value ? (found.data.value?.skills ?? []) : []))
const target = computed(() => (isUri(filterState.search) ? short(filterState.search.trim()) : ''))

function open(skill: string) {
  emit('done')
  void navigate({ to: '/skills/$skill', params: { skill } })
}

function jump(event: KeyboardEvent) {
  if (!target.value) return
  event.preventDefault()
  open(target.value)
}
</script>

<template>
  <CommandInput :placeholder="t('shell.palette')" @keydown.enter="jump" />
  <CommandList>
    <div v-if="target" class="p-1">
      <button type="button" class="flex w-full items-center gap-2 rounded-sm bg-accent px-2 py-1.5 text-left text-sm text-accent-foreground outline-none" @click="open(target)">
        <ArrowRight class="size-4 text-muted-foreground" />
        {{ t('shell.open', { uri: target }) }}
        <Kbd class="ml-auto">↵</Kbd>
      </button>
    </div>
    <CommandEmpty v-else-if="!skills.length">
      {{ t('shell.nothing') }}
    </CommandEmpty>
    <div v-if="skills.length" class="p-1">
      <p class="px-2 py-1.5 text-xs font-medium text-muted-foreground">
        {{ t('shell.skills') }}
      </p>
      <CommandItem v-for="skill in skills" :key="`${term}:${skill.uri}`" :value="skill.uri" @select="open(short(skill.uri))">
        <Boxes />
        <span class="truncate">{{ short(skill.uri) }}</span>
        <span class="ml-auto max-w-56 truncate text-xs text-muted-foreground">{{ skill.description }}</span>
      </CommandItem>
    </div>
    <CommandGroup v-for="area in areas" :key="area.key" :heading="area.label">
      <CommandItem v-for="entry in area.pages" :key="entry.key" :value="`${area.key} ${entry.key}`" @select="emit('done'); navigate(entry.link)">
        <component :is="entry.icon" />
        {{ entry.label }}
      </CommandItem>
    </CommandGroup>
    <CommandGroup :heading="t('shell.quick')">
      <CommandItem v-for="item in actions" :key="item.key" :value="`quick ${item.key}`" @select="emit('done'); navigate(item.link)">
        <component :is="item.icon" />
        {{ item.label }}
      </CommandItem>
    </CommandGroup>
  </CommandList>
</template>
