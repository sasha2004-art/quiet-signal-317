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
        <div class="header-title">
          <span class="header-dot" />
          <span>Журнал событий</span>
        </div>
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
  background: rgba(45, 45, 47, 0.3);
  display: flex;
  justify-content: flex-end;
}

.log-panel {
  width: min(400px, 92vw);
  height: 100%;
  background: var(--surface);
  color: var(--text);
  border-left: 1px solid var(--border);
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 14px;
  box-shadow: var(--shadow-lg);
}

header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--border);
}

.header-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 500;
  font-size: 14.5px;
  color: var(--text);
}

.header-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--accent);
}

.close {
  width: 30px;
  height: 30px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--muted);
  font-size: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  transition:
    background 0.16s var(--ease-out),
    color 0.16s var(--ease-out);
}

.close:hover {
  background: var(--surface-3);
  color: var(--text);
}

.empty {
  color: var(--faint);
  font-family: var(--font-mono);
  font-size: 12px;
  padding: 12px 0;
}

.entries {
  list-style: none;
  margin: 0;
  padding: 0;
  overflow-y: auto;
  font-family: var(--font-mono);
  font-size: 11.5px;
  line-height: 1.5;
}

.entries li {
  display: grid;
  grid-template-columns: 42px 64px 1fr;
  gap: 8px;
  padding: 7px 0;
  border-bottom: 1px solid var(--border);
}

.seq {
  color: var(--faint);
}

.time {
  color: var(--muted);
}

.summary {
  color: var(--text);
}

.tone-warn .summary {
  color: #a66202;
}

.tone-ok .summary {
  color: var(--ready-dark);
}
</style>
