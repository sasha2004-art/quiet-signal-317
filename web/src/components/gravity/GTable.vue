<script setup lang="ts">
defineOptions({ inheritAttrs: false });
</script>

<template>
  <div class="g-table-wrap">
    <table class="g-table" v-bind="$attrs">
      <slot />
    </table>
  </div>
</template>

<style scoped>
.g-table-wrap {
  width: 100%;
  overflow-x: auto;
  border: 1px solid var(--g-color-line-generic);
  border-radius: var(--g-border-radius-l);
}

.g-table {
  width: 100%;
  border-collapse: collapse;
  color: var(--g-color-text-primary);
  font: var(--g-text-body-2-font);
  background: var(--g-color-base-background);
}

.g-table :deep(th),
.g-table :deep(td) {
  padding: var(--g-spacing-2) var(--g-spacing-4);
  text-align: start;
  border-block-end: 1px solid var(--g-color-line-generic);
}

.g-table :deep(th) {
  color: var(--g-color-text-secondary);
  font-weight: 500;
  background: var(--g-color-base-generic-ultralight);
}

.g-table :deep(tr:last-child td) {
  border-block-end: none;
}
</style>
