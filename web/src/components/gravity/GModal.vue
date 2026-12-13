<script setup lang="ts">
import { computed } from "vue";
import GDialog from "./GDialog.vue";
import GText from "./GText.vue";

defineOptions({ inheritAttrs: false });

const props = withDefaults(
  defineProps<{
    open: boolean;
    caption?: string;
    maxWidth?: "s" | "m" | "l";
    hasCloseButton?: boolean;
    ariaLabel?: string;
  }>(),
  {
    caption: "",
    maxWidth: "m",
    hasCloseButton: true,
    ariaLabel: "",
  }
);

const emit = defineEmits<{
  close: [];
}>();

const ariaLabel = computed(() => props.ariaLabel || props.caption || undefined);

function onOpenChange(open: boolean) {
  if (!open) emit("close");
}
</script>

<template>
  <GDialog
    :open="open"
    :maxWidth="maxWidth"
    :hasCloseButton="hasCloseButton"
    :onOpenChange="onOpenChange"
    :aria-label="ariaLabel"
  >
    <div class="app-modal">
      <header v-if="caption || $slots.header" class="app-modal__header">
        <slot name="header">
          <GText as="h2" variant="header-1">{{ caption }}</GText>
        </slot>
      </header>

      <div class="app-modal__body">
        <slot />
      </div>

      <footer v-if="$slots.footer" class="app-modal__footer">
        <slot name="footer" />
      </footer>
    </div>
  </GDialog>
</template>

<style scoped>
.app-modal {
  display: flex;
  flex-direction: column;
  gap: var(--g-spacing-4);
  padding-inline: var(--g-spacing-8);
}

.app-modal__header {
  padding-inline-end: var(--g-spacing-7);
}

.app-modal__body {
  display: flex;
  flex-direction: column;
  gap: var(--g-spacing-4);
}

.app-modal__footer {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: var(--g-spacing-2);
  padding-block-start: var(--g-spacing-2);
}

@media (max-width: 640px) {
  .app-modal {
    padding-inline: var(--g-spacing-5);
  }

  .app-modal__footer {
    flex-direction: column;
    align-items: stretch;
  }
}
</style>
