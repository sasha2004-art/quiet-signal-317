<script setup lang="ts">
import { Container } from "@gravity-ui/uikit";
import { applyPureReactInVue } from "veaury";
import { useGravityProps } from "./useGravityProps";

defineOptions({ inheritAttrs: false });

const ReactContainer = applyPureReactInVue(Container);
const containerProps = useGravityProps();
</script>

<template>
  <ReactContainer v-bind="containerProps">
    <slot />
  </ReactContainer>
</template>
