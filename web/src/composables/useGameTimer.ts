import { ref, watch, onBeforeUnmount, type Ref } from "vue";
import { api } from "../api/client";
import type { ConnectionState } from "./useRoom";

export function formatGameTime(seconds: number): string {
  if (!seconds || seconds <= 0) return "0:00";
  const h = Math.floor(seconds / 3600);
  const m = Math.floor((seconds % 3600) / 60);
  const s = seconds % 60;
  const mm = m.toString().padStart(2, "0");
  const ss = s.toString().padStart(2, "0");
  if (h > 0) {
    return `${h}:${mm}:${ss}`;
  }
  return `${m}:${ss}`;
}

export function useGameTimer(
  roomCode: Ref<string>,
  inGame: Ref<boolean>,
  connection: Ref<ConnectionState>,
  serverGameTime: Ref<number>
) {
  const timeSeconds = ref(serverGameTime.value || 0);
  let tickInterval: number | undefined;
  let unsyncedSeconds = 0;

  // Обновляем локальные секунды при синхронизации от сервера
  watch(
    serverGameTime,
    (val) => {
      timeSeconds.value = val || 0;
    },
    { immediate: true }
  );

  function syncTime() {
    if (unsyncedSeconds > 0 && roomCode.value) {
      const delta = unsyncedSeconds;
      unsyncedSeconds = 0;
      api.updateGameTime(roomCode.value, delta).catch(() => {
        unsyncedSeconds += delta;
      });
    }
  }

  function startTimer() {
    if (tickInterval !== undefined) return;
    tickInterval = window.setInterval(() => {
      if (inGame.value && connection.value === "connected") {
        timeSeconds.value += 1;
        unsyncedSeconds += 1;
        if (unsyncedSeconds >= 3) {
          syncTime();
        }
      }
    }, 1000);
  }

  function stopTimer() {
    if (tickInterval !== undefined) {
      window.clearInterval(tickInterval);
      tickInterval = undefined;
    }
    syncTime();
  }

  watch(
    [inGame, connection],
    ([active, connState]) => {
      if (active && connState === "connected") {
        startTimer();
      } else {
        stopTimer();
      }
    },
    { immediate: true }
  );

  onBeforeUnmount(() => {
    stopTimer();
  });

  return {
    timeSeconds,
    formattedTime: () => formatGameTime(timeSeconds.value),
    syncTime,
  };
}
