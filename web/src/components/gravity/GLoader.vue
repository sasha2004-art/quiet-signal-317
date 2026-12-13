<script setup lang="ts">
import { Loader } from "@gravity-ui/uikit";
import { applyPureReactInVue } from "veaury";
import { useGravityProps } from "./useGravityProps";

defineOptions({ inheritAttrs: false });

const ReactLoader = applyPureReactInVue(Loader);
const loaderProps = useGravityProps();
</script>

<template>
  <ReactLoader v-bind="loaderProps" />
</template>
