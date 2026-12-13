<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import type { Participant, Snapshot } from "../api/types";
import { useRoom } from "../composables/useRoom";
import { useAuth } from "../composables/useAuth";
import { useGameTimer } from "../composables/useGameTimer";
import GameDeck from "../components/GameDeck.vue";
import PlayerCard from "../components/PlayerCard.vue";
import ConnectionBanner from "../components/ConnectionBanner.vue";
import LogPanel from "../components/LogPanel.vue";
import ChatPanel from "../components/ChatPanel.vue";
import InviteModal from "../components/InviteModal.vue";
import AddGameModal from "../components/AddGameModal.vue";
import GameIframeModal from "../components/GameIframeModal.vue";
import ThemeToggle from "../components/ThemeToggle.vue";
import GAlert from "../components/gravity/GAlert.vue";
import GBox from "../components/gravity/GBox.vue";
import GCard from "../components/gravity/GCard.vue";
import GDivider from "../components/gravity/GDivider.vue";
import GFlex from "../components/gravity/GFlex.vue";
import GUser from "../components/gravity/GUser.vue";
import GButton from "../components/gravity/GButton.vue";
import GDrawer from "../components/gravity/GDrawer.vue";
import GIcon from "../components/gravity/GIcon.vue";
import GLabel from "../components/gravity/GLabel.vue";
import GModal from "../components/gravity/GModal.vue";
import GText from "../components/gravity/GText.vue";

const props = defineProps<{
  initial: Snapshot;
}>();

const emit = defineEmits<{
  leave: [message?: string];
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
  kicked,
  log,
  chatMessages,
  autoGameUrl,
  toggleReady,
  selectGame,
  vote,
  voteCounts,
  myVote,
  launch,
  sendChat,
  setInGame,
  kickParticipant,
  transferHost,
  addGame,
  leave,
} = useRoom(props.initial);

const isSelfInGame = computed(() => self.value?.inGame ?? false);
const overlayPaused = ref(false);
const timerActive = computed(() => isSelfInGame.value && !overlayPaused.value);
const roomCodeRef = computed(() => room.value.code);
const serverGameTimeRef = computed(() => self.value?.gameTime ?? 0);

const { formattedTime } = useGameTimer(
  roomCodeRef,
  timerActive,
  connection,
  serverGameTimeRef
);

const logOpen = ref(false);
const chatOpen = ref(false);
const inviteModalOpen = ref(false);
const addGameModalOpen = ref(false);
const { currentUser, authEnabled, checkAuth } = useAuth();

onMounted(() => {
  void checkAuth();
});

const loginUrl = computed(() => {
  const returnTo = window.location.pathname + window.location.search;
  return `/api/auth/yandex?returnTo=${encodeURIComponent(returnTo)}`;
});

const accountInitials = computed(() => {
  const displayName = currentUser.value?.displayName ?? "";
  const parts = displayName.split(/\s+/).filter(Boolean).slice(0, 2);
  const initials = parts.map((part) => part[0]?.toUpperCase() ?? "").join("");
  return initials || "Я";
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

watch(kicked, (removed) => {
  if (removed) emit("leave", "Вас удалили из комнаты");
});

watch(isSelfInGame, (active) => {
  if (!active) overlayPaused.value = false;
});

const gamesCountLabel = computed(() => {
  const count = games.value.length;
  const mod10 = count % 10;
  const mod100 = count % 100;
  let word = "игр";
  if (mod10 === 1 && mod100 !== 11) {
    word = "игра";
  } else if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) {
    word = "игры";
  }
  return `В каталоге ${count} ${word}`;
});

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
  const online = room.value.participants.filter((p) => p.status === "connected");
  if (!room.value.gameId) return isHost.value ? "Выберите игру" : "Хост выбирает игру";
  if (room.value.launch) return "Игра запущена";
  if (!allReady.value) {
    const waiting = online.find((p) => !p.ready);
    return waiting ? `Ждём ${waiting.name}` : "Не все готовы";
  }
  if (online.length < room.value.participants.length) {
    return "Можно запустить без игрока без связи";
  }
  return isHost.value ? "Все готовы — запускайте" : "Ждём запуска от хоста";
});

const emptySlots = computed(() =>
  Math.max(0, room.value.maxParticipants - room.value.participants.length)
);

