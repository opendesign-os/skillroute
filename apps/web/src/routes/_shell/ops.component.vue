<script setup lang="ts">
import { Binary, Boxes, Database, RotateCcw, Server, Waypoints } from '@lucide/vue'
import { Metric, Page } from '@skillroute/components'
import { Button } from '@skillroute/shadcn/components/button'
import { Item, ItemActions, ItemContent, ItemDescription, ItemMedia, ItemTitle } from '@skillroute/shadcn/components/item'
import { useMutation } from '@tanstack/vue-query'
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import Confirm from '../../components/Confirm.vue'
import { encoder, ingest, skills } from '../../samples'
import { store } from '../../store'

const { t, n } = useI18n()

const metrics = computed(() => [
  {
    label: `${t('ops.ingest')} · ${t('ops.mode')}`,
    icon: Server,
    value: t(`ops.${ingest.mode}`),
    rows: [{ label: t('ops.database'), value: ingest.database === 'ok' ? t('ops.ok') : ingest.database, icon: Database }],
  },
  {
    label: `${t('ops.encoder')} · ${t('ops.model')}`,
    icon: Binary,
    value: encoder.model,
    rows: [
      { label: t('ops.models'), value: encoder.models.join(', '), icon: Waypoints },
      { label: t('ops.skills'), value: `${n(encoder.skills, 'integer')}/${n(skills.length, 'integer')}`, icon: Boxes },
    ],
  },
])

const confirming = ref(false)
const rebuild = reactive(useMutation({ mutationFn: store.service.rebuild }))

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
