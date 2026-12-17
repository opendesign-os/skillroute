<script setup lang="ts">
const head = useLocaleHead()

useHead({ htmlAttrs: { lang: () => head.value.htmlAttrs.lang, class: 'dark' } })
</script>

<template>
  <NuxtPage />
</template>
