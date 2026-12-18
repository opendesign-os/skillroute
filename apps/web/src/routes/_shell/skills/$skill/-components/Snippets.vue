<script setup lang="ts">
import { Enum, Panel } from '@skillroute/components'
import { useTime } from '@skillroute/composables'
import { ingest } from '@skillroute/queries'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Snippet } from '../../../../../components'
import { absolute, basename, entry } from '../../../../../utils'
import { useSkill } from './skill'

const props = defineProps<{ skill: string }>()

const { t } = useI18n()
const time = useTime()
const { path, key, detail, newest } = useSkill(() => props.skill)

const latest = ingest.useGetVersion(key, () => newest.value ?? '', { query: { enabled: () => Boolean(newest.value) } })
const scan = computed(() => latest.data.value?.reviews.find((review) => review.kind === 'scan'))

const snippets = computed(() => [
  { key: 'uri', value: absolute(path.value) },
  ...(detail.value?.listed ? [{ key: 'command', value: `/${basename(path.value)}` }] : []),
  { key: 'load', value: JSON.stringify({ name: 'load', arguments: { uri: entry(path.value) } }) },
])
</script>

<template>
  <div class="flex min-w-0 flex-col gap-4">
    <Panel :title="t('skill.snippets.title')" :description="t('skill.snippets.description')">
      <Snippet v-for="snippet in snippets" :key="snippet.key" :label="t(`skill.snippets.${snippet.key}`)" :value="snippet.value" />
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
