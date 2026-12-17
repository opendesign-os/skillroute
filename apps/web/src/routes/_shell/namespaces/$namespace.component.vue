<script setup lang="ts">
import { Page } from '@skillroute/components'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
</script>

<template>
  <Page :title="t('shell.pages.namespace')" />
</template>
