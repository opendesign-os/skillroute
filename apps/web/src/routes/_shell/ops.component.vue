<script setup lang="ts">
import { Page, Panel, Strip } from '@skillroute/components'
import { Button } from '@skillroute/shadcn/components/button'
import * as encoder from '@skillroute/queries/encoder'
import * as ingest from '@skillroute/queries/ingest'
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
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
    value: status(store, () => (store.data.value?.database === 'ok' ? t('ops.ok') : (store.data.value?.database ?? ''))),
  },
  {
    label: `${t('ops.encoder')} · ${t('ops.model')}`,
    value: status(index, () => index.data.value?.model ?? ''),
    detail: `${t('ops.models')} ${index.data.value?.models.join(', ') || '—'} · ${t('ops.skills')} ${n(index.data.value?.skills ?? 0, 'integer')}/${n(catalog.data.value?.length ?? 0, 'integer')}`,
  },
])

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
        <Confirm v-model:open="confirming" :title="t('ops.rebuild.confirm')" :description="t('ops.rebuild.confirmDetail')" :action="t('ops.rebuild.button')" :busy="rebuild.isPending" @confirm="start">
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
