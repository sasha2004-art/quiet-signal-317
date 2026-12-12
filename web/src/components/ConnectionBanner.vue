<script setup lang="ts">
import type { ConnectionState } from "../composables/useRoom";

defineProps<{
  state: ConnectionState;
  recoveryMs: number | null;
}>();
</script>

<template>
  <div
    v-if="state !== 'connected'"
    class="banner"
    :class="state"
    data-testid="connection-banner"
    role="status"
    aria-live="assertive"
  >
    <span class="dot" />
    <span v-if="state === 'lost'">Соединение потеряно. Проверьте сеть.</span>
    <span v-else>Соединение потеряно. Переподключаемся…</span>
  </div>

  <div
    v-else-if="recoveryMs !== null"
    class="banner recovered"
    data-testid="connection-banner"
    role="status"
    aria-live="polite"
  >
    <span class="dot recovered-dot" />
    <span>Восстановлено за {{ recoveryMs }} мс</span>
  </div>
</template>

<style scoped>
.banner {
  position: fixed;
  top: 70px;
  left: 50%;
  transform: translateX(-50%);
  z-index: 70;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 7px 14px;
  border-radius: var(--r-pill);
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--text);
  font-size: 12.5px;
  font-weight: 400;
  box-shadow: var(--shadow-md);
}

.banner.lost,
.banner.reconnecting {
  background: var(--danger-bg);
  border-color: var(--danger-border);
  color: var(--danger-text);
}

.banner.recovered {
  background: #f0fdf3;
  border-color: rgba(31, 200, 82, 0.4);
  color: var(--ready-dark);
}

.dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--lost-alert);
  animation: blink 1.2s ease-in-out infinite;
}

.dot.recovered-dot {
  background: var(--ready);
  animation: none;
}

@keyframes blink {
  50% {
    opacity: 0.25;
  }
}
</style>
