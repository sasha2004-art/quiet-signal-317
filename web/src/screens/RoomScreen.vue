<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import type { Snapshot } from "../api/types";
import { useRoom } from "../composables/useRoom";
import { useAuth } from "../composables/useAuth";
import { useGameTimer } from "../composables/useGameTimer";
import { getGameTheme } from "../utils/gameThemes";
import MetroBackground from "../components/MetroBackground.vue";
import GameDeck from "../components/GameDeck.vue";
import PlayerCard from "../components/PlayerCard.vue";
import ConnectionBanner from "../components/ConnectionBanner.vue";
import LogPanel from "../components/LogPanel.vue";
import ChatPanel from "../components/ChatPanel.vue";
import InviteModal from "../components/InviteModal.vue";
import AddGameModal from "../components/AddGameModal.vue";
import InviteNotificationModal from "../components/InviteNotificationModal.vue";
import GameIframeModal from "../components/GameIframeModal.vue";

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
  chatMessages,
  autoGameUrl,
  toggleReady,
  selectGame,
  launch,
  sendChat,
  setInGame,
  addGame,
  leave,
} = useRoom(props.initial);

const isSelfInGame = computed(() => self.value?.inGame ?? false);
const roomCodeRef = computed(() => room.value.code);
const serverGameTimeRef = computed(() => self.value?.gameTime ?? 0);

const { formattedTime } = useGameTimer(
  roomCodeRef,
  isSelfInGame,
  connection,
  serverGameTimeRef
);

const logOpen = ref(false);
const chatOpen = ref(true);
const inviteModalOpen = ref(false);
const addGameModalOpen = ref(false);
const { currentUser, authEnabled, checkAuth } = useAuth();
const incomingInvite = ref<{ fromName: string; roomCode: string } | null>(null);

onMounted(() => {
  void checkAuth();
});

const loginUrl = computed(() => {
  const returnTo = window.location.pathname + window.location.search;
  return `/api/auth/yandex?returnTo=${encodeURIComponent(returnTo)}`;
});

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

