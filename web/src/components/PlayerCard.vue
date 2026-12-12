<script setup lang="ts">
import { computed } from "vue";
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
  if (props.participant.status === "lost") return "НЕТ СВЯЗИ";
  if (props.participant.inGame) return "🎮 В ИГРЕ";
  if (props.participant.username && props.participant.status === "in_other_room") return "В ДРУГОЙ КОМНАТЕ";
  return props.participant.ready ? "ГОТОВ" : "В СЕТИ";
});

const gameTimerFormatted = computed(() => {
  if (props.participant.gameTime && props.participant.gameTime > 0) {
    return formatGameTime(props.participant.gameTime);
  }
  return null;
});

const avatar = computed(() => createSeededAvatar(`${props.roomCode}:${props.participant.pid}`, props.isHost));
</script>

<template>
  <div
    class="user-frame"
    :class="`status-${status}`"
    :data-testid="`participant-${participant.pid}`"
    :aria-label="`${participant.name}: ${statusLabel}`"
  >
    <span v-if="isHost" class="host-badge" data-testid="host-badge">ХОСТ</span>
    <span class="user-status-pill">{{ statusLabel }}</span>
    <span v-if="gameTimerFormatted" class="game-timer-pill">⏱️ {{ gameTimerFormatted }}</span>

    <div class="user-inner">
      <PlayerAvatar :avatar="avatar" />
      <span class="user-label">{{ isSelf ? "ВЫ" : participant.name }}</span>
    </div>
  </div>
</template>

<style scoped>
.user-frame {
  width: 116px;
  height: 116px;
  border-radius: 22px;
  padding: 8px;
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  transition:
    transform 0.36s var(--spring-bounce),
    box-shadow 0.25s ease;
}

.user-frame:hover {
  transform: translateY(-5px) scale(1.04) rotate(-1deg);
}

.status-ready {
  background: linear-gradient(180deg, #3df24f 0%, var(--ready) 100%);
  border: 2.5px solid var(--ink-black);
  box-shadow:
    0 6px 0 var(--ready-dark),
    0 9px 0 var(--ink-black),
    inset 0 3px 2px rgba(255, 255, 255, 0.75);
}

.status-ingame {
  background: linear-gradient(180deg, #00e5ff 0%, #00b0ff 100%);
  border: 2.5px solid var(--ink-black);
  box-shadow:
    0 6px 0 #0081cb,
    0 9px 0 var(--ink-black),
    inset 0 3px 2px rgba(255, 255, 255, 0.75);
}

.status-connected {
  background: linear-gradient(180deg, #f9fc49 0%, var(--connected) 100%);
  border: 2.5px solid var(--ink-black);
  box-shadow:
    0 6px 0 var(--connected-dark),
    0 9px 0 var(--ink-black),
    inset 0 3px 2px rgba(255, 255, 255, 0.75);
}

.status-offline {
  background: linear-gradient(180deg, #d2d5db 0%, var(--lost) 100%);
  border: 2.5px solid var(--ink-black);
  box-shadow:
    0 6px 0 var(--lost-dark),
    0 9px 0 var(--ink-black),
    inset 0 3px 2px rgba(255, 255, 255, 0.65);
}

.user-inner {
  width: 100%;
  height: 100%;
  border-radius: 14px;
  border: 2px solid var(--ink-black);
  background: linear-gradient(160deg, #e0b4e8 0%, #bc7cc7 100%);
  box-shadow:
    inset 0 4px 8px rgba(0, 0, 0, 0.22),
    inset 0 -2px 0 rgba(255, 255, 255, 0.45);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: flex-end;
  padding: 4px 5px 5px;
  position: relative;
  overflow: hidden;
}

.user-inner::before {
  content: "";
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 40%;
  background: linear-gradient(180deg, rgba(255, 255, 255, 0.48), rgba(255, 255, 255, 0));
  pointer-events: none;
  z-index: 2;
}

.user-label {
  position: relative;
  z-index: 3;
  font-size: 11px;
  font-weight: 900;
  letter-spacing: 0.04em;
  color: var(--ink-black);
  text-transform: uppercase;
  background: rgba(255, 255, 255, 0.86);
  border: 1.5px solid var(--ink-black);
  padding: 1px 7px;
  border-radius: 8px;
  max-width: 100%;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.user-status-pill {
  position: absolute;
  top: -11px;
  right: -8px;
  background: var(--ink-black);
  color: #fff;
  font-size: 10px;
  font-weight: 800;
  padding: 3px 7px;
  border-radius: var(--r-pill);
  border: 2px solid #fff;
  z-index: 6;
  white-space: nowrap;
}

.game-timer-pill {
  position: absolute;
  bottom: -10px;
  background: #00e5ff;
  color: #0a0e17;
  font-size: 10px;
  font-weight: 900;
  padding: 2px 7px;
  border-radius: 10px;
  border: 1.5px solid #0a0e17;
  z-index: 6;
  white-space: nowrap;
}

.host-badge {
  position: absolute;
  top: -11px;
  left: -8px;
  background: var(--accent);
  color: var(--ink-black);
  font-size: 10px;
  font-weight: 900;
  letter-spacing: 0.06em;
  padding: 3px 7px;
  border-radius: var(--r-pill);
  border: 2px solid var(--ink-black);
  z-index: 6;
}

@media (max-width: 960px) {
  .user-frame {
    width: 92px;
    height: 92px;
  }
}
</style>
