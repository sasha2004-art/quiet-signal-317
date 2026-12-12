<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from "vue";
import type { Snapshot } from "../api/types";
import { useRoom } from "../composables/useRoom";
import { getGameTheme } from "../utils/gameThemes";
import MetroBackground from "../components/MetroBackground.vue";
import GameDeck from "../components/GameDeck.vue";
import PlayerCard from "../components/PlayerCard.vue";
import ConnectionBanner from "../components/ConnectionBanner.vue";
import LogPanel from "../components/LogPanel.vue";

const props = defineProps<{
  initial: Snapshot;
}>();

const emit = defineEmits<{
  leave: [];
}>();

const {
  room,
  you,
  games,
  self,
  isHost,
  activeGame,
  allReady,
  canLaunch,
  launchReason,
  connection,
  recoveryMs,
  error,
  busy,
  log,
  toggleReady,
  selectGame,
  launch,
  leave,
} = useRoom(props.initial);

const logOpen = ref(false);
const toast = ref<string | null>(null);
const launching = ref(false);
let toastTimer: number | undefined;

watch(
  () => room.value.hostPid,
  (next, prev) => {
    if (!prev || !next || next === prev) return;
    const name = room.value.participants.find((p) => p.pid === next)?.name ?? "участник";
    showToast(next === you.value.pid ? "Вы стали хостом" : `Хост: ${name}`);
  }
);

const activeIndex = computed(() => {
  const idx = games.value.findIndex((g) => g.id === room.value.gameId);
  return idx >= 0 ? idx : 0;
});

const theme = computed(() => getGameTheme(room.value.gameId ?? games.value[0]?.id ?? "battle-arena"));

const selfStatus = computed(() => {
  if (!self.value) return "нет связи";
  if (self.value.status === "lost") return "нет связи";
  return self.value.ready ? "готов" : "в комнате";
});

const hint = computed(() => {
  if (connection.value === "lost") return "Соединение потеряно";
  if (connection.value === "reconnecting") return "Переподключаемся…";
  if (room.value.participants.length < 2) return "Отправьте ссылку второму игроку";
  if (!room.value.gameId) return isHost.value ? "Выберите игру" : "Хост выбирает игру";
  if (room.value.launch) return "Игра запущена";
  if (!allReady.value) {
    const waiting = room.value.participants.find((p) => p.status !== "connected" || !p.ready);
    return waiting ? `Ждём ${waiting.name}` : "Не все готовы";
  }
  return isHost.value ? "Все готовы — запускайте" : "Ждём запуска от хоста";
});

const emptySlots = computed(() => Math.max(0, 3 - room.value.participants.length));
const inviteUrl = computed(() => `${window.location.origin}/?room=${encodeURIComponent(room.value.code)}`);

function showToast(message: string) {
  toast.value = message;
  window.clearTimeout(toastTimer);
  toastTimer = window.setTimeout(() => {
    toast.value = null;
  }, 2800);
}

async function copyInvite() {
  try {
    await navigator.clipboard.writeText(inviteUrl.value);
    showToast("Ссылка скопирована");
  } catch {
    showToast("Не удалось скопировать — скопируйте из адресной строки");
  }
}

async function onSelect(gameId: string) {
  if (!isHost.value) return;
  await selectGame(gameId);
}

async function onLaunch() {
  if (launching.value) return;
  if (room.value.launch?.gameUrl) {
    window.open(room.value.launch.gameUrl, "_blank", "noopener,noreferrer");
    return;
  }
  if (!isHost.value || !canLaunch.value) return;

  launching.value = true;
  // Окно открываем сразу в обработчике клика, иначе popup blocker его съест.
  const popup = window.open("about:blank", "_blank");
  try {
    const url = await launch();
    if (!url) {
      popup?.close();
      return;
    }
    if (popup) {
      popup.opener = null;
      popup.location.href = url;
    } else {
      showToast("Разрешите всплывающие окна или нажмите «Открыть игру»");
    }
  } finally {
    launching.value = false;
  }
}

async function onLeave() {
  await leave();
  emit("leave");
}

onBeforeUnmount(() => {
  window.clearTimeout(toastTimer);
});
</script>

