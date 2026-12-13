<script setup lang="ts">
import { Label } from "@gravity-ui/uikit";
import { applyPureReactInVue } from "veaury";
import { useGravityProps } from "./useGravityProps";

defineOptions({ inheritAttrs: false });

const ReactLabel = applyPureReactInVue(Label);
const labelProps = useGravityProps();
</script>

<template>
  <ReactLabel v-bind="labelProps">
    <slot />
  </ReactLabel>
</template>
