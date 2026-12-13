<script setup lang="ts">
import { Row } from "@gravity-ui/uikit";
import { applyPureReactInVue } from "veaury";
import { useGravityProps } from "./useGravityProps";

defineOptions({ inheritAttrs: false });

const ReactRow = applyPureReactInVue(Row);
const rowProps = useGravityProps();
</script>

<template>
  <ReactRow v-bind="rowProps">
    <slot />
  </ReactRow>
</template>