<template>
  <div class="room-shell" :style="{ '--game-accent': theme.accent }">
    <MetroBackground :games="games" :active-index="activeIndex" />

    <ConnectionBanner :state="connection" :recovery-ms="recoveryMs" />

    <header class="top-hud">
      <div class="hud-left">
        <div class="metro-badge">
          <span class="dot" />
          <span data-testid="room-code">ROOM #{{ room.code }}</span>
        </div>

        <button type="button" class="pill-btn small" data-testid="invite-top" @click="copyInvite">
          <span>ИНВАЙТ</span>
          <span class="pill-sub">ССЫЛКА</span>
        </button>
      </div>

      <div class="action-hint" aria-live="polite">{{ hint }}</div>

      <button
        type="button"
        class="settings-btn"
        data-testid="log-btn"
        aria-label="Журнал событий"
        @click="logOpen = true"
      >
        <svg viewBox="0 0 24 24" fill="none" stroke="#121212" stroke-width="2.4" aria-hidden="true">
          <circle cx="12" cy="12" r="3.2" />
          <path
            d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"
          />
        </svg>
      </button>
    </header>

    <GameDeck
      :games="games"
      :active-id="room.gameId"
      :can-select="isHost && !busy"
      @select="onSelect"
    />

    <div v-if="room.launch && activeGame" class="launched-banner" data-testid="launched-banner" role="status" aria-live="polite">
      <span>Игра запущена: <strong>«{{ activeGame.title }}»</strong></span>
      <a
        class="open-game-link"
        :href="room.launch.gameUrl || activeGame.launchUrl"
        target="_blank"
        rel="noopener noreferrer"
      >
        Открыть игру ↗
      </a>
    </div>

    <footer class="bottom-bar">
      <div class="left-controls">
        <button type="button" class="pill-btn" data-testid="invite-btn" @click="copyInvite">
          <span>ИНВАЙТ</span>
          <span class="pill-sub">ССЫЛКА</span>
        </button>

        <button
          type="button"
          class="circle-btn"
          data-testid="ready-btn"
          :class="{ 'is-ready': self?.ready && self?.status === 'connected' }"
          :disabled="busy || self?.status !== 'connected'"
          :title="`Статус: ${selfStatus}`"
          @click="toggleReady"
        >
          {{ self?.ready ? "ГОТОВ" : "ГОТОВ?" }}
        </button>
      </div>

      <section class="users-dock" aria-live="polite">
        <div class="users-list">
          <PlayerCard
            v-for="p in room.participants"
            :key="p.pid"
            :participant="p"
            :room-code="room.code"
            :is-self="p.pid === you.pid"
            :is-host="p.pid === room.hostPid"
          />

          <div
            v-for="slot in emptySlots"
            :key="`empty-${slot}`"
            class="user-frame status-offline empty-frame"
          >
            <div class="user-inner empty-slot">
              <svg width="30" height="30" viewBox="0 0 48 48" fill="none" stroke="#121212" stroke-width="4" stroke-linecap="round" aria-hidden="true">
                <line x1="24" y1="12" x2="24" y2="36" />
                <line x1="12" y1="24" x2="36" y2="24" />
              </svg>
              <span class="user-label">СВОБОДНО</span>
            </div>
          </div>
        </div>

        <div class="launch-zone">
          <button
            type="button"
            class="launch-btn"
            data-testid="launch-btn"
            :disabled="!room.launch && (!canLaunch || launching)"
            :title="launchReason"
            @click="onLaunch"
          >
            {{ room.launch ? "Открыть игру" : "Запустить игру" }}
          </button>
          <span class="launch-sub">{{ room.launch ? "Игра уже запущена" : launchReason }}</span>
        </div>
      </section>

      <button type="button" class="leave-btn" title="Выйти из комнаты" @click="onLeave">
        Выйти
      </button>
    </footer>

    <p v-if="error" class="error-banner" role="alert">{{ error }}</p>
    <div v-if="toast" class="toast" role="status">{{ toast }}</div>

    <LogPanel :open="logOpen" :entries="log" @close="logOpen = false" />
  </div>
</template>

<style scoped>
.room-shell {
  width: 100vw;
  height: 100vh;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  position: relative;
  user-select: none;
}

.top-hud {
  position: relative;
  z-index: 35;
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 14px;
  padding: 14px 28px 0;
}

