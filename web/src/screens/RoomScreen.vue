<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from "vue";
import type { Snapshot, User } from "../api/types";
import { useRoom } from "../composables/useRoom";
import { useGameTimer } from "../composables/useGameTimer";
import { getGameTheme } from "../utils/gameThemes";
import MetroBackground from "../components/MetroBackground.vue";
import GameDeck from "../components/GameDeck.vue";
import PlayerCard from "../components/PlayerCard.vue";
import ConnectionBanner from "../components/ConnectionBanner.vue";
import LogPanel from "../components/LogPanel.vue";
import ChatPanel from "../components/ChatPanel.vue";
import AuthModal from "../components/AuthModal.vue";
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
const authModalOpen = ref(false);
const inviteModalOpen = ref(false);
const addGameModalOpen = ref(false);
const currentUser = ref<User | null>(null);

const incomingInvite = ref<{ fromName: string; roomCode: string } | null>(null);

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
      if (summary && currentUser.value && summary.includes(currentUser.value.username)) {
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

function handleAuthenticated(user: User) {
  currentUser.value = user;
  showToast(`Привет, ${user.name}!`);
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

      <div class="hud-right">
        <button
          type="button"
          class="metro-chip-btn chat-chip"
          :class="{ active: chatOpen }"
          @click="chatOpen = !chatOpen"
        >
          💬 ЧАТ
        </button>

        <button type="button" class="metro-chip-btn add-game-btn" @click="addGameModalOpen = true">
          + ИГРА YANDEX
        </button>

        <button type="button" class="metro-chip-btn auth-chip" @click="authModalOpen = true">
          {{ currentUser ? currentUser.name : 'ВХОД / РЕГ' }}
        </button>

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
              d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83 2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"
            />
          </svg>
        </button>
      </div>
    </header>

    <div class="main-room-layout">
      <!-- Плавающая Metro панель чата слева (не сдвигает карусель!) -->
      <aside v-if="chatOpen" class="left-chat-drawer">
        <ChatPanel
          :messages="chatMessages"
          :current-pid="you.pid"
          @send="sendChat"
        />
      </aside>

      <!-- Центрированная зона карусели 3D GameDeck -->
      <main class="deck-center-zone">
        <GameDeck
          :games="games"
          :active-id="room.gameId"
          :can-select="isHost && !busy"
          @select="onSelect"
        />
      </main>
    </div>

    <!-- Заметный баннер запуска игры для всех подключенных участников -->
    <div v-if="room.launch && activeGame" class="launched-banner" data-testid="launched-banner" role="status" aria-live="polite">
      <span class="launch-title">🚀 ИГРА ЗАПУЩЕНА ХОСТОМ: <strong>«{{ activeGame.title }}»</strong></span>
      <span class="timer-badge">⏱️ {{ formattedTime() }}</span>

      <button
        type="button"
        class="pause-btn"
        @click="togglePauseGame"
      >
        {{ isSelfInGame ? '⏸ ПАУЗА' : '▶ ВОЗОБНОВИТЬ' }}
      </button>

      <button
        type="button"
        class="open-game-link"
        @click="onLaunch"
      >
        Открыть оверлей 🎮
      </button>
    </div>

    <footer class="bottom-bar">
      <div class="left-controls">
        <button type="button" class="pill-btn user-invite-pill" data-testid="invite-user-btn" @click="inviteModalOpen = true">
          <span>+ ИГРОК</span>
          <span class="pill-sub">ИНВАЙТ</span>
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
        <div class="mobile-top-row">
          <button
            type="button"
            class="circle-btn mobile-ready-btn"
            :class="{ 'is-ready': self?.ready && self?.status === 'connected' }"
            :disabled="busy || self?.status !== 'connected'"
            @click="toggleReady"
          >
            {{ self?.ready ? "ГОТОВ" : "ГОТОВ?" }}
          </button>
        </div>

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
            {{ room.launch ? (isSelfInGame ? "В ИГРУ 🎮" : "ОТКРЫТЬ ИГРУ 🎮") : "Запустить игру" }}
          </button>
          <span class="launch-sub">{{ room.launch ? (isSelfInGame ? "Игра задействована" : "Нажмите для входа в игру") : launchReason }}</span>
        </div>
      </section>

      <button type="button" class="leave-btn" title="Выйти из комнаты" @click="onLeave">
        Выйти
      </button>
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

    <AuthModal
      v-if="authModalOpen"
      @authenticated="handleAuthenticated"
      @close="authModalOpen = false"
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
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 14px;
  padding: 14px 28px 0;
}

.hud-left,
.hud-right {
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

.metro-chip-btn {
  background: #ffffff;
  color: var(--ink-black);
  border: 2.5px solid var(--ink-black);
  border-radius: var(--r-pill);
  padding: 6px 14px;
  font-size: 12px;
  font-weight: 900;
  cursor: pointer;
  box-shadow: 0 4px 0 var(--ink-black);
  transition: transform 0.2s, background 0.2s;
}

.metro-chip-btn:hover {
  transform: translateY(-2px);
  background: #ffe853;
}

.chat-chip.active {
  background: #ffe853;
}

.add-game-btn {
  background: #3df24f;
  color: #000;
}

.auth-chip {
  background: #00e5ff;
}

.main-room-layout {
  position: relative;
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  min-height: 0;
}

.left-chat-drawer {
  position: absolute;
  left: 28px;
  top: 10px;
  bottom: 10px;
  width: 310px;
  z-index: 40;
  box-shadow: 0 10px 24px rgba(0, 0, 0, 0.35);
}

.deck-center-zone {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.bottom-bar {
  position: relative;
  z-index: 25;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  padding: 0 36px 20px;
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

.user-invite-pill {
  background: linear-gradient(180deg, #ffe853 0%, #ffb800 100%);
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
  transform: translateY(-3px) scale(1.05);
  box-shadow:
    0 9px 0 var(--ink-black),
    inset 0 3px 0 #fff;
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

.circle-btn:disabled {
  opacity: 0.6;
}

.users-dock {
  flex: 1;
  max-width: 1040px;
  min-height: 140px;
  background: var(--surface);
  backdrop-filter: blur(8px);
  border: 3.5px solid var(--ink-black);
  border-radius: var(--r-dock);
  padding: 14px 24px;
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
  cursor: pointer;
  font-size: 1.2rem;
}

.settings-btn svg {
  width: 26px;
  height: 26px;
}

.launched-banner {
  position: relative;
  z-index: 26;
  align-self: center;
  margin-bottom: 12px;
  background: linear-gradient(135deg, #fff033 0%, #ffd014 55%, #ff9d00 100%);
  color: var(--ink-black);
  border: 4px solid var(--ink-black);
  border-radius: var(--r-pill);
  padding: 10px 24px;
  display: flex;
  align-items: center;
  gap: 14px;
  font-size: 14px;
  font-weight: 900;
  box-shadow: 0 8px 0 var(--ink-black), inset 0 3px 0 #ffffff;
}

.launch-title {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--ink-black);
}

.timer-badge {
  background: #00e5ff;
  color: var(--ink-black);
  padding: 4px 12px;
  border-radius: var(--r-pill);
  font-weight: 900;
  border: 2px solid var(--ink-black);
  box-shadow: 0 3px 0 var(--ink-black);
}

.pause-btn {
  background: linear-gradient(180deg, #ff4757 0%, #d90429 100%);
  color: #fff;
  text-shadow: 0 1px 0 rgba(0, 0, 0, 0.4);
  font-weight: 900;
  font-size: 12px;
  padding: 6px 14px;
  border-radius: var(--r-pill);
  border: 2.5px solid var(--ink-black);
  box-shadow: 0 4px 0 var(--ink-black);
  cursor: pointer;
  transition: transform 0.2s;
}

.pause-btn:hover {
  transform: translateY(-2px);
}

.open-game-link {
  background: linear-gradient(180deg, #3df24f 0%, #16bf27 100%);
  color: #fff;
  text-shadow: 0 1px 0 rgba(0, 0, 0, 0.4);
  text-decoration: none;
  font-weight: 900;
  font-size: 12px;
  padding: 6px 16px;
  border-radius: var(--r-pill);
  border: 2.5px solid var(--ink-black);
  box-shadow: 0 4px 0 var(--ink-black);
  cursor: pointer;
  transition: transform 0.2s;
}

.open-game-link:hover {
  transform: translateY(-2px);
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

.mobile-top-row {
  display: none;
}

@media (max-width: 1024px) {
  .left-chat-drawer {
    position: relative;
    left: 0;
    top: 0;
    bottom: 0;
    width: 100%;
    height: 180px;
  }
}

@media (max-width: 768px) {
  .mobile-top-row {
    display: flex;
    justify-content: flex-start;
    margin-bottom: -5px;
  }

  .mobile-ready-btn {
    width: auto;
    height: auto;
    padding: 8px 16px;
    border-radius: 999px;
    font-size: 12px;
    background: #ffffff;
    border: 2px solid var(--ink-black);
    box-shadow: 0 4px 0 var(--ink-black);
    color: var(--ink-black);
    font-weight: 900;
  }

  .mobile-ready-btn.is-ready {
    background: linear-gradient(180deg, #4df55d 0%, #16bf27 100%);
    color: #fff;
  }
  .room-shell {
    overflow-y: auto;
    overflow-x: hidden;
    height: auto;
    min-height: 100vh;
  }

  .top-hud {
    flex-direction: column;
    align-items: flex-start;
    padding: 16px;
    gap: 10px;
  }

  .action-hint {
    display: none;
  }

  .main-room-layout {
    flex-direction: column;
    padding: 0 16px;
    gap: 14px;
  }

  .left-chat-drawer {
    position: relative;
    left: 0;
    width: 100%;
    height: 240px;
    margin-top: 0;
  }

  .bottom-bar {
    flex-direction: column;
    padding: 10px 16px 20px;
    gap: 12px;
    align-items: stretch;
  }

  .left-controls {
    flex-direction: row;
    justify-content: space-between;
    width: 100%;
    margin-top: 6px;
  }

  .pill-btn {
    flex: 1;
    height: 46px;
    border-radius: 14px;
  }

  .circle-btn {
    width: auto;
    height: 46px;
    padding: 0 18px;
    border-radius: var(--r-pill);
  }

  .users-dock {
    width: 100%;
    min-height: auto;
    padding: 16px;
    flex-direction: column;
    align-items: stretch;
    gap: 16px;
    background: rgba(255, 252, 245, 0.95);
    border-radius: 24px;
    border: 3.5px solid var(--ink-black);
    box-shadow: 0 8px 0 rgba(18, 18, 18, 0.22);
  }

  .users-list {
    justify-content: flex-start;
    gap: 14px;
  }

  .launch-zone {
    width: 100%;
    margin-top: 6px;
    align-items: stretch;
  }

  .launch-btn {
    width: 100%;
    padding: 14px;
    border-radius: 16px;
    font-size: 15px;
  }

  .launch-sub {
    text-align: center;
  }

  .leave-btn {
    width: 100%;
  }
}
</style>
