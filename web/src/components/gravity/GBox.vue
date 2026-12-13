<script setup lang="ts">
import { Box } from "@gravity-ui/uikit";
import { applyPureReactInVue } from "veaury";
import { useGravityProps } from "./useGravityProps";

defineOptions({ inheritAttrs: false });

const ReactBox = applyPureReactInVue(Box);
const boxProps = useGravityProps();
</script>

<template>
  <ReactBox v-bind="boxProps">
    <slot />
  </ReactBox>
</template>
