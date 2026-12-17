<script setup lang="ts">
import { Copy } from '@lucide/vue'
import { Enum, Panel } from '@skillroute/components'
import { useCopy, useTime } from '@skillroute/composables'
import { ingest } from '@skillroute/queries'
import { Button } from '@skillroute/shadcn'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { absolute, basename } from '../../../../../utils'
import { useSkill } from './skill'

const props = defineProps<{ skill: string }>()

const { t } = useI18n()
const copy = useCopy()
const time = useTime()
const { path, key, detail, newest } = useSkill(() => props.skill)

const latest = ingest.useGetVersion(key, () => newest.value ?? '', { query: { enabled: () => Boolean(newest.value) } })
const scan = computed(() => latest.data.value?.reviews.find((review) => review.kind === 'scan'))

const snippets = computed(() => [
  { key: 'uri', value: absolute(path.value) },
  ...(detail.value?.listed ? [{ key: 'command', value: `/${basename(path.value)}` }] : []),
  { key: 'load', value: JSON.stringify({ name: 'load', arguments: { uri: absolute(path.value) } }) },
])
</script>

<template>
  <div class="flex min-w-0 flex-col gap-4">
    <Panel :title="t('skill.snippets.title')" :description="t('skill.snippets.description')">
      <div v-for="snippet in snippets" :key="snippet.key" class="space-y-1.5">
        <p class="text-xs text-muted-foreground">
          {{ t(`skill.snippets.${snippet.key}`) }}
        </p>
        <div class="flex items-start gap-2 rounded-lg border bg-muted/60 p-2.5">
          <code class="min-w-0 flex-1 font-mono text-xs leading-relaxed break-all">{{ snippet.value }}</code>
          <Button variant="ghost" size="icon-xs" :aria-label="t('ui.copy')" @click="copy(snippet.value)">
            <Copy />
          </Button>
        </div>
      </div>
    </Panel>
    <Panel :title="t('skill.scan')">
      <div v-if="scan" class="flex items-center gap-2">
        <Enum kind="verdict" :value="scan.verdict" dot />
        <span class="text-xs text-muted-foreground">{{ time(scan.created_at) }}</span>
      </div>
      <p v-else class="text-muted-foreground">
        {{ t('skill.unscanned') }}
      </p>
    </Panel>
  </div>
</template>
