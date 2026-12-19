<script setup lang="ts">
import { FolderTree, Layers } from '@lucide/vue'
import { Page, Picker } from '@skillroute/components'
import * as models from '@skillroute/models'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Report } from '../../../components'
import { useNamespaces, useSearchParams } from '../../../composables'

const { t } = useI18n()
const { search, update } = useSearchParams('/_shell/usage/')
const known = useNamespaces()

const filter = computed(() => {
  const { namespace, source } = search.value
  return { ...(namespace === 'all' ? {} : { skill_uri: `${namespace}/*` }), ...(source === 'all' ? {} : { source }) }
})
const namespaces = computed(() => {
  const paths = new Set(known.value)
  if (search.value.namespace !== 'all') paths.add(search.value.namespace)
  return [{ value: 'all', label: t('usage.namespaces') }, ...[...paths].sort().map((path) => ({ value: path, label: path }))]
})
const sources = computed(() => [
  { value: 'all' as const, label: t('usage.sources') },
  ...models.router.GetUsageParams.shape.source.unwrap().options.map((value) => ({ value, label: t(`source.${value}`) })),
])
</script>

<template>
  <Page :title="t('usage.title')" :description="t('usage.description')">
    <Report :search="search" :filter="filter" :breakdowns="models.Breakdown.options" hosts @update="update">
      <template #filters>
        <Picker :model-value="search.namespace" :options="namespaces" :label="t('term.namespace')" :icon="FolderTree" @update:model-value="(namespace) => update({ namespace })" />
        <Picker :model-value="search.source" :options="sources" :label="t('term.source')" :icon="Layers" @update:model-value="(source) => update({ source })" />
      </template>
    </Report>
  </Page>
</template>
