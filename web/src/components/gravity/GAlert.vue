<script setup lang="ts">
import { Alert } from "@gravity-ui/uikit";
import { applyPureReactInVue } from "veaury";
import { useGravityProps } from "./useGravityProps";

defineOptions({ inheritAttrs: false });

const ReactAlert = applyPureReactInVue(Alert);
const alertProps = useGravityProps();
</script>

<template>
  <ReactAlert v-bind="alertProps" />
</template>
