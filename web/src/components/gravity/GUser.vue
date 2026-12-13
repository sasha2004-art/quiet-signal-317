<script setup lang="ts">
import { User } from "@gravity-ui/uikit";
import { applyPureReactInVue } from "veaury";
import { useGravityProps } from "./useGravityProps";

interface UserAvatar {
  imgUrl?: string;
  text?: string;
  theme?: "normal" | "brand";
  view?: "filled" | "outlined";
}

defineOptions({ inheritAttrs: false });

const props = defineProps<{
  avatar?: UserAvatar | string;
  name?: string;
  description?: string;
  size?: "3xs" | "2xs" | "xs" | "s" | "m" | "l" | "xl";
}>();

const ReactUser = applyPureReactInVue(User);
const userProps = useGravityProps(() => ({
  avatar: props.avatar,
  name: props.name,
  description: props.description,
  size: props.size,
}));
</script>

<template>
  <ReactUser v-bind="userProps" />
</template>
