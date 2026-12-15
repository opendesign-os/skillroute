<script setup lang="ts">
import type { PrimitiveProps } from "reka-ui"
import type { HTMLAttributes } from "vue"
import type { BadgeVariants } from "."
import { reactiveOmit } from "@vueuse/core"
import { cn } from "cn"
import { Primitive } from "reka-ui"
import { badgeVariants } from "."

const props = defineProps<PrimitiveProps & {
  variant?: BadgeVariants["variant"]
  dot?: BadgeVariants["dot"]
  class?: HTMLAttributes["class"]
}>()

const delegatedProps = reactiveOmit(props, "class", "variant", "dot")
</script>

<template>
  <Primitive
    data-slot="badge"
    :class="cn(badgeVariants({ variant, dot }), props.class)"
    v-bind="delegatedProps"
  >
    <slot />
  </Primitive>
</template>
