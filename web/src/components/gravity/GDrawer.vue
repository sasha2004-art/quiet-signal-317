<script setup lang="ts">
import { Drawer } from "@gravity-ui/uikit";
import { applyPureReactInVue } from "veaury";
import { useGravityProps } from "./useGravityProps";

defineOptions({ inheritAttrs: false });

const props = defineProps<{
  open: boolean;
  placement?: "left" | "right" | "top" | "bottom";
  size?: number | "auto";
  contentOverflow?: "visible" | "auto";
  disableOutsideClick?: boolean;
  disableEscapeKeyDown?: boolean;
  onOpenChange?: (open: boolean) => void;
}>();

const ReactDrawer = applyPureReactInVue(Drawer);
const drawerProps = useGravityProps(() => ({
  open: props.open,
  placement: props.placement,
  size: props.size,
  contentOverflow: props.contentOverflow,
  disableOutsideClick: props.disableOutsideClick,
  disableEscapeKeyDown: props.disableEscapeKeyDown,
  onOpenChange: props.onOpenChange,
}));
</script>

<template>
  <ReactDrawer v-bind="drawerProps">
    <slot />
  </ReactDrawer>
</template>