// Одна кнопка «Свободно» вместо стены одинаковых слотов.
const hasEmptySlots = computed(() => emptySlots.value > 0);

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

async function onVote(gameId: string) {
  if (isHost.value) return;
  await vote(gameId);
  showToast("Голос учтён — хост увидит выбор");
}

async function onLaunch() {
  if (launching.value) return;
  if (room.value.launch || autoGameUrl.value) {
    overlayPaused.value = false;
    await setInGame(true);
    return;
  }
  if (!isHost.value || !canLaunch.value) return;

  launching.value = true;
  try {
    const url = await launch();
    if (url) {
      overlayPaused.value = false;
      await setInGame(true);
    }
  } finally {
    launching.value = false;
  }
}

async function togglePauseGame() {
  if (!isSelfInGame.value) {
    // Оверлей уже закрыт: «Продолжить» возвращает в игру. Таймер тикает
    // только при inGame, поэтому одного overlayPaused здесь недостаточно.
    overlayPaused.value = false;
    await setInGame(true);
    return;
  }
  // Пауза — только локальный таймер: серверный inGame остаётся true,
  // иначе оверлей размонтируется и iframe закрывается.
  overlayPaused.value = !overlayPaused.value;
  showToast(overlayPaused.value ? "Таймер поставлен на паузу" : "Игра возобновлена!");
}

async function handleExitGame() {
  overlayPaused.value = false;
  await setInGame(false);
}

const moderationTarget = ref<Participant | null>(null);

function openModeration(player: Participant) {
  moderationTarget.value = player;
}

async function handleKick() {
  const target = moderationTarget.value;
  if (!target) return;
  moderationTarget.value = null;
  await kickParticipant(target.pid);
  showToast(`${target.name}: удалён из комнаты`);
}

async function handleTransferHost() {
  const target = moderationTarget.value;
  if (!target) return;
  moderationTarget.value = null;
  await transferHost(target.pid);
  showToast(`Хост: ${target.name}`);
}

function handleInvited(user: string) {
  showToast(`Приглашение отправлено ${user}`);
}

async function handleAddGame(urlOrAppId: string, title?: string) {
  const added = await addGame(urlOrAppId, title);
  if (added) {
    showToast("Игра добавлена в каталог!");
  }
}

async function onLeave() {
  await leave();
  emit("leave");
}

function onChatOpenChange(open: boolean) {
  chatOpen.value = open;
}

onBeforeUnmount(() => {
  window.clearTimeout(toastTimer);
});
</script>

