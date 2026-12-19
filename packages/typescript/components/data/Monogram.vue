<script setup lang="ts">
import { Avatar, AvatarFallback } from '@skillroute/shadcn'
import { computed } from 'vue'
import { accent, wash } from './accent'

const props = defineProps<{ name: string }>()

const color = computed(() => accent(props.name))
</script>

<template>
  <Avatar aria-hidden="true">
    <AvatarFallback class="rounded-[inherit] font-semibold uppercase" :style="{ background: wash(color), color }">
      {{ [...name][0] }}
    </AvatarFallback>
  </Avatar>
</template>
