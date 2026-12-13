<script setup lang="ts">
import { TextArea } from "@gravity-ui/uikit";
import { applyPureReactInVue } from "veaury";
import { useGravityProps } from "./useGravityProps";

defineOptions({ inheritAttrs: false });

const props = defineProps<{
  modelValue?: string;
  controlProps?: Record<string, unknown>;
}>();

const emit = defineEmits<{
  "update:modelValue": [value: string];
}>();

const ReactTextArea = applyPureReactInVue(TextArea);
const areaProps = useGravityProps(() => ({
  value: props.modelValue ?? "",
  controlProps: props.controlProps,
  onUpdate: (value: string) => emit("update:modelValue", value),
}));
</script>

<template>
  <ReactTextArea v-bind="areaProps" />
</template>
