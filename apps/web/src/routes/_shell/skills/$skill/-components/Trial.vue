<script setup lang="ts">
import { Copy } from '@lucide/vue'
import { Enum } from '@skillroute/components'
import { useCopy, useTime } from '@skillroute/composables'
import { Button, Item, ItemActions, ItemContent, ItemGroup, ItemTitle } from '@skillroute/shadcn'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Modal } from '../../../../../components'
import { absolute, label } from '../../../../../utils'
import { useSkill } from './skill'

const props = defineProps<{ skill: string }>()

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const time = useTime()
const copy = useCopy()
const { path, versions } = useSkill(() => props.skill)

const unreviewed = computed(() => versions.value.filter((version) => version.state === 'draft' || version.state === 'review'))
const call = (version: string) => JSON.stringify({ name: 'load', arguments: { uri: absolute(path.value), version } })
</script>

<template>
  <Modal v-model:open="open" :title="t('skill.trial.title')" :description="t('skill.trial.description')">
    <ItemGroup class="-mx-2">
      <Item v-for="version in unreviewed" :key="version.id" size="sm" class="px-2 py-2">
        <ItemContent class="flex-row items-center gap-3">
          <ItemTitle class="font-mono">
            {{ label(version) }}
          </ItemTitle>
          <Enum kind="state" :value="version.state" dot />
        </ItemContent>
        <ItemActions class="text-xs text-muted-foreground">
          {{ time(version.created_at) }}
          <Button type="button" variant="ghost" size="icon-xs" :aria-label="t('ui.copy')" @click="copy(call(version.id))">
            <Copy />
          </Button>
        </ItemActions>
      </Item>
    </ItemGroup>
    <p class="text-xs text-muted-foreground">
      {{ t('skill.trial.note') }}
    </p>
  </Modal>
</template>
