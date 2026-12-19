<script setup lang="ts">
import type * as models from '@skillroute/models'
import { FieldGroup } from '@skillroute/shadcn'
import { useI18n } from 'vue-i18n'
import Modal from './Modal.vue'
import Snippet from './Snippet.vue'

const secret = defineModel<models.ingest.KeySecret | null>({ required: true })

const { t } = useI18n()
const endpoint = `${window.location.origin}/mcp`
</script>

<template>
  <Modal :open="secret !== null" :title="t('secret.title')" :description="t('secret.note')" @update:open="(value) => !value && (secret = null)">
    <FieldGroup v-if="secret" class="gap-4">
      <Snippet :label="t('secret.key')" :value="secret.secret" />
      <Snippet :label="t('secret.header')" :value="`Authorization: Bearer ${secret.secret}`" />
      <Snippet :label="t('secret.mcp')" :value="endpoint" />
      <Snippet v-if="secret.type === 'user'" :label="t('secret.edge')" value="edge login --key" />
    </FieldGroup>
  </Modal>
</template>
