<script setup lang="ts">
import { computed } from "vue";
import GButton from "./GButton.vue";

interface TabItem {
  value: string;
  label: string;
  disabled?: boolean;
}

const props = withDefaults(
  defineProps<{
    modelValue: string;
    items: TabItem[];
    size?: "s" | "m" | "l";
  }>(),
  {
    size: "m",
  }
);

const emit = defineEmits<{
  "update:modelValue": [value: string];
}>();

const activeLabel = computed(
  () => props.items.find((item) => item.value === props.modelValue)?.label ?? props.modelValue
);
</script>

<template>
  <div class="g-tabs" role="tablist" :aria-label="activeLabel">
    <GButton
      v-for="item in items"
      :key="item.value"
      :view="item.value === modelValue ? 'action' : 'flat'"
      :size="size"
      :disabled="item.disabled"
      role="tab"
      :aria-selected="item.value === modelValue"
      @click="emit('update:modelValue', item.value)"
    >
      {{ item.label }}
    </GButton>
  </div>
</template>

<style scoped>
.g-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-spacing-2);
}
</style>
