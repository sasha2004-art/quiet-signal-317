<script setup lang="ts">
import type { LogEntry } from "../composables/useRoom";
import GBox from "./gravity/GBox.vue";
import GButton from "./gravity/GButton.vue";
import GDivider from "./gravity/GDivider.vue";
import GFlex from "./gravity/GFlex.vue";
import GDrawer from "./gravity/GDrawer.vue";
import GIcon from "./gravity/GIcon.vue";
import GText from "./gravity/GText.vue";

defineProps<{
  open: boolean;
  entries: readonly LogEntry[];
}>();

const emit = defineEmits<{
  close: [];
}>();

function time(iso: string): string {
  return new Date(iso).toLocaleTimeString("ru-RU", { hour12: false });
}

function toneColor(tone: LogEntry["tone"]): "primary" | "warning" | "positive" {
  if (tone === "warn") return "warning";
  if (tone === "ok") return "positive";
  return "primary";
}

function onOpenChange(open: boolean) {
  if (!open) emit("close");
}
</script>

<template>
  <GDrawer
    :open="open"
    placement="right"
    :size="400"
    content-overflow="auto"
    :onOpenChange="onOpenChange"
    aria-label="Журнал событий"
  >
    <GFlex
      direction="column"
      gap="spacing-3"
      height="100%"
      paddingBlock="spacing-4"
      paddingInline="spacing-5"
      style="min-height: 0; background: var(--app-surface);"
    >
      <GFlex
        alignItems="center"
        justifyContent="space-between"
        gap="spacing-2"
        paddingBlockEnd="spacing-2"
      >
        <GText as="h2" variant="subheader-2">Журнал событий</GText>
        <GButton view="flat" size="m" aria-label="Закрыть журнал" @click="emit('close')">
          <GIcon name="xmark" :size="16" />
        </GButton>
      </GFlex>

      <GDivider />

      <GBox v-if="entries.length === 0" paddingBlock="spacing-3">
        <GText variant="body-1" color="hint">Событий пока нет</GText>
      </GBox>

      <GFlex
        v-else
        direction="column"
        style="overflow-y: auto; min-height: 0;"
      >
        <template v-for="(entry, index) in entries" :key="`${entry.seq}-${entry.type}`">
          <GFlex
            alignItems="baseline"
            gap="spacing-2"
            paddingBlock="spacing-2"
          >
            <GBox :width="40" style="flex-shrink: 0;">
              <GText variant="code-inline-1" color="hint">#{{ entry.seq }}</GText>
            </GBox>
            <GBox :width="60" style="flex-shrink: 0;">
              <GText variant="code-inline-1" color="secondary">{{ time(entry.ts) }}</GText>
            </GBox>
            <GBox style="flex: 1; min-width: 0;">
              <GText variant="body-1" :color="toneColor(entry.tone)">
                {{ entry.summary }}
              </GText>
            </GBox>
          </GFlex>
          <GDivider v-if="index < entries.length - 1" />
        </template>
      </GFlex>
    </GFlex>
  </GDrawer>
</template>

<style scoped>
</style>
