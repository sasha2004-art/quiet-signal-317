<script setup lang="ts">
import { Dialog } from "@gravity-ui/uikit";
import { applyPureReactInVue } from "veaury";
import { useGravityProps } from "./useGravityProps";

defineOptions({ inheritAttrs: false });

const props = defineProps<{
  open: boolean;
  maxWidth?: "s" | "m" | "l";
  hasCloseButton?: boolean;
  onOpenChange?: (open: boolean) => void;
  disableOutsideClick?: boolean;
  disableEscapeKeyDown?: boolean;
  contentOverflow?: "visible" | "auto";
}>();

const ReactDialog = applyPureReactInVue(Dialog);
const dialogProps = useGravityProps(() => ({
  open: props.open,
  maxWidth: props.maxWidth,
  hasCloseButton: props.hasCloseButton,
  onOpenChange: props.onOpenChange,
  disableOutsideClick: props.disableOutsideClick,
  disableEscapeKeyDown: props.disableEscapeKeyDown,
  contentOverflow: props.contentOverflow,
}));
</script>

<template>
  <ReactDialog v-bind="dialogProps">
    <slot />
  </ReactDialog>
</template>
