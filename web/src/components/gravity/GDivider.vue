<script setup lang="ts">
import { Divider } from "@gravity-ui/uikit";
import { applyPureReactInVue } from "veaury";
import { useGravityProps } from "./useGravityProps";

defineOptions({ inheritAttrs: false });

const ReactDivider = applyPureReactInVue(Divider);
const dividerProps = useGravityProps();
</script>

<template>
  <ReactDivider v-bind="dividerProps" />
</template>
