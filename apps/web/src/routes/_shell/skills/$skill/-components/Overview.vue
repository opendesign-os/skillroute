<script setup lang="ts">
import { ArrowRight, ArrowRightLeft, Signpost } from '@lucide/vue'
import { Enum, Notice, Panel } from '@skillroute/components'
import { useLabel } from '@skillroute/composables'
import { ingest } from '@skillroute/queries'
import { Badge, Button, Item, ItemActions, ItemContent, ItemDescription, ItemGroup, ItemSeparator, ItemTitle } from '@skillroute/shadcn'
import { Link } from '@tanstack/vue-router'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Uri } from '../../../../../components'
import { digest, fields, label } from '../../../../../utils'
import { list, useSkill } from './skill'

const props = defineProps<{ skill: string }>()

const emit = defineEmits<{ move: [] }>()

const { t } = useI18n()
const display = useLabel()
const { path, key, detail, can, stable, pointers } = useSkill(() => props.skill)

const version = ingest.useGetVersion(key, () => stable.value ?? '', { query: { enabled: () => Boolean(stable.value) } })
const current = computed(() => (stable.value ? version.data.value : undefined))

const effective = computed(() => fields.map((field) => ({ field, values: list(current.value?.effective[field]), overridden: detail.value?.overrides[field] !== undefined })))

const frontmatter = computed(() =>
  Object.entries(current.value?.frontmatter ?? {}).flatMap(([name, value]) =>
    value && typeof value === 'object'
      ? Object.entries(value as Record<string, unknown>).map(([inner, item]) => ({ key: `${name}.${inner}`, value: String(item) }))
      : [{ key: name, value: String(value) }],
  ),
)
</script>

<template>
  <div class="flex min-w-0 flex-col gap-4">
    <Panel :title="t('skill.channels')" :description="t('skill.channelsNote')">
      <template v-if="can('skills.versions.write')" #actions>
        <Button variant="ghost" size="xs" class="text-muted-foreground" @click="emit('move')">
          <ArrowRightLeft />
          {{ t('skill.menu.move') }}
        </Button>
      </template>
      <ItemGroup v-if="pointers.length" class="-mx-2 gap-0.5">
        <Item v-for="pointer in pointers" :key="pointer.name" size="sm" class="px-2 py-2.5" as-child>
          <Link to="/skills/$skill/versions/$version" :params="{ skill: path, version: pointer.version }">
            <ItemContent class="flex-row items-center gap-3">
              <Enum kind="channel" :value="pointer.name" />
              <ArrowRight class="size-3.5 text-muted-foreground" aria-hidden="true" />
              <span class="font-mono font-medium">{{ pointer.caption }}</span>
            </ItemContent>
            <ItemActions>
              <span class="truncate font-mono text-xs text-muted-foreground" :title="pointer.version">{{ digest(pointer.version) }}</span>
            </ItemActions>
          </Link>
        </Item>
      </ItemGroup>
      <Notice v-else :icon="Signpost" :description="t('skill.unpointed')" />
    </Panel>
    <Panel v-if="current" :title="t('skill.effective')" :description="t('skill.effectiveNote', { version: label(current) })">
      <ItemGroup>
        <template v-for="(row, index) in effective" :key="row.field">
          <ItemSeparator v-if="index" class="my-3" />
          <Item size="sm" class="items-start p-0">
            <ItemContent class="min-w-0 flex-row items-start gap-4">
              <div class="flex w-28 shrink-0 flex-col items-start gap-1">
                <ItemTitle class="font-normal text-muted-foreground">
                  {{ t(`field.${row.field}`) }}
                </ItemTitle>
                <Badge v-if="row.overridden" variant="blue">
                  {{ t('skill.overridden') }}
                </Badge>
              </div>
              <div class="flex min-w-0 flex-1 flex-col gap-1">
                <span v-if="!row.values.length" class="text-muted-foreground">{{ t('ui.none') }}</span>
                <span v-else-if="row.field === 'domain'">{{ display('domain', row.values[0]!) }}</span>
                <span v-else-if="row.field === 'tags'" class="flex flex-wrap gap-1">
                  <Badge v-for="value in row.values" :key="value" variant="gray">{{ value }}</Badge>
                </span>
                <template v-else-if="row.field === 'requires'">
                  <Uri v-for="value in row.values" :key="value" :uri="value" />
                </template>
                <template v-else>
                  <span v-for="value in row.values" :key="value" class="truncate text-[13px]">{{ value }}</span>
                </template>
              </div>
            </ItemContent>
          </Item>
        </template>
      </ItemGroup>
    </Panel>
    <Panel v-if="current" :title="t('skill.frontmatter')">
      <ItemGroup>
        <template v-for="(row, index) in frontmatter" :key="row.key">
          <ItemSeparator v-if="index" class="my-2.5" />
          <Item size="sm" class="items-start p-0">
            <ItemContent class="min-w-0 flex-row items-start gap-4">
              <ItemDescription class="w-40 shrink-0 font-mono text-xs leading-5">
                {{ row.key }}
              </ItemDescription>
              <span class="min-w-0 flex-1 break-words">{{ row.value }}</span>
            </ItemContent>
          </Item>
        </template>
      </ItemGroup>
    </Panel>
  </div>
</template>
