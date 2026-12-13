<script setup lang="ts">
import { Select } from "@gravity-ui/uikit";
import { applyPureReactInVue } from "veaury";
import { useGravityProps } from "./useGravityProps";

interface SelectOptionItem {
  value: string;
  content: string;
  disabled?: boolean;
}

defineOptions({ inheritAttrs: false });

const props = defineProps<{
  modelValue?: string | null;
  options: SelectOptionItem[];
}>();

const emit = defineEmits<{
  "update:modelValue": [value: string];
}>();

const ReactSelect = applyPureReactInVue(Select);
const selectProps = useGravityProps(() => ({
  options: props.options,
  value: props.modelValue ? [props.modelValue] : [],
  onUpdate: (value: string[]) => emit("update:modelValue", value[0] ?? ""),
}));
</script>

<template>
  <ReactSelect v-bind="selectProps" />
</template>