watch(
  () => log.value[0],
  (latest) => {
    if (latest && latest.type === "user_invited") {
      const summary = latest.summary;
      const login = currentUser.value?.login;
      if (summary && login && summary.toLowerCase().includes(login.toLowerCase())) {
        incomingInvite.value = {
          fromName: "Игрок",
          roomCode: room.value.code,
        };
      }
    }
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
  if (self.value.inGame) return "в игре";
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
  if (room.value.launch || autoGameUrl.value) {
    await setInGame(true);
    return;
  }
  if (!isHost.value || !canLaunch.value) return;

  launching.value = true;
  try {
    const url = await launch();
    if (url) {
      await setInGame(true);
    }
  } finally {
    launching.value = false;
  }
}

async function togglePauseGame() {
  if (isSelfInGame.value) {
    await setInGame(false);
    showToast("Таймер поставлен на паузу");
  } else {
    await setInGame(true);
    showToast("Игра возобновлена!");
  }
}

async function handleExitGame() {
  await setInGame(false);
}

function handleInvited(user: string) {
  showToast(`Приглашение отправлено ${user}`);
}

async function handleAddGame(urlOrAppId: string, title?: string) {
  await addGame(urlOrAppId, title);
  showToast("Игра добавлена в каталог!");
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
        <div class="brand-chip" aria-hidden="true">
          <span class="brand-icon">Я</span>
          <span class="brand-label">Игры</span>
        </div>

        <div class="metro-badge">
          <span class="dot" />
          <span data-testid="room-code">ROOM #{{ room.code }}</span>
        </div>

        <button type="button" class="hud-btn" data-testid="invite-top" @click="copyInvite">
          Скопировать ссылку
        </button>
      </div>

      <div class="action-hint" aria-live="polite">
        <span class="hint-dot" :class="{ ready: allReady }" />
        <span>{{ hint }}</span>
      </div>

      <div class="hud-right">
        <button
          type="button"
          class="hud-btn"
          :class="{ 'is-active': chatOpen }"
          aria-label="Чат лобби"
          @click="chatOpen = !chatOpen"
        >
          💬 <span>Чат</span>
        </button>

        <button type="button" class="hud-btn" @click="addGameModalOpen = true">
          + <span>Игра Яндекс</span>
        </button>

        <a v-if="authEnabled && !currentUser" class="hud-btn" :href="loginUrl">
          👤 <span>Войти</span>
        </a>
        <span v-else-if="currentUser" class="hud-btn account-chip">
          👤 <span>{{ currentUser.displayName }}</span>
        </span>

        <button
          type="button"
          class="hud-btn"
          data-testid="log-btn"
          aria-label="Журнал событий"
          @click="logOpen = true"
        >
          <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <polyline points="4 17 10 11 4 5" />
            <line x1="12" y1="19" x2="20" y2="19" />
          </svg>
          <span>Журнал</span>
        </button>
      </div>
    </header>

    <aside v-if="chatOpen" class="left-chat-drawer">
      <ChatPanel :messages="chatMessages" :current-pid="you.pid" @send="sendChat" />
    </aside>

    <GameDeck
      :games="games"
      :active-id="room.gameId"
      :can-select="isHost && !busy"
      @select="onSelect"
    />

    <div
      v-if="room.launch && activeGame"
      class="launched-banner"
      data-testid="launched-banner"
      role="status"
      aria-live="polite"
    >
      <span class="launched-dot" />
      <span>Игра запущена: <strong>«{{ activeGame.title }}»</strong></span>
      <span class="timer-badge">⏱️ {{ formattedTime() }}</span>
      <button type="button" class="banner-btn" @click="togglePauseGame">
        {{ isSelfInGame ? "⏸ Пауза" : "▶ Продолжить" }}
      </button>
      <button type="button" class="open-game-link" @click="onLaunch">
        Открыть оверлей 🎮
      </button>
    </div>

    <footer class="bottom-bar">
      <section class="users-dock" aria-live="polite">
        <div class="left-controls">
          <button type="button" class="dock-btn secondary" data-testid="invite-btn" @click="copyInvite">
            Инвайт
          </button>

          <button
            type="button"
            class="dock-btn secondary"
            data-testid="invite-user-btn"
            @click="inviteModalOpen = true"
          >
            + Игрок
          </button>

          <button
            type="button"
            class="dock-btn ready-toggle"
            data-testid="ready-btn"
            :class="{ 'is-ready': self?.ready && self?.status === 'connected' }"
            :disabled="busy || self?.status !== 'connected'"
            :title="`Статус: ${selfStatus}`"
            @click="toggleReady"
          >
            <span class="ready-indicator" />
            <span>{{ self?.ready ? "Готов" : "Готов?" }}</span>
          </button>
        </div>

        <div class="dock-divider" aria-hidden="true" />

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
            class="empty-slot"
          >
            <span class="empty-plus" aria-hidden="true">+</span>
            <span class="empty-label">Свободно</span>
          </div>
        </div>

        <div class="dock-divider" aria-hidden="true" />

        <div class="right-controls">
          <div class="launch-zone">
            <button
              type="button"
              class="launch-btn"
              data-testid="launch-btn"
              :disabled="!room.launch && (!canLaunch || launching)"
              :title="launchReason"
              @click="onLaunch"
            >
              {{ room.launch ? (isSelfInGame ? "В игру 🎮" : "Открыть игру 🎮") : "Запустить игру" }}
            </button>
            <span class="launch-sub">{{ room.launch ? (isSelfInGame ? "Игра задействована" : "Нажмите для входа в игру") : launchReason }}</span>
          </div>

          <button type="button" class="leave-btn" title="Выйти из комнаты" @click="onLeave">
            Выйти
          </button>
        </div>
      </section>
    </footer>

    <GameIframeModal
      v-if="isSelfInGame && room.launch && (autoGameUrl || activeGame?.launchUrl)"
      :game-url="autoGameUrl || activeGame?.launchUrl || ''"
      :game-title="activeGame?.title"
      :formatted-time="formattedTime()"
      :is-paused="!isSelfInGame"
      @toggle-pause="togglePauseGame"
      @close="handleExitGame"
    />

    <InviteModal
      v-if="inviteModalOpen"
      :room-code="room.code"
      @invited="handleInvited"
      @close="inviteModalOpen = false"
    />

    <AddGameModal
      v-if="addGameModalOpen"
      @add="handleAddGame"
      @close="addGameModalOpen = false"
    />

    <InviteNotificationModal
      v-if="incomingInvite"
      :from-name="incomingInvite.fromName"
      :room-code="incomingInvite.roomCode"
      @accept="incomingInvite = null"
      @reject="incomingInvite = null"
    />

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
  height: 58px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 14px;
  padding: 0 24px;
  background: var(--surface);
  border-bottom: 1px solid var(--border);
}

.hud-left,
.hud-right {
  display: flex;
  align-items: center;
  gap: 10px;
}

.brand-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding-right: 6px;
}

