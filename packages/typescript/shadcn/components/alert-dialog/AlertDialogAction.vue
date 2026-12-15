<script setup lang="ts">
import type { AlertDialogActionProps } from "reka-ui"
import type { HTMLAttributes } from "vue"
import type { ButtonVariants } from '@skillroute/shadcn/components/button'
import { reactiveOmit } from "@vueuse/core"
import { cn } from "cn"
import { AlertDialogAction } from "reka-ui"
import { buttonVariants } from '@skillroute/shadcn/components/button'

const props = defineProps<AlertDialogActionProps & { variant?: ButtonVariants["variant"], class?: HTMLAttributes["class"] }>()

const delegatedProps = reactiveOmit(props, "class", "variant")
</script>

<template>
  <AlertDialogAction v-bind="delegatedProps" :class="cn(buttonVariants({ variant }), props.class)">
    <slot />
  </AlertDialogAction>
</template>
