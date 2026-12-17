<script setup lang="ts">
import { Boxes, ChevronRight, Upload } from '@lucide/vue'
import { Notice, Page, Panel, Strip } from '@skillroute/components'
import * as models from '@skillroute/models'
import { Button, Item, ItemContent, ItemDescription, ItemTitle } from '@skillroute/shadcn'
import { Link } from '@tanstack/vue-router'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Problem } from '../../components'
import { useCatalog } from '../../composables'
import { useQueue } from './-components'

const { t, n } = useI18n()
const { skills, diagnoses } = useCatalog()
const queue = useQueue()

const listings = computed(() => skills.data.value ?? [])
const opened = computed(() => listings.value.filter((skill) => skill.availability?.on).length)
const pending = computed(() => queue.value.versions.length + queue.value.visibility.length)

const metrics = computed(() => [
  { label: t('overview.metrics.on'), value: n(opened.value, 'integer'), detail: t('overview.metrics.visible', { n: n(listings.value.length, 'integer'), off: n(listings.value.length - opened.value, 'integer') }) },
  ...(pending.value
    ? [{ label: t('overview.metrics.pending'), value: n(pending.value, 'integer'), detail: t('overview.metrics.queue', { versions: n(queue.value.versions.length, 'integer'), visibility: n(queue.value.visibility.length, 'integer') }) }]
    : []),
])

const symptoms = computed(() => models.Symptom.options.map((symptom) => ({ symptom, count: diagnoses.value.filter((item) => item.symptom === symptom).length })))
</script>

<template>
  <Page :title="t('overview.title')" :description="t('overview.description')">
    <Problem v-if="skills.isError.value" :error="skills.error.value" class="rounded-xl bg-card shadow-card" @retry="skills.refetch()" />
    <Notice v-else-if="skills.isSuccess.value && !listings.length" :icon="Boxes" :title="t('skills.first')" :description="t('skills.firstNote')">
      <Button size="sm" as-child>
        <Link to="/upload">
          <Upload />
          {{ t('skills.upload') }}
        </Link>
      </Button>
    </Notice>
    <template v-else>
      <Strip :items="metrics" />

      <Panel :title="t('overview.health')" :description="t('overview.healthNote')">
        <template #actions>
          <Button variant="ghost" size="xs" class="text-muted-foreground" as-child>
            <Link to="/health">
              {{ t('ui.view') }}
              <ChevronRight />
            </Link>
          </Button>
        </template>
        <div class="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
          <Item v-for="item in symptoms" :key="item.symptom" size="sm" class="items-start rounded-lg bg-muted/60 hover:bg-muted" as-child>
            <Link to="/health" :search="{ tab: item.symptom }">
              <ItemContent class="gap-1.5">
                <ItemTitle class="w-full justify-between">
                  {{ t(`health.tabs.${item.symptom}`) }}
                  <span class="text-lg font-semibold tabular-nums" :class="item.count ? 'text-bad' : 'text-muted-foreground'">{{ n(item.count, 'integer') }}</span>
                </ItemTitle>
                <ItemDescription class="text-xs">
                  {{ t(`health.suggestions.${item.symptom}`) }}
                </ItemDescription>
              </ItemContent>
            </Link>
          </Item>
        </div>
      </Panel>
    </template>
  </Page>
</template>