.brand-icon {
  width: 22px;
  height: 22px;
  border-radius: 6px;
  background: var(--accent);
  color: var(--accent-ink);
  font-size: 12px;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.brand-label {
  font-size: 13px;
  font-weight: 500;
  color: var(--text);
}

.metro-badge {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  background: var(--surface-2);
  border: 1px solid var(--border);
  color: var(--text);
  padding: 5px 12px;
  border-radius: var(--r-pill);
  font-family: var(--font-mono);
  font-weight: 500;
  font-size: 12px;
  letter-spacing: 0.03em;
}

.metro-badge .dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--game-accent);
}

.hud-btn {
  height: 32px;
  padding: 0 12px;
  border-radius: 8px;
  background: var(--surface-2);
  border: 1px solid var(--border);
  color: var(--muted);
  font-size: 12.5px;
  font-weight: 400;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  transition:
    background 0.16s var(--ease-out),
    color 0.16s var(--ease-out),
    border-color 0.16s var(--ease-out);
}

.hud-btn:hover {
  background: var(--surface-3);
  color: var(--text);
  border-color: var(--border-strong);
}

.hud-btn.is-active {
  background: var(--accent-soft);
  border-color: rgba(255, 208, 13, 0.6);
  color: var(--text);
}

.left-chat-drawer {
  position: fixed;
  left: 16px;
  top: 72px;
  bottom: 100px;
  width: 300px;
  z-index: 28;
  display: flex;
  min-height: 0;
}

.left-chat-drawer > * {
  width: 100%;
  height: 100%;
}

.action-hint {
  position: absolute;
  left: 50%;
  transform: translateX(-50%);
  display: inline-flex;
  align-items: center;
  gap: 8px;
  background: var(--surface-2);
  border: 1px solid var(--border);
  border-radius: var(--r-pill);
  padding: 5px 14px;
  color: var(--muted);
  font-weight: 400;
  font-size: 12.5px;
  white-space: nowrap;
}

.hint-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--accent);
}

.hint-dot.ready {
  background: var(--ready);
}

.bottom-bar {
  position: relative;
  z-index: 25;
  display: flex;
  justify-content: center;
  padding: 0 24px 20px;
  width: 100%;
}

.users-dock {
  width: min(1060px, 100%);
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--r-dock);
  padding: 12px 16px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  box-shadow: var(--shadow-lg);
}

.left-controls {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.dock-divider {
  width: 1px;
  height: 40px;
  background: var(--border);
  flex-shrink: 0;
}

.dock-btn {
  height: 42px;
  padding: 0 14px;
  border-radius: 10px;
  border: 1px solid var(--border-strong);
  background: var(--surface-2);
  color: var(--text);
  font-size: 13.5px;
  font-weight: 500;
  display: inline-flex;
  align-items: center;
  gap: 7px;
  transition:
    background 0.16s var(--ease-out),
    border-color 0.16s var(--ease-out),
    transform 0.12s var(--ease-out);
}

.dock-btn:hover:not(:disabled) {
  background: var(--surface-3);
  border-color: rgba(45, 45, 47, 0.22);
}

.dock-btn:active:not(:disabled) {
  transform: scale(0.985);
}

.dock-btn:disabled {
  opacity: 0.5;
}

.ready-toggle .ready-indicator {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--faint);
  transition: background 0.16s var(--ease-out);
}

.ready-toggle.is-ready {
  background: var(--ready-bg);
  border-color: rgba(31, 200, 82, 0.45);
  color: var(--ready-dark);
}

.ready-toggle.is-ready .ready-indicator {
  background: var(--ready);
  box-shadow: 0 0 0 3px rgba(31, 200, 82, 0.18);
}

.users-list {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  flex-wrap: wrap;
}

.empty-slot {
  min-width: 136px;
  height: 62px;
  border-radius: 14px;
  border: 1px dashed var(--border-strong);
  background: var(--surface-2);
  color: var(--faint);
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 0 12px;
}

