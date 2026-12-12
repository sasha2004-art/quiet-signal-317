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

  <div v-else-if="recoveryMs !== null" class="banner recovered" data-testid="connection-banner" role="status" aria-live="polite">
    Восстановлено за {{ recoveryMs }} мс
  </div>
</template>

<style scoped>
.banner {
  position: fixed;
  top: 74px;
  left: 50%;
  transform: translateX(-50%);
  z-index: 70;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 18px;
  border-radius: var(--r-pill);
  border: 3px solid var(--ink-black);
  background: #fff;
  font-size: 13px;
  font-weight: 800;
  box-shadow: 0 4px 0 var(--ink-black);
}

.banner.lost,
.banner.reconnecting {
  background: #ffe5e8;
}

.banner.recovered {
  background: #e6ffe9;
}

.dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background: var(--lost-alert);
  animation: blink 1.2s ease-in-out infinite;
}

@keyframes blink {
  50% {
    opacity: 0.25;
  }
}
</style>
