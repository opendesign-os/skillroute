<script setup lang="ts">
import { Boxes, KeyRound, Upload } from '@lucide/vue'
import { Notice } from '@skillroute/components'
import { Button } from '@skillroute/shadcn'
import { Link } from '@tanstack/vue-router'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useMe } from '../composables'
import Apply from './Apply.vue'

const { t } = useI18n()
const { granted, held, tenant } = useMe()
const applying = ref(false)

const reader = computed(() => granted('skills.skills.read'))
const uploader = computed(() => held('skills.versions.write'))
</script>

<template>
  <Notice v-if="reader" :icon="Boxes" :title="t('skills.first')" :description="t('skills.firstNote')">
    <Button v-if="uploader" size="sm" as-child>
      <Link to="/upload">
        <Upload />
        {{ t('skills.upload') }}
      </Link>
    </Button>
  </Notice>
  <Notice v-else :icon="KeyRound" :title="t('skills.hidden')" :description="t('skills.hiddenNote', { tenant: tenant?.name ?? '' })">
    <Button size="sm" @click="applying = true">
      {{ t('apply.title') }}
    </Button>
    <Button v-if="uploader" variant="outline" size="sm" as-child>
      <Link to="/upload">
        <Upload />
        {{ t('skills.upload') }}
      </Link>
    </Button>
    <Apply v-model:open="applying" />
  </Notice>
</template>