<template>
  <div class="room-shell">
    <header class="topbar">
      <GFlex
        alignItems="center"
        gap="spacing-3"
        :paddingInline="{ xs: 'spacing-4', m: 'spacing-6' }"
        paddingBlock="spacing-2"
        wrap="wrap"
        style="width: 100%; max-width: var(--app-content-width); min-height: var(--app-header-height); margin-inline: auto;"
      >
        <GFlex alignItems="center" gap="spacing-2" style="min-width: 0;">
          <GFlex alignItems="center" gap="spacing-1" style="flex-shrink: 0;">
            <span class="brand-mark" aria-hidden="true">Я</span>
            <GText variant="subheader-2">Игры</GText>
            <GText variant="body-1" color="secondary">Комнаты</GText>
          </GFlex>

          <span class="room-code" data-testid="room-code">
            <span class="room-prefix">ROOM #</span>{{ room.code }}
          </span>

          <span class="topbar-copy">
            <GButton
              view="flat"
              size="l"
              data-testid="invite-top"
              @click="copyInvite"
            >
              <GIcon name="copy" :size="16" class="has-label" />
              <span class="btn-label">Скопировать ссылку</span>
            </GButton>
          </span>
        </GFlex>

        <span class="topbar-hint" aria-live="polite">
          <GText variant="body-1" color="secondary">{{ hint }}</GText>
        </span>

        <GFlex alignItems="center" gap="spacing-2" style="flex-shrink: 0;">
          <ThemeToggle />

          <GButton
            view="flat"
            size="l"
            :selected="chatOpen"
            @click="chatOpen = !chatOpen"
          >
            <GIcon name="comments" :size="16" class="has-label" />
            <span class="btn-label">Чат</span>
          </GButton>

          <GButton
            v-if="authEnabled && !currentUser"
            view="flat"
            size="l"
            :href="loginUrl"
          >
            <GIcon name="person" :size="16" class="has-label" />
            <span class="btn-label">Войти</span>
          </GButton>

          <span v-else-if="currentUser" class="account-user">
            <GUser
              :avatar="{ imgUrl: currentUser.avatarUrl, text: accountInitials }"
              :name="currentUser.displayName"
              size="xs"
            />
          </span>

          <GButton view="flat" size="l" data-testid="log-btn" @click="logOpen = true">
            <GIcon name="bars" :size="16" class="has-label" />
            <span class="btn-label">Журнал</span>
          </GButton>
        </GFlex>
      </GFlex>
    </header>

    <ConnectionBanner :state="connection" :recovery-ms="recoveryMs" />

    <GFlex
      as="main"
      direction="column"
      gap="spacing-4"
      :paddingInline="{ xs: 'spacing-4', m: 'spacing-6' }"
      :paddingBlock="{ xs: 'spacing-4', m: 'spacing-6' }"
      style="flex: 1; width: 100%; max-width: var(--app-content-width); margin-inline: auto; min-height: 0;"
    >
      <h1 class="sr-only">Игровая комната {{ room.code }}</h1>

      <GFlex alignItems="center" justifyContent="space-between" gap="spacing-3" wrap="wrap">
        <GFlex alignItems="baseline" gap="spacing-2" style="min-width: 0;">
          <GText as="h2" variant="header-1">Игры</GText>
          <GText variant="body-1" color="secondary">{{ gamesCountLabel }}</GText>
        </GFlex>

        <GButton view="outlined" size="l" @click="addGameModalOpen = true">
          <GIcon name="plus" :size="16" class="has-label" />
          Добавить игру
        </GButton>
      </GFlex>

      <GameDeck
        :games="games"
        :active-id="room.gameId"
        :can-select="isHost && !busy"
        :votes="voteCounts"
        :my-vote="myVote"
        :can-vote="!isHost"
        @select="onSelect"
        @vote="onVote"
      />
    </GFlex>

    <GCard
      v-if="room.launch && activeGame"
      view="outlined"
      size="m"
      data-testid="launched-banner"
      role="status"
      aria-live="polite"
      style="width: min(var(--app-content-width), 100%); margin: 0 auto var(--g-spacing-3); --g-card-background-color: var(--app-surface); --g-card-border-color: var(--app-border); --g-card-border-radius: var(--g-border-radius-l);"
    >
      <GFlex
        alignItems="center"
        wrap="wrap"
        gap="spacing-2"
        paddingBlock="spacing-2"
        paddingInline="spacing-4"
      >
        <GLabel theme="success" size="m">Игра запущена</GLabel>
        <GText variant="subheader-2">«{{ activeGame.title }}»</GText>
        <GText variant="code-inline-2" color="secondary" data-testid="launched-timer">
          {{ formattedTime() }}
        </GText>
        <GFlex alignItems="center" gap="spacing-2" style="margin-inline-start: auto;">
          <GButton view="outlined" size="l" @click="togglePauseGame">
            {{ isSelfInGame ? "Пауза" : "Продолжить" }}
          </GButton>
          <GButton view="action" size="l" @click="onLaunch">Открыть оверлей</GButton>
        </GFlex>
      </GFlex>
    </GCard>

    <footer class="dock">
      <GFlex
        direction="column"
        gap="spacing-3"
        :paddingInline="{ xs: 'spacing-4', m: 'spacing-6' }"
        paddingBlock="spacing-3"
        style="width: 100%; max-width: var(--app-content-width); margin-inline: auto;"
      >
        <GFlex
          :direction="{ xs: 'column', m: 'row' }"
          alignItems="flex-start"
          justifyContent="space-between"
          :gap="{ xs: 'spacing-2', m: 'spacing-4' }"
          wrap="wrap"
        >
          <GFlex
            as="section"
            direction="column"
            gap="spacing-2"
            aria-live="polite"
            style="flex: 1 1 auto; min-width: 0;"
          >
            <GFlex alignItems="baseline" gap="spacing-2">
              <GText as="h2" variant="subheader-2">Участники</GText>
              <GText variant="body-1" color="secondary">
                {{ room.participants.length }} из {{ room.maxParticipants }}
              </GText>
            </GFlex>

            <GFlex alignItems="center" gap="spacing-3" wrap="wrap">
              <PlayerCard
                v-for="p in room.participants"
                :key="p.pid"
                :participant="p"
                :room-code="room.code"
                :is-self="p.pid === you.pid"
                :is-host="p.pid === room.hostPid"
                :can-moderate="isHost && p.pid !== you.pid"
                @moderate="openModeration(p)"
              />

              <span
                v-if="hasEmptySlots"
                :key="room.participants.length"
                class="empty-slot"
              >
                <GButton
                  view="outlined"
                  size="l"
                  aria-label="Пригласить игрока"
                  :title="`Свободных мест: ${emptySlots}`"
                  @click="copyInvite"
                >
                  <GIcon name="plus" :size="16" class="has-label" />
                  Свободно
                </GButton>
              </span>
            </GFlex>
          </GFlex>

          <GBox
            :textAlign="{ xs: 'start', m: 'end' }"
            :paddingBlockStart="{ xs: '0', m: 'spacing-1' }"
            style="flex-shrink: 0;"
          >
            <GText variant="body-1" color="secondary">{{ launchReason }}</GText>
          </GBox>
        </GFlex>

        <GDivider />

        <GFlex alignItems="center" gap="spacing-2" wrap="wrap">
          <GFlex
            alignItems="center"
            gap="spacing-2"
            wrap="wrap"
            :width="{ xs: '100%', m: 'auto' }"
          >
            <GButton view="outlined" size="l" data-testid="invite-btn" @click="copyInvite">
              Инвайт
            </GButton>

            <GButton
              view="outlined"
              size="l"
              data-testid="invite-user-btn"
              @click="inviteModalOpen = true"
            >
              Пригласить
            </GButton>

            <GButton
              :view="self?.ready && self?.status === 'connected' ? 'outlined-success' : 'outlined'"
              size="l"
              data-testid="ready-btn"
              :disabled="busy || self?.status !== 'connected'"
              :title="`Статус: ${selfStatus}`"
              @click="toggleReady"
            >
              {{ self?.ready ? "Готов" : "Готов?" }}
            </GButton>
          </GFlex>

          <GFlex
            alignItems="center"
            gap="spacing-2"
            :marginInlineStart="{ xs: '0', m: 'auto' }"
            :width="{ xs: '100%', m: 'auto' }"
          >
            <GBox
              :width="{ xs: 'auto', m: 200 }"
              :flexGrow="{ xs: 1, m: 0 }"
              style="min-width: 0;"
            >
              <GButton
                view="action"
                size="l"
                width="max"
                data-testid="launch-btn"
                :disabled="!room.launch && (!canLaunch || launching)"
                :loading="launching"
                :title="launchReason"
                @click="onLaunch"
              >
                {{
                  room.launch
                    ? isSelfInGame
                      ? "В игру"
                      : "Открыть игру"
                    : "Запустить игру"
                }}
              </GButton>
            </GBox>

            <GButton view="flat-danger" size="l" @click="onLeave">Выйти</GButton>
          </GFlex>
        </GFlex>
      </GFlex>
    </footer>

    <GDrawer
      :open="chatOpen"
      placement="right"
      :size="360"
      content-overflow="auto"
      :onOpenChange="onChatOpenChange"
      aria-label="Чат лобби"
    >
      <ChatPanel :messages="chatMessages" :current-pid="you.pid" @send="sendChat" />
    </GDrawer>

    <GameIframeModal
      v-if="isSelfInGame && room.launch && (autoGameUrl || activeGame?.launchUrl)"
      :game-url="autoGameUrl || activeGame?.launchUrl || ''"
      :game-title="activeGame?.title"
      :formatted-time="formattedTime()"
      :is-paused="overlayPaused"
      :embeddable="activeGame?.embeddable !== false"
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

    <GModal
      :open="!!moderationTarget"
      caption="Модерация участника"
      max-width="s"
      @close="moderationTarget = null"
    >
      <GFlex direction="column" gap="spacing-3">
        <GText variant="body-2" color="secondary">
          {{ moderationTarget?.name }}
        </GText>
        <GButton
          view="action"
          size="l"
          width="max"
          data-testid="moderate-transfer"
          :disabled="moderationTarget?.status !== 'connected'"
          @click="handleTransferHost"
        >
          Передать хост
        </GButton>
        <GButton
          view="outlined-danger"
          size="l"
          width="max"
          data-testid="moderate-kick"
          @click="handleKick"
        >
          Кикнуть из комнаты
        </GButton>
      </GFlex>
    </GModal>

    <div v-if="error" class="room-error" role="alert">
      <GAlert theme="danger" view="filled" corners="rounded" :message="error" />
    </div>

    <div v-if="toast" class="room-toast" role="status">
      <GAlert theme="info" view="filled" corners="rounded" :message="toast" />
    </div>

    <LogPanel :open="logOpen" :entries="log" @close="logOpen = false" />
  </div>
