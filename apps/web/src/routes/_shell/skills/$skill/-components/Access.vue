<script setup lang="ts">
import { Share2, ToggleRight } from '@lucide/vue'
import { Enum, Panel } from '@skillroute/components'
import { ingest } from '@skillroute/queries'
import { Button, Item, ItemActions, ItemContent, ItemDescription, ItemGroup, ItemTitle } from '@skillroute/shadcn'
import { Link } from '@tanstack/vue-router'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Verdict } from '../../../../../components'
import { applies, chosen, ordered, useRules } from '../../../../../composables'
import { personal } from '../../../../../utils'
import Grants from './Grants.vue'
import { useSkill } from './skill'
import Visibility from './Visibility.vue'

const props = defineProps<{ skill: string }>()

const emit = defineEmits<{ share: [] }>()

const { t } = useI18n()
const { path, detail, can } = useSkill(() => props.skill)
const { principal, target, explain } = useRules()

const own = computed(() => personal(path.value))
const availability = ingest.useListAvailability()
const rules = computed(() => ordered((availability.data.value?.rules ?? []).filter((rule) => !chosen(rule) && applies(rule, path.value))))
</script>

<template>
  <div v-if="detail" class="flex flex-col gap-4">
    <Panel :title="t('skill.access.visibility')">
      <Visibility :skill="path" />
    </Panel>

    <Panel v-if="!own" :title="t('skill.access.grants')" :description="t('skill.access.grantsNote')">
      <template v-if="can('iam.bindings.write')" #actions>
        <Button variant="ghost" size="xs" class="text-muted-foreground" @click="emit('share')">
          <Share2 />
          {{ t('share.open') }}
        </Button>
      </template>
      <Grants :skill="path" />
    </Panel>

    <Panel :title="t('skill.access.availability')" :description="t('skill.access.availabilityNote')">
      <template #actions>
        <Button variant="ghost" size="xs" class="text-muted-foreground" as-child>
          <Link to="/availability">
            <ToggleRight />
            {{ t('shell.pages.availability') }}
          </Link>
        </Button>
      </template>
      <div class="flex flex-wrap items-center gap-x-4 gap-y-2 rounded-lg bg-muted/60 px-4 py-3">
        <span class="font-medium">{{ t('skill.access.mine') }}</span>
        <Verdict :verdict="detail.availability" :skill="path" />
        <span class="text-xs text-muted-foreground">{{ explain(detail.availability) }}</span>
      </div>
      <p v-if="own" class="text-muted-foreground">
        {{ t('skill.access.space') }}
      </p>
      <ItemGroup v-else-if="rules.length" class="-mx-2 gap-0.5">
        <Item v-for="rule in rules" :key="rule.id" size="sm" class="px-2 py-2">
          <ItemContent class="min-w-0 gap-0.5">
            <ItemTitle class="font-normal">
              {{ principal(rule) }}
            </ItemTitle>
            <ItemDescription class="truncate text-xs">
              {{ target(rule) }}
            </ItemDescription>
          </ItemContent>
          <ItemActions>
            <Enum kind="tier" :value="rule.tier" />
          </ItemActions>
        </Item>
      </ItemGroup>
      <p v-else class="text-muted-foreground">
        {{ t('skill.access.unruled') }}
      </p>
    </Panel>
  </div>
</template>
