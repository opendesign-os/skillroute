<script setup lang="ts">
import { Binary, Boxes, RotateCcw, Server, Waypoints } from '@lucide/vue'
import { Metric, Page } from '@skillroute/components'
import { Button } from '@skillroute/shadcn/components/button'
import * as encoder from '@skillroute/queries/encoder'
import * as ingest from '@skillroute/queries/ingest'
import { Item, ItemActions, ItemContent, ItemDescription, ItemMedia, ItemTitle } from '@skillroute/shadcn/components/item'
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { Confirm } from '../../components'
import { useSkills } from '../../composables'

const { t, n } = useI18n()
const store = ingest.useHealth({ query: { staleTime: 10_000 } })
const index = encoder.useHealth({ query: { staleTime: 10_000 } })
const catalog = useSkills()

const status = (query: typeof store | typeof index, value: () => string) => {
  if (query.isError.value) return t('ops.down')
  return query.data.value ? value() : '…'
}

const metrics = computed(() => [
  {
    label: `${t('ops.ingest')} · ${t('ops.database')}`,
    icon: Server,
    value: status(store, () => (store.data.value?.database === 'ok' ? t('ops.ok') : (store.data.value?.database ?? ''))),
  },
  {
    label: `${t('ops.encoder')} · ${t('ops.model')}`,
    icon: Binary,
    value: status(index, () => index.data.value?.model ?? ''),
    rows: [
      { label: t('ops.models'), value: index.data.value?.models.join(', ') || '—', icon: Waypoints },
      { label: t('ops.skills'), value: `${n(index.data.value?.skills ?? 0, 'integer')}/${n(catalog.data.value?.length ?? 0, 'integer')}`, icon: Boxes },
    ],
  },
])

const confirming = ref(false)
const rebuild = reactive(ingest.useRebuild())

function start() {
  rebuild.mutate(undefined, {
    onSuccess: (result) => {
      confirming.value = false
      toast.success(t('ops.rebuild.started', { n: result.skills }))
    },
  })
}
</script>

<template>
  <Page :title="t('ops.title')" :description="t('ops.description')">
    <div class="grid gap-4 sm:grid-cols-2">
      <Metric v-for="metric in metrics" :key="metric.label" v-bind="metric" />
    </div>

    <Item variant="outline" class="border-bad/25 bg-bad/3">
      <ItemMedia class="grid size-9 place-items-center rounded-full bg-bad/10 text-bad">
        <RotateCcw class="size-4" />
      </ItemMedia>
      <ItemContent>
        <ItemTitle class="text-[15px] font-semibold">
          {{ t('ops.rebuild.title') }}
        </ItemTitle>
        <ItemDescription>{{ t('ops.rebuild.description') }}</ItemDescription>
        <p v-if="rebuild.data" class="text-xs font-medium text-primary">
          {{ t('ops.rebuild.last', { n: rebuild.data.skills }) }}
        </p>
      </ItemContent>
      <ItemActions>
        <Confirm v-model:open="confirming" :title="t('ops.rebuild.confirm')" :detail="t('ops.rebuild.confirmDetail')" :action="t('ops.rebuild.button')" :busy="rebuild.isPending" @confirm="start">
          <Button variant="outline" size="sm" class="border-bad/30 text-bad hover:bg-bad/5 hover:text-bad">
            {{ t('ops.rebuild.button') }}
          </Button>
        </Confirm>
      </ItemActions>
    </Item>
  </Page>
</template>