</template>

<style scoped>
.room-shell {
  position: relative;
  width: 100%;
  min-height: 100dvh;
  display: flex;
  flex-direction: column;
  background: var(--app-surface-muted);
}

.topbar {
  position: sticky;
  top: 0;
  z-index: 40;
  border-block-end: 1px solid var(--app-border);
  background: var(--app-surface);
}

.brand-mark {
  width: 28px;
  height: 28px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--brand-yandex-red);
  font-family: var(--g-font-family-sans);
  font-size: 28px;
  font-weight: 700;
  line-height: 1;
  letter-spacing: -0.06em;
  flex-shrink: 0;
  user-select: none;
}

.room-code {
  font-family: var(--g-font-family-monospace);
  font-size: var(--g-text-code-inline-1-font-size);
  line-height: var(--g-text-code-inline-1-line-height);
  color: var(--app-text-secondary);
  background: var(--g-color-base-generic-ultralight);
  border: 1px solid var(--app-border);
  border-radius: var(--g-border-radius-s);
  padding: var(--g-spacing-1) var(--g-spacing-2);
  white-space: nowrap;
  flex-shrink: 0;
}

.room-prefix {
  display: inline;
}

.account-user {
  display: inline-block;
  max-width: 160px;
  min-width: 0;
  overflow: hidden;
  vertical-align: middle;
}

