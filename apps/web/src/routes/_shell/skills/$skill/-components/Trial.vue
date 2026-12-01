<script setup lang="ts">
import { Copy } from '@lucide/vue'
import { Tag } from '@skillroute/components'
import { useAgo, useCopy } from '@skillroute/composables'
import { Button } from '@skillroute/shadcn/components/button'
import { Item, ItemActions, ItemContent, ItemGroup, ItemTitle } from '@skillroute/shadcn/components/item'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Modal from '../../../../../components/Modal.vue'
import { states, uriOf, versionOf } from '../../../../../display'
import { now } from '../../../../../samples'
import { useSkill } from './skill'

const props = defineProps<{ skill: string }>()

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const ago = useAgo(() => now)
const copy = useCopy()
const { path, versions } = useSkill(() => props.skill)

const unreviewed = computed(() => versions.value.filter((version) => version.state === 'draft' || version.state === 'review'))
const uri = computed(() => uriOf(path.value))
</script>

<template>
  <Modal v-model:open="open" :title="t('skill.trial.title')" :description="t('skill.trial.description')">
    <ItemGroup class="-mx-2">
      <Item v-for="version in unreviewed" :key="version.id" size="sm" class="px-2 py-2">
        <ItemContent class="flex-row items-center gap-3">
          <ItemTitle class="font-mono">
            {{ versionOf(version) }}
          </ItemTitle>
          <Tag :tone="states[version.state]" dot>
            {{ t(`state.${version.state}`) }}
          </Tag>
        </ItemContent>
        <ItemActions class="text-xs text-muted-foreground">
          {{ version.created_by }} · {{ ago(version.created_at) }}
        </ItemActions>
      </Item>
    </ItemGroup>
    <div class="flex items-start gap-2 rounded-lg border bg-muted/60 p-3">
      <code class="min-w-0 flex-1 font-mono text-xs leading-relaxed break-all">{{ uri }}</code>
      <Button type="button" variant="ghost" size="icon-xs" :aria-label="t('ui.copy')" @click="copy(uri)">
        <Copy />
      </Button>
    </div>
    <p class="text-xs text-muted-foreground">
      {{ t('skill.trial.note') }}
    </p>
  </Modal>
</template>
