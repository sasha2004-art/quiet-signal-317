<script setup lang="ts">
import { Card } from "@gravity-ui/uikit";
import { applyPureReactInVue } from "veaury";
import { useGravityProps } from "./useGravityProps";

defineOptions({ inheritAttrs: false });

const ReactCard = applyPureReactInVue(Card);
const cardProps = useGravityProps();
</script>

<template>
  <ReactCard v-bind="cardProps">
    <slot />
  </ReactCard>
</template>