.topbar-copy {
  display: inline-flex;
}

/*
 * Док всегда идёт после контента, а не липнет к нижней кромке окна:
 * на низких экранах sticky-футер перекрывал каталог и баннер запуска.
 * На высоких окнах он и так оказывается внизу благодаря flex: 1 у main.
 */
.dock {
  position: relative;
  z-index: 30;
  border-block-start: 1px solid var(--app-border);
  background: var(--app-surface);
}

.empty-slot {
  animation: empty-slot-in 220ms cubic-bezier(0.2, 0.7, 0.3, 1) both;
}

@keyframes empty-slot-in {
  from {
    opacity: 0;
    transform: translateY(6px) scale(0.94);
  }

  to {
    opacity: 1;
    transform: none;
  }
}

.topbar-hint {
  flex: 1;
  min-width: 0;
  display: flex;
  justify-content: center;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.room-error,
.room-toast {
  position: fixed;
  z-index: 90;
  width: min(440px, calc(100% - var(--g-spacing-8)));
}

.room-error {
  top: calc(var(--app-header-height) + var(--app-banner-offset));
  left: 50%;
  transform: translateX(-50%);
}

.room-toast {
  inset-inline-end: var(--g-spacing-4);
  bottom: var(--g-spacing-4);
}

@media (max-width: 1100px) {
  .btn-label {
    position: absolute;
    width: 1px;
    height: 1px;
    padding: 0;
    margin: -1px;
    overflow: hidden;
    clip: rect(0, 0, 0, 0);
    white-space: nowrap;
    border: 0;
  }

  :global(.topbar .g-icon.has-label) {
    margin-inline-end: 0;
  }
}

@media (max-width: 900px) {
  .topbar-hint {
    display: none;
  }
}

@media (max-width: 640px) {
  .account-user :deep(.g-user__info) {
    display: none;
  }

  .topbar-copy {
    display: none;
  }

  .room-prefix {
    display: none;
  }

  .room-toast {
    inset-inline: var(--g-spacing-4);
    width: auto;
  }
}
</style>
