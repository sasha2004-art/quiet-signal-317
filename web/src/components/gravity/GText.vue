<script setup lang="ts">
import { Text } from "@gravity-ui/uikit";
import { applyPureReactInVue } from "veaury";
import { useGravityProps } from "./useGravityProps";

defineOptions({ inheritAttrs: false });

const ReactText = applyPureReactInVue(Text);
const textProps = useGravityProps();
</script>

<template>
  <ReactText v-bind="textProps">
    <slot />
  </ReactText>
</template>
