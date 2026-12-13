<script setup lang="ts">
import { Avatar } from "@gravity-ui/uikit";
import { applyPureReactInVue } from "veaury";
import { useGravityProps } from "./useGravityProps";

defineOptions({ inheritAttrs: false });

const props = defineProps<{
  imgUrl?: string;
  text?: string;
  size?: "3xs" | "2xs" | "xs" | "s" | "m" | "l" | "xl";
  theme?: "normal" | "brand";
  view?: "filled" | "outlined";
  shape?: "circle" | "square";
  title?: string;
}>();

const ReactAvatar = applyPureReactInVue(Avatar);
const avatarProps = useGravityProps(() => ({
  imgUrl: props.imgUrl,
  text: props.text,
  size: props.size,
  theme: props.theme,
  view: props.view,
  shape: props.shape,
  title: props.title,
}));
</script>

<template>
  <ReactAvatar v-bind="avatarProps" />
</template>
