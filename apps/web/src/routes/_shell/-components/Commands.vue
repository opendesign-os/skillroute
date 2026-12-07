<script setup lang="ts">
import { ArrowRight, Boxes } from '@lucide/vue'
import { CommandEmpty, CommandGroup, CommandInput, CommandItem, CommandList, useCommand } from '@skillroute/shadcn/components/command'
import { Kbd } from '@skillroute/shadcn/components/kbd'
import { useNavigate } from '@tanstack/vue-router'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useSkills } from '../../../composables'
import { isUri, short } from '../../../utils'
import { useActions, useAreas } from './menu'

const emit = defineEmits<{ done: [] }>()

const { t } = useI18n()
const navigate = useNavigate()
const { filterState } = useCommand()
const areas = useAreas()
const actions = useActions()
const catalog = useSkills()
const skills = computed(() => catalog.data.value ?? [])

const target = computed(() => (isUri(filterState.search) && !filterState.filtered.count ? short(filterState.search.trim()) : ''))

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
    <CommandEmpty v-else>
      {{ t('shell.nothing') }}
    </CommandEmpty>
    <CommandGroup v-for="area in areas" :key="area.key" :heading="area.label">
      <template v-for="section in area.sections" :key="section.key">
        <CommandItem v-for="entry in section.entries" :key="entry.key" :value="`${area.key} ${entry.key}`" @select="emit('done'); navigate(entry.link)">
          <component :is="entry.icon" />
          {{ entry.label }}
        </CommandItem>
      </template>
    </CommandGroup>
    <CommandGroup :heading="t('shell.skills')">
      <CommandItem v-for="skill in skills" :key="skill.uri" :value="skill.uri" @select="open(short(skill.uri))">
        <Boxes />
        {{ short(skill.uri) }}
        <span class="sr-only">{{ skill.uri }}</span>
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
