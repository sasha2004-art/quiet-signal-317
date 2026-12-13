<script setup lang="ts">
import { Col } from "@gravity-ui/uikit";
import { applyPureReactInVue } from "veaury";
import { useGravityProps } from "./useGravityProps";

defineOptions({ inheritAttrs: false });

const ReactCol = applyPureReactInVue(Col);
const colProps = useGravityProps();
</script>

<template>
  <ReactCol v-bind="colProps">
    <slot />
  </ReactCol>
</template>
