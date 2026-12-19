<script setup lang="ts">
import * as models from '@skillroute/models'
import { computed } from 'vue'
import { Report } from '../../../../../components'
import { useSearchParams } from '../../../../../composables'
import { absolute } from '../../../../../utils'

const props = defineProps<{ skill: string }>()

const { search, update } = useSearchParams('/_shell/skills/$skill/')
const filter = computed(() => ({ skill_uri: absolute(props.skill) }))
const breakdowns = models.Breakdown.options.filter((option) => option !== 'skill')
</script>

<template>
  <Report :search="search" :filter="filter" :breakdowns="breakdowns" @update="update" />
</template>