.empty-plus {
  font-size: 15px;
  font-weight: 400;
}

.empty-label {
  font-size: 12.5px;
  font-weight: 400;
}

.right-controls {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-shrink: 0;
}

.launch-zone {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 3px;
}

.launch-btn {
  height: 42px;
  background: var(--accent);
  color: var(--accent-ink);
  border: 1px solid transparent;
  border-radius: 10px;
  padding: 0 18px;
  font-size: 13.5px;
  font-weight: 500;
  transition:
    background 0.16s var(--ease-out),
    transform 0.12s var(--ease-out),
    opacity 0.16s var(--ease-out);
}

.launch-btn:not(:disabled):hover {
  background: var(--accent-hover);
}

.launch-btn:not(:disabled):active {
  transform: scale(0.985);
}

.launch-btn:disabled {
  background: var(--surface-3);
  color: var(--faint);
  border-color: transparent;
}

.launch-sub {
  font-size: 11.5px;
  font-weight: 400;
  color: var(--faint);
}

.leave-btn {
  height: 42px;
  background: transparent;
  color: var(--muted);
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 0 13px;
  font-size: 12.5px;
  font-weight: 400;
  transition:
    background 0.16s var(--ease-out),
    color 0.16s var(--ease-out),
    border-color 0.16s var(--ease-out);
}

.leave-btn:hover {
  background: var(--danger-bg);
  color: var(--danger-text);
  border-color: var(--danger-border);
}

.launched-banner {
  position: relative;
  z-index: 26;
  align-self: center;
  margin-bottom: 10px;
  background: var(--surface);
  color: var(--text);
  border: 1px solid rgba(31, 200, 82, 0.45);
  border-radius: var(--r-pill);
  padding: 7px 10px 7px 16px;
  display: flex;
  align-items: center;
  gap: 12px;
  font-size: 13px;
  font-weight: 400;
  box-shadow: var(--shadow-md);
  flex-wrap: wrap;
  justify-content: center;
}

.timer-badge {
  font-family: var(--font-mono);
  font-size: 12px;
  font-weight: 500;
  color: var(--violet);
  background: var(--violet-soft);
  padding: 4px 10px;
  border-radius: var(--r-pill);
}

.banner-btn {
  border: 1px solid var(--border-strong);
  background: var(--surface-2);
  color: var(--text);
  font-size: 12.5px;
  font-weight: 500;
  padding: 5px 12px;
  border-radius: var(--r-pill);
  transition: background 0.16s var(--ease-out);
}

.banner-btn:hover {
  background: var(--surface-3);
}

.launched-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--ready);
  box-shadow: 0 0 0 3px rgba(31, 200, 82, 0.16);
}

.open-game-link {
  background: var(--accent);
  color: var(--accent-ink);
  text-decoration: none;
  border: none;
  font-family: inherit;
  cursor: pointer;
  font-size: 12.5px;
  font-weight: 500;
  padding: 5px 12px;
  border-radius: var(--r-pill);
  transition: background 0.16s var(--ease-out);
}

.open-game-link:hover {
  background: var(--accent-hover);
}

.error-banner {
  position: fixed;
  left: 50%;
  bottom: 110px;
  transform: translateX(-50%);
  z-index: 75;
  background: var(--danger-bg);
  color: var(--danger-text);
  border: 1px solid var(--danger-border);
  border-radius: 10px;
  padding: 9px 14px;
  font-size: 12.5px;
  font-weight: 400;
  box-shadow: var(--shadow-md);
}

.toast {
  position: fixed;
  right: 24px;
  bottom: 24px;
  z-index: 90;
  background: var(--text);
  color: #ffffff;
  border: none;
  padding: 9px 14px;
  border-radius: 10px;
  font-size: 12.5px;
  font-weight: 400;
  box-shadow: var(--shadow-md);
}

@media (max-width: 1024px) {
  .users-dock {
    flex-wrap: wrap;
    justify-content: center;
  }
  .dock-divider {
    display: none;
  }
}

@media (max-width: 900px) {
  .action-hint {
    display: none;
  }
  .left-chat-drawer {
    top: auto;
    bottom: 96px;
    width: min(300px, calc(100vw - 24px));
    height: min(420px, 45vh);
  }
}
</style>
