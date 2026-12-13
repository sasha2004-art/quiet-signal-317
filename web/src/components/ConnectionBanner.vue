<script setup lang="ts">
import type { ConnectionState } from "../composables/useRoom";
import GAlert from "./gravity/GAlert.vue";

defineProps<{
  state: ConnectionState;
  recoveryMs: number | null;
}>();
</script>

<template>
  <div
    v-if="state !== 'connected'"
    class="connection-banner"
    data-testid="connection-banner"
    role="status"
    aria-live="assertive"
  >
    <GAlert
      theme="danger"
      view="filled"
      corners="rounded"
      :message="
        state === 'lost'
          ? 'Соединение потеряно. Проверьте сеть.'
          : 'Соединение потеряно. Переподключаемся…'
      "
    />
  </div>

  <div
    v-else-if="recoveryMs !== null"
    class="connection-banner"
    data-testid="connection-banner"
    role="status"
    aria-live="polite"
  >
    <GAlert
      theme="success"
      view="filled"
      corners="rounded"
      :message="`Восстановлено за ${recoveryMs} мс`"
    />
  </div>
</template>

<style scoped>
.connection-banner {
  position: fixed;
  top: calc(var(--app-header-height) + var(--g-spacing-3));
  left: 50%;
  transform: translateX(-50%);
  z-index: 70;
  width: min(460px, calc(100% - var(--g-spacing-8)));
}
</style>
