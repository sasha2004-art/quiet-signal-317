<script setup lang="ts">
import { Modal } from "@gravity-ui/uikit";
import { applyPureReactInVue } from "veaury";
import { useGravityProps } from "./useGravityProps";

defineOptions({ inheritAttrs: false });

const props = defineProps<{
  open: boolean;
  onOpenChange?: (open: boolean) => void;
  contentOverflow?: "visible" | "auto";
  disableOutsideClick?: boolean;
  disableEscapeKeyDown?: boolean;
  disableTransition?: boolean;
  keepMounted?: boolean;
}>();

const ReactModal = applyPureReactInVue(Modal);
const modalProps = useGravityProps(() => ({
  open: props.open,
  onOpenChange: props.onOpenChange,
  contentOverflow: props.contentOverflow,
  disableOutsideClick: props.disableOutsideClick,
  disableEscapeKeyDown: props.disableEscapeKeyDown,
  disableTransition: props.disableTransition,
  keepMounted: props.keepMounted,
}));
</script>

<template>
  <ReactModal v-bind="modalProps">
    <slot />
  </ReactModal>
</template>
