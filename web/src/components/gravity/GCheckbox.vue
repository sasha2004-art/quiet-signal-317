<script setup lang="ts">
import { Checkbox } from "@gravity-ui/uikit";
import { applyPureReactInVue } from "veaury";
import { useGravityProps } from "./useGravityProps";

defineOptions({ inheritAttrs: false });

const props = defineProps<{
  modelValue?: boolean;
}>();

const emit = defineEmits<{
  "update:modelValue": [value: boolean];
}>();

const ReactCheckbox = applyPureReactInVue(Checkbox);
const checkboxProps = useGravityProps(() => ({
  checked: props.modelValue ?? false,
  onUpdate: (checked: boolean) => emit("update:modelValue", checked),
}));
</script>

<template>
  <ReactCheckbox v-bind="checkboxProps">
    <slot />
  </ReactCheckbox>
</template>
