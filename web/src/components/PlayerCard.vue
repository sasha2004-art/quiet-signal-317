<script setup lang="ts">
import { computed, ref, watch } from "vue";
import type { Participant } from "../api/types";
import PlayerAvatar from "./PlayerAvatar.vue";
import { createSeededAvatar } from "../utils/avatar";
import { formatGameTime } from "../composables/useGameTimer";

const props = defineProps<{
  participant: Participant;
  roomCode: string;
  isSelf: boolean;
  isHost: boolean;
}>();

const status = computed(() => {
  if (props.participant.status === "lost") return "offline" as const;
  if (props.participant.inGame) return "ingame" as const;
  return props.participant.ready ? ("ready" as const) : ("connected" as const);
});

const statusLabel = computed(() => {
  if (props.participant.status === "lost") return "Нет связи";
  if (props.participant.inGame) return "🎮 В игре";
  return props.participant.ready ? "Готов" : "В сети";
});

const gameTimerFormatted = computed(() => {
  if (props.participant.gameTime && props.participant.gameTime > 0) {
    return formatGameTime(props.participant.gameTime);
  }
  return null;
});

const avatar = computed(() => createSeededAvatar(`${props.roomCode}:${props.participant.pid}`, props.isHost));
const photoFailed = ref(false);

watch(
  () => props.participant.avatarUrl,
  () => {
    photoFailed.value = false;
  }
);
</script>

<template>
  <div
    class="user-card"
    :class="`status-${status}`"
    :data-testid="`participant-${participant.pid}`"
    :aria-label="`${participant.name}: ${statusLabel}`"
  >
    <div class="avatar-box">
      <img
        v-if="participant.avatarUrl && !photoFailed"
        class="user-photo"
        :src="participant.avatarUrl"
        :alt="participant.name"
        @error="photoFailed = true"
      />
      <PlayerAvatar v-else :avatar="avatar" />
      <span class="status-dot" />
    </div>

    <div class="user-meta">
      <div class="user-top-row">
        <span class="user-label">{{ participant.name }}</span>
        <span v-if="isSelf" class="self-tag">вы</span>
        <span v-if="isHost" class="host-badge" data-testid="host-badge">ХОСТ</span>
      </div>
      <div class="user-status-row">
        <span class="user-status-pill">{{ statusLabel }}</span>
        <span v-if="gameTimerFormatted" class="game-timer-pill">⏱️ {{ gameTimerFormatted }}</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.user-card {
  min-width: 158px;
  height: 62px;
  border-radius: 14px;
  padding: 8px 12px 8px 10px;
  background: var(--surface-2);
  border: 1px solid var(--border);
  display: flex;
  align-items: center;
  gap: 10px;
  transition:
    border-color 0.2s var(--ease-out),
    background 0.2s var(--ease-out);
}

.user-card.status-ready {
  border-color: rgba(31, 200, 82, 0.4);
  background: linear-gradient(135deg, rgba(31, 200, 82, 0.08) 0%, var(--surface-2) 75%);
}

.user-card.status-ingame {
  border-color: rgba(107, 88, 255, 0.4);
  background: linear-gradient(135deg, rgba(107, 88, 255, 0.08) 0%, var(--surface-2) 75%);
}

.user-card.status-offline {
  border-color: var(--danger-border);
  background: linear-gradient(135deg, rgba(255, 53, 51, 0.06) 0%, var(--surface-2) 75%);
}

.avatar-box {
  position: relative;
  width: 42px;
  height: 42px;
  border-radius: 11px;
  background: var(--surface);
  border: 1px solid var(--border);
  padding: 2px;
  flex-shrink: 0;
}

.status-ready .avatar-box {
  border-color: rgba(31, 200, 82, 0.45);
}

.status-ingame .avatar-box {
  border-color: rgba(107, 88, 255, 0.45);
}

.status-offline .avatar-box {
  border-color: rgba(255, 53, 51, 0.35);
}

.status-dot {
  position: absolute;
  right: -2px;
  bottom: -2px;
  width: 10px;
  height: 10px;
  border-radius: 50%;
  border: 2px solid var(--surface-2);
  background: var(--connected);
}

.status-ready .status-dot {
  background: var(--ready);
}

.status-ingame .status-dot {
  background: var(--violet);
}

.status-offline .status-dot {
  background: var(--lost-alert);
}

.user-meta {
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 3px;
  min-width: 0;
}

.user-top-row {
  display: flex;
  align-items: center;
  gap: 5px;
  min-width: 0;
}

.user-photo {
  width: 100%;
  height: 100%;
  border-radius: 9px;
  object-fit: cover;
}

.user-label {
  font-size: 13.5px;
  font-weight: 500;
  color: var(--text);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 96px;
}

.self-tag {
  font-size: 10px;
  font-weight: 400;
  color: var(--muted);
  background: var(--surface-3);
  padding: 1px 5px;
  border-radius: 5px;
  flex-shrink: 0;
}

.host-badge {
  background: var(--accent);
  color: var(--accent-ink);
  font-size: 9.5px;
  font-weight: 700;
  letter-spacing: 0.04em;
  padding: 1.5px 6px;
  border-radius: 5px;
  flex-shrink: 0;
}

.user-status-row {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}

.user-status-pill {
  font-size: 11.5px;
  font-weight: 400;
  color: var(--faint);
  white-space: nowrap;
}

.game-timer-pill {
  font-size: 10.5px;
  font-weight: 500;
  color: var(--violet);
  background: var(--violet-soft);
  padding: 1px 6px;
  border-radius: var(--r-pill);
  white-space: nowrap;
}

.status-ready .user-status-pill {
  color: var(--ready-dark);
}

.status-ingame .user-status-pill {
  color: var(--violet);
}

.status-offline .user-status-pill {
  color: var(--danger-text);
}
</style>