.hud-left {
  display: flex;
  align-items: center;
  gap: 10px;
}

.metro-badge {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  background: var(--ink-black);
  color: #fff;
  padding: 8px 16px;
  border-radius: var(--r-pill);
  font-weight: 800;
  font-size: 13px;
  letter-spacing: 0.04em;
  box-shadow: 0 5px 0 rgba(0, 0, 0, 0.22);
}

.metro-badge .dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background: var(--game-accent);
  box-shadow: 0 0 10px var(--game-accent);
}

.action-hint {
  background: rgba(255, 255, 255, 0.94);
  border: 2.5px solid var(--ink-black);
  border-radius: var(--r-pill);
  padding: 7px 18px;
  font-weight: 800;
  font-size: 13px;
  box-shadow: 4px 4px 0 var(--ink-black);
}

.bottom-bar {
  position: relative;
  z-index: 25;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  padding: 0 36px 26px;
  width: 100%;
}

.left-controls {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  flex-shrink: 0;
}

.pill-btn {
  width: 98px;
  height: 54px;
  border-radius: var(--r-pill);
  background: linear-gradient(180deg, #fff 0%, #eceef2 100%);
  border: 3px solid var(--ink-black);
  box-shadow:
    0 6px 0 var(--ink-black),
    inset 0 3px 0 #fff;
  font-weight: 900;
  font-size: 12px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  line-height: 1.1;
  transition:
    transform 0.3s var(--spring-bounce),
    box-shadow 0.2s ease,
    background 0.2s ease;
}

.pill-btn.small {
  width: 88px;
  height: 42px;
}

.pill-sub {
  font-size: 9px;
  opacity: 0.75;
}

.pill-btn:hover {
  background: #fff9cc;
  transform: translateY(-3px) scale(1.05);
  box-shadow:
    0 9px 0 var(--ink-black),
    inset 0 3px 0 #fff;
}

.pill-btn:active {
  transform: translateY(4px) scale(0.92);
  box-shadow: 0 2px 0 var(--ink-black);
}

.circle-btn {
  width: 70px;
  height: 70px;
  border-radius: 50%;
  background: linear-gradient(180deg, #fff 0%, #e5e8ef 100%);
  border: 3px solid var(--ink-black);
  box-shadow:
    0 7px 0 var(--ink-black),
    inset 0 4px 0 #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 900;
  font-size: 11px;
  text-transform: uppercase;
  transition:
    transform 0.32s var(--spring-bounce),
    box-shadow 0.2s ease,
    background 0.25s ease;
}

.circle-btn:hover:not(:disabled) {
  transform: translateY(-5px) scale(1.09);
  box-shadow:
    0 11px 0 var(--ink-black),
    inset 0 4px 0 #fff;
}

.circle-btn.is-ready {
  background: linear-gradient(180deg, #4df55d 0%, #16bf27 100%);
  color: #fff;
  text-shadow: 0 1px 0 rgba(0, 0, 0, 0.45);
}

.circle-btn:active:not(:disabled) {
  transform: translateY(4px) scale(0.9);
  box-shadow: 0 2px 0 var(--ink-black);
}

.circle-btn:disabled {
  opacity: 0.6;
}

.users-dock {
  flex: 1;
  max-width: 1040px;
  min-height: 150px;
  background: var(--surface);
  backdrop-filter: blur(8px);
  border: 3.5px solid var(--ink-black);
  border-radius: var(--r-dock);
  padding: 16px 26px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  box-shadow:
    0 10px 0 rgba(18, 18, 18, 0.22),
    inset 0 4px 0 rgba(255, 255, 255, 0.9);
}

.users-list {
  display: flex;
  align-items: center;
  gap: 18px;
  flex-wrap: wrap;
}

.user-frame.status-offline.empty-frame {
  width: 116px;
  height: 116px;
  border-radius: 22px;
  padding: 8px;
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
  background: linear-gradient(160deg, #cfd1d8 0%, #a9acb8 100%);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 4px;
}

.user-label {
  font-size: 11px;
  font-weight: 900;
  letter-spacing: 0.04em;
  color: var(--ink-black);
  text-transform: uppercase;
  background: rgba(255, 255, 255, 0.86);
  border: 1.5px solid var(--ink-black);
  padding: 1px 7px;
  border-radius: 8px;
}

.launch-zone {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 6px;
  flex-shrink: 0;
}

.launch-btn {
  background: linear-gradient(180deg, var(--game-accent) 0%, #121212 195%);
  color: #fff;
  border: 3px solid var(--ink-black);
  border-radius: 20px;
  padding: 14px 24px;
  font-size: 15px;
  font-weight: 900;
  letter-spacing: 0.03em;
  text-transform: uppercase;
  text-shadow: 0 1.5px 0 rgba(0, 0, 0, 0.55);
  box-shadow:
    0 6px 0 var(--ink-black),
    inset 0 3px 0 rgba(255, 255, 255, 0.5);
  transition:
    transform 0.3s var(--spring-bounce),
    box-shadow 0.2s ease,
    opacity 0.2s ease,
    background 0.4s ease;
}

.launch-btn:not(:disabled):hover {
  transform: translateY(-4px) scale(1.05);
  box-shadow:
    0 10px 0 var(--ink-black),
    inset 0 3px 0 rgba(255, 255, 255, 0.55);
}

.launch-btn:not(:disabled):active {
  transform: translateY(4px) scale(0.93);
  box-shadow: 0 2px 0 var(--ink-black);
}

.launch-btn:disabled {
  background: linear-gradient(180deg, #b5b8bf 0%, #8f939c 100%);
  opacity: 0.85;
  text-shadow: none;
}

.launch-sub {
  font-size: 11px;
  font-weight: 800;
  color: #333;
}

.leave-btn {
  flex-shrink: 0;
  background: #fff;
  color: #d90429;
  border: 2.5px solid var(--ink-black);
  border-radius: 14px;
  padding: 10px 14px;
  font-size: 12px;
  font-weight: 900;
  text-transform: uppercase;
  box-shadow: 0 3px 0 var(--ink-black);
}

.settings-btn {
  width: 52px;
  height: 52px;
  border-radius: 18px;
  background: linear-gradient(180deg, #fff 0%, #e1e5ed 100%);
  border: 3.5px solid var(--ink-black);
  box-shadow:
    0 6px 0 var(--ink-black),
    inset 0 4px 0 #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.settings-btn svg {
  width: 26px;
  height: 26px;
}

.launched-banner {
  position: relative;
  z-index: 26;
  align-self: center;
  margin-bottom: 10px;
  background: #141414;
  color: #fff;
  border: 3px solid #fff;
  border-radius: var(--r-pill);
  padding: 8px 18px;
  display: flex;
  align-items: center;
  gap: 14px;
  font-size: 13px;
  font-weight: 800;
  box-shadow: 0 6px 0 rgba(0, 0, 0, 0.28);
}

.open-game-link {
  background: var(--admin-lime);
  color: var(--ink-black);
  text-decoration: none;
  font-weight: 900;
  padding: 5px 12px;
  border-radius: var(--r-pill);
  border: 2px solid var(--ink-black);
}

.error-banner {
  position: fixed;
  left: 50%;
  bottom: 180px;
  transform: translateX(-50%);
  z-index: 75;
  background: #ff2a3c;
  color: #fff;
  border: 2.5px solid var(--ink-black);
  border-radius: 14px;
  padding: 10px 16px;
  font-size: 13px;
  font-weight: 900;
  box-shadow: 0 4px 0 var(--ink-black);
}

.toast {
  position: fixed;
  right: 28px;
  bottom: 28px;
  z-index: 90;
  background: var(--ink-black);
  color: #fff;
  padding: 10px 16px;
  border-radius: 12px;
  font-size: 13px;
  font-weight: 800;
  box-shadow: 0 4px 0 rgba(0, 0, 0, 0.3);
}

@media (max-width: 1100px) {
  .bottom-bar {
    padding: 0 16px 16px;
    gap: 10px;
  }
  .users-dock {
    padding: 12px 16px;
  }
  .nav-arrow {
    display: none;
  }
}

@media (max-width: 900px) {
  .users-dock {
    flex-wrap: wrap;
    justify-content: center;
  }
  .launch-zone {
    align-items: center;
  }
  .leave-btn {
    display: none;
  }
}
</style>
