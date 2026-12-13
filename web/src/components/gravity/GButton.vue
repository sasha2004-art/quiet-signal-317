<script setup lang="ts">
import { Button } from "@gravity-ui/uikit";
import { applyPureReactInVue } from "veaury";
import { useGravityProps } from "./useGravityProps";

defineOptions({ inheritAttrs: false });

const ReactButton = applyPureReactInVue(Button);
const buttonProps = useGravityProps();
</script>

<template>
  <ReactButton v-bind="buttonProps">
    <slot />
  </ReactButton>
</template>
