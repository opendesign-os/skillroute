<script setup lang="ts">
import type * as models from '@skillroute/models'
import { Enum } from '@skillroute/components'
import { ingest } from '@skillroute/queries'
import { Button, Switch, Tooltip, TooltipContent, TooltipTrigger } from '@skillroute/shadcn'
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { useMe, useRules } from '../composables'
import { affected, short } from '../utils'
import Confirm from './Confirm.vue'
import Enable from './Enable.vue'

const props = withDefaults(defineProps<{ verdict?: models.ingest.Verdict; skill?: string }>(), { verdict: undefined, skill: undefined })

const { t } = useI18n()
const { explain } = useRules()
const { member } = useMe()

const switchable = computed(() => Boolean(props.skill && member.value && (props.verdict?.tier === 'optional' || props.verdict?.tier === 'enabled')))
const requestable = computed(() => Boolean(props.skill && member.value && props.verdict?.tier === 'blocked'))

const closing = ref(false)
const enabling = ref(false)
const save = reactive(ingest.useSetAvailability({ mutation: { meta: { invalidates: affected } } }))
const drop = reactive(ingest.useDeleteAvailability({ mutation: { meta: { invalidates: affected } } }))

function choose(on: boolean, undo = true) {
  const previous = props.verdict?.choice
  const uri = short(props.skill ?? '')
  save.mutate({ data: { principal: `member:${member.value!.id}`, target: `skill:${uri}`, tier: on ? 'enabled' : 'blocked' } }, {
    onSuccess: (rule) => {
      closing.value = false
      if (!undo) return
      const revert = () => (previous ? choose(previous.tier === 'enabled', false) : drop.mutate({ id: rule.id }))
      toast.success(t(on ? 'availability.turnedOn' : 'availability.turnedOff', { uri }), { action: { label: t('ui.undo'), onClick: revert } })
    },
  })
}

function flip(on: boolean) {
  if (on) choose(true)
  else closing.value = true
}
</script>

<template>
  <span v-if="verdict" class="inline-flex items-center gap-2">
    <Tooltip>
      <TooltipTrigger as-child>
        <span class="inline-flex cursor-default items-center gap-2 rounded-sm outline-none focus-visible:ring-2 focus-visible:ring-ring/50" tabindex="0">
          <Switch v-if="switchable" :model-value="verdict.on" :disabled="save.isPending" :aria-label="t('availability.mine')" @update:model-value="flip" @click.stop />
          <span v-else class="inline-flex items-center gap-1.5 text-[13px] whitespace-nowrap">
            <span class="size-1.5 rounded-full" :class="verdict.on ? 'bg-good' : 'bg-muted-foreground/50'" aria-hidden="true" />
            {{ t(verdict.on ? 'availability.on' : 'availability.off') }}
          </span>
          <Enum kind="tier" :value="verdict.tier" />
        </span>
      </TooltipTrigger>
      <TooltipContent class="max-w-72">
        {{ explain(verdict) }}
      </TooltipContent>
    </Tooltip>
    <Button v-if="requestable" variant="link" size="xs" class="h-auto px-0" @click="enabling = true">
      {{ t('enable.action') }}
    </Button>
    <Confirm v-if="switchable" v-model:open="closing" :title="t('availability.closeTitle', { uri: short(skill ?? '') })" :description="t('availability.closeNote')" :action="t('availability.close')" :busy="save.isPending" @confirm="choose(false)" />
    <Enable v-if="requestable" v-model:open="enabling" :skill="skill ?? ''" />
  </span>
  <span v-else class="text-muted-foreground">—</span>
</template>
