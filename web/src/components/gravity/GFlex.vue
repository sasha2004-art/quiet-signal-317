<script setup lang="ts">
import { Flex } from "@gravity-ui/uikit";
import { applyPureReactInVue } from "veaury";
import { useGravityProps } from "./useGravityProps";

defineOptions({ inheritAttrs: false });

const ReactFlex = applyPureReactInVue(Flex);
const flexProps = useGravityProps();
</script>

<template>
  <ReactFlex v-bind="flexProps">
    <slot />
  </ReactFlex>
</template>
