<script setup lang="ts">
import type { Tile } from '@skillroute/components'
import { Boxes, ServerCog } from '@lucide/vue'
import { Page, Panel, Strip } from '@skillroute/components'
import * as models from '@skillroute/models'
import { Button } from '@skillroute/shadcn'
import { ingest } from '@skillroute/queries'
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Confirm } from '../../components'
import { useServices, useSkills } from '../../composables'

const { t, n } = useI18n()
const { store, index, states } = useServices()
const catalog = useSkills()

const status = (query: typeof store | typeof index, value: () => string) => (query.isError.value ? t('ops.down') : value())

const metrics = computed<Tile[]>(() => {
  const slice = (label: string, value: number, color?: string) => ({ label, value, detail: n(value, 'integer'), color })
  const up = states.value.filter((state) => state === 'ok').length
  const down = states.value.filter((state) => state === 'down').length
  const skills = catalog.data.value ?? []
  return [
    {
      label: t('ops.metrics.services'),
      icon: ServerCog,
      value: states.value.includes('pending') ? undefined : `${n(up, 'integer')}/${n(states.value.length, 'integer')}`,
      detail: `${t('ops.database')} ${status(store, () => (store.data.value?.database === 'ok' ? t('ops.ok') : (store.data.value?.database ?? '')))} · ${t('ops.model')} ${status(index, () => index.data.value?.model ?? '')}`,
      mark: 'gauge',
      parts: [slice(t('ops.ok'), up, 'var(--good)'), slice(t('ops.down'), down, 'var(--bad)')],
    },
    {
      label: t('ops.metrics.skills'),
      icon: Boxes,
      value: catalog.isPending.value || index.isPending.value ? undefined : n(skills.length, 'integer'),
      detail: `${t('ops.models')} ${index.data.value?.models.join(', ') || '—'} · ${t('ops.skills')} ${n(index.data.value?.skills ?? 0, 'integer')}/${n(skills.length, 'integer')}`,
      parts: models.ingest.Listing.shape.status.options.map((value) => slice(t(`status.${value}`), skills.filter((skill) => skill.status === value).length)),
    },
  ]
})

const confirming = ref(false)
const rebuild = reactive(ingest.useRebuild({ mutation: { meta: { success: (result: { skills: number }) => ({ key: 'ops.rebuild.started', params: { n: result.skills } }) } } }))

function start() {
  rebuild.mutate(undefined, { onSuccess: () => (confirming.value = false) })
}
</script>

<template>
  <Page :title="t('ops.title')" :description="t('ops.description')">
    <Strip :items="metrics" />

    <Panel :title="t('ops.rebuild.title')" :description="t('ops.rebuild.description')">
      <template #actions>
        <Confirm v-model:open="confirming" :title="t('ops.rebuild.confirm')" :description="t('ops.rebuild.confirmNote')" :action="t('ops.rebuild.button')" :busy="rebuild.isPending" @confirm="start">
          <Button variant="outline" size="sm" class="border-bad/30 text-bad hover:bg-bad/5 hover:text-bad">
            {{ t('ops.rebuild.button') }}
          </Button>
        </Confirm>
      </template>
      <p class="text-muted-foreground">
        {{ rebuild.data ? t('ops.rebuild.last', { n: rebuild.data.skills }) : t('ops.rebuild.idle') }}
      </p>
    </Panel>
  </Page>
</template>
