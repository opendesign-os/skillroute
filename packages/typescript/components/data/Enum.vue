<script setup lang="ts">
import type { Kind, Tone } from './tones'
import { Badge } from '@skillroute/shadcn/components/badge'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { tones } from './tones'

const props = withDefaults(defineProps<{ kind: Kind; value: string; dot?: boolean }>(), { dot: false })

const { t, te } = useI18n()

const tone = computed(() => (tones[props.kind] as Record<string, Tone>)[props.value] ?? 'gray')
const label = computed(() => (te(`${props.kind}.${props.value}`) ? t(`${props.kind}.${props.value}`) : props.value))
</script>

<template>
  <Badge :variant="tone" :dot="dot">
    {{ label }}
  </Badge>
</template>
