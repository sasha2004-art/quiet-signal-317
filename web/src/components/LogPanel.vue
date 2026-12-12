<script setup lang="ts">
import type { LogEntry } from "../composables/useRoom";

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
</script>

<template>
  <div v-if="open" class="log-overlay" @click.self="emit('close')">
    <aside class="log-panel" aria-label="Журнал событий">
      <header>
        <span>Журнал событий</span>
        <button type="button" class="close" aria-label="Закрыть журнал" @click="emit('close')">
          ✕
        </button>
      </header>

      <div v-if="entries.length === 0" class="empty">Событий пока нет</div>
      <ol v-else class="entries">
        <li
          v-for="entry in entries"
          :key="`${entry.seq}-${entry.type}`"
          :class="`tone-${entry.tone}`"
        >
          <span class="seq">#{{ entry.seq }}</span>
          <span class="time">{{ time(entry.ts) }}</span>
          <span class="summary">{{ entry.summary }}</span>
        </li>
      </ol>
    </aside>
  </div>
</template>

<style scoped>
.log-overlay {
  position: fixed;
  inset: 0;
  z-index: 80;
  background: rgba(18, 18, 18, 0.28);
  display: flex;
  justify-content: flex-end;
}

.log-panel {
  width: min(420px, 92vw);
  height: 100%;
  background: #141414;
  color: #7dff8a;
  border-left: 4px solid var(--ink-black);
  padding: 18px;
  display: flex;
  flex-direction: column;
  gap: 12px;
  box-shadow: -12px 0 0 rgba(18, 18, 18, 0.18);
}

header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  color: #fff;
  font-weight: 900;
  text-transform: uppercase;
  font-size: 14px;
  letter-spacing: 0.04em;
}

.close {
  width: 32px;
  height: 32px;
  border-radius: 10px;
  border: 2px solid #fff;
  background: transparent;
  color: #fff;
  font-weight: 900;
}

.empty {
  color: #9aa0ae;
  font-family: Consolas, "Courier New", monospace;
  font-size: 12px;
}

.entries {
  list-style: none;
  margin: 0;
  padding: 0;
  overflow-y: auto;
  font-family: Consolas, "Courier New", monospace;
  font-size: 11px;
  line-height: 1.5;
}

.entries li {
  display: grid;
  grid-template-columns: 44px 66px 1fr;
  gap: 6px;
  padding: 4px 0;
  border-bottom: 1px solid rgba(255, 255, 255, 0.08);
}

.seq {
  color: #6c707d;
}

.time {
  color: #9aa0ae;
}

.tone-warn .summary {
  color: #ffe853;
}

.tone-ok .summary {
  color: #7dff8a;
}
</style>
