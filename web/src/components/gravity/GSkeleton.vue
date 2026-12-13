<script setup lang="ts">
import { Skeleton } from "@gravity-ui/uikit";
import { applyPureReactInVue } from "veaury";
import { useGravityProps } from "./useGravityProps";

defineOptions({ inheritAttrs: false });

const ReactSkeleton = applyPureReactInVue(Skeleton);
const skeletonProps = useGravityProps();
</script>

<template>
  <ReactSkeleton v-bind="skeletonProps" />
</template>
