<script setup lang="ts">
import { ArrowRight, ArrowRightLeft } from '@lucide/vue'
import { Panel, Tag } from '@skillroute/components'
import { useAgo } from '@skillroute/composables'
import { Button } from '@skillroute/shadcn/components/button'
import { Item, ItemActions, ItemContent, ItemGroup } from '@skillroute/shadcn/components/item'
import { Link } from '@tanstack/vue-router'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Uri from '../../../../../components/Uri.vue'
import { actions, digest, versionOf } from '../../../../../display'
import { detailOfVersion, effectiveOf, eventsOf, now } from '../../../../../samples'
import { fields, list, useSkill } from './skill'

const props = defineProps<{ skill: string }>()

const emit = defineEmits<{ move: [] }>()

const { t } = useI18n()
const ago = useAgo(() => now)
const { path, detail, access, pointers } = useSkill(() => props.skill)

const current = computed(() => {
  const stable = detail.value?.channels.find((channel) => channel.name === 'stable')?.version
  return stable ? detailOfVersion(path.value, stable) : undefined
})

const effective = computed(() => {
  const values = effectiveOf(path.value)
  return fields.map((field) => ({ field, values: list(values[field]), overridden: detail.value?.overrides[field] !== undefined }))
})

const frontmatter = computed(() =>
  Object.entries(current.value?.frontmatter ?? {}).flatMap(([key, value]) =>
    value && typeof value === 'object'
      ? Object.entries(value as Record<string, unknown>).map(([inner, item]) => ({ key: `${key}.${inner}`, value: String(item) }))
      : [{ key, value: String(value) }],
  ),
)

const history = computed(() => eventsOf(path.value).slice(0, 5))
</script>

<template>
  <div class="grid items-start gap-4 xl:grid-cols-[1.55fr_1fr]">
    <div class="flex min-w-0 flex-col gap-4">
      <Panel :title="t('skill.effective')">
        <template #actions>
          <span class="text-xs text-muted-foreground">{{ t('skill.effectiveNote', { version: current ? versionOf(current) : '—' }) }}</span>
        </template>
        <dl class="divide-y">
          <div v-for="row in effective" :key="row.field" class="grid grid-cols-[7rem_1fr] gap-4 py-3 first:pt-0 last:pb-0">
            <dt class="flex items-start gap-1.5 text-muted-foreground">
              {{ t(`field.${row.field}`) }}
              <Tag v-if="row.overridden" tone="blue">
                {{ t('skill.overridden') }}
              </Tag>
            </dt>
            <dd class="min-w-0">
              <span v-if="!row.values.length" class="text-muted-foreground">{{ t('ui.none') }}</span>
              <span v-else-if="row.field === 'domain'">{{ row.values[0] }}</span>
              <span v-else-if="row.field === 'tags'" class="flex flex-wrap gap-1">
                <Tag v-for="value in row.values" :key="value">{{ value }}</Tag>
              </span>
              <ul v-else-if="row.field === 'requires'" class="space-y-1">
                <li v-for="value in row.values" :key="value">
                  <Uri :uri="value" />
                </li>
              </ul>
              <ul v-else class="space-y-1 text-[13px]">
                <li v-for="value in row.values" :key="value" class="truncate">
                  {{ value }}
                </li>
              </ul>
            </dd>
          </div>
        </dl>
      </Panel>
      <Panel :title="t('skill.frontmatter')">
        <dl class="divide-y">
          <div v-for="row in frontmatter" :key="row.key" class="grid grid-cols-[10rem_1fr] gap-4 py-2.5 first:pt-0 last:pb-0">
            <dt class="font-mono text-xs leading-5 text-muted-foreground">
              {{ row.key }}
            </dt>
            <dd class="min-w-0 break-words">
              {{ row.value }}
            </dd>
          </div>
        </dl>
      </Panel>
    </div>
    <div class="flex min-w-0 flex-col gap-4">
      <Panel :title="t('skill.channels')">
        <template v-if="access.can('write')" #actions>
          <Button variant="ghost" size="xs" class="text-muted-foreground" @click="emit('move')">
            <ArrowRightLeft />
            {{ t('skill.menu.move') }}
          </Button>
        </template>
        <ItemGroup v-if="pointers.length" class="-mx-2 gap-0.5">
          <Item v-for="pointer in pointers" :key="pointer.name" size="sm" class="px-2 py-2.5" as-child>
            <Link to="/skills/$skill/versions/$version" :params="{ skill: path, version: pointer.label }">
              <ItemContent class="flex-row items-center gap-3">
                <Tag tone="blue">
                  {{ pointer.name }}
                </Tag>
                <ArrowRight class="size-3.5 text-muted-foreground" aria-hidden="true" />
                <span class="font-mono font-medium">{{ pointer.label }}</span>
              </ItemContent>
              <ItemActions>
                <span class="truncate font-mono text-xs text-muted-foreground" :title="pointer.version">{{ digest(pointer.version) }}</span>
              </ItemActions>
            </Link>
          </Item>
        </ItemGroup>
        <p v-else class="py-4 text-center text-muted-foreground">
          {{ t('skill.unpointed') }}
        </p>
      </Panel>
      <Panel :title="t('skill.history')">
        <ul class="space-y-3">
          <li v-for="event in history" :key="event.id" class="flex items-start gap-3">
            <Tag :tone="actions[event.action] ?? 'gray'">
              {{ t(`action.${event.action}`) }}
            </Tag>
            <span class="min-w-0 flex-1">
              <span class="block truncate font-mono text-xs">{{ event.version || '—' }}</span>
              <span class="block truncate text-xs text-muted-foreground">{{ event.actor }} · {{ ago(event.at) }}</span>
            </span>
          </li>
        </ul>
      </Panel>
    </div>
  </div>
</template>
