<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from "vue";
import type { EventType, Game, Participant, Room, RoomEvent } from "../api/types";
import GameArtwork from "../components/GameArtwork.vue";
import MetroBackground from "../components/MetroBackground.vue";
import PlayerAvatar from "../components/PlayerAvatar.vue";
import { createRandomAvatar, createSeededAvatar, type AvatarConfig } from "../utils/avatar";
import { getGameTheme } from "../utils/gameThemes";

const props = defineProps<{
  roomCode: string;
  playerName: string;
  games: readonly Game[];
}>();

const emit = defineEmits<{
  leave: [];
}>();

const selfPid = "pid-self-01";
const secondPid = "pid-guest-02";

const nowIso = () => new Date().toISOString();

const room = reactive<Room>({
  code: props.roomCode,
  version: 1,
  hostPid: selfPid,
  gameId: props.games[0]?.id ?? null,
  launch: null,
  createdAt: nowIso(),
  seq: 1,
  participants: [
    {
      pid: selfPid,
      name: props.playerName || "ВЫ",
      ready: true,
      status: "connected",
      joinedAt: nowIso(),
    },
    {
      pid: secondPid,
      name: "ГОСТЬ #2",
      ready: false,
      status: "connected",
      joinedAt: new Date(Date.now() + 500).toISOString(),
    },
  ],
});

const avatars = reactive<Record<string, AvatarConfig>>({
  [selfPid]: createSeededAvatar(`${props.roomCode}:${selfPid}`),
  [secondPid]: createSeededAvatar(`${props.roomCode}:${secondPid}`),
});

const activeIndex = ref(0);
const adminMode = ref(false);
const gameSelectionLocked = ref(false);
const resetReadyOnGameChange = ref(true);
const settingsOpen = ref(false);
const recoveryMetric = ref("—");
const guestCounter = ref(3);
const seenActions = reactive(new Set<string>());
const events = ref<RoomEvent[]>([
  {
    seq: 1,
    ts: nowIso(),
    type: "room_created",
    actorPid: selfPid,
    version: 1,
    summary: `Комната #${props.roomCode} создана (v1)`,
  },
]);

const customHint = ref<string | null>(null);
const hintPulseKey = ref(0);
const popUserPid = ref<string | null>(null);
const popCardId = ref<string | null>(null);
const lockedShakeId = ref<string | null>(null);
const wrappingIds = reactive(new Set<string>());
const prevPosMap = new Map<string, number>();

const activeTimers = new Set<number>();
let wheelCooldown = false;

function schedule(fn: () => void, ms: number): number {
  const id = window.setTimeout(() => {
    activeTimers.delete(id);
    fn();
  }, ms);
  activeTimers.add(id);
  return id;
}

const activeGame = computed<Game | undefined>(
  () => props.games[activeIndex.value] ?? props.games[0]
);

const activeTheme = computed(() =>
  getGameTheme(activeGame.value ? activeGame.value.id : "battle-arena")
);

const selfParticipant = computed<Participant | undefined>(() =>
  room.participants.find((p) => p.pid === selfPid)
);

const readyCount = computed(
  () => room.participants.filter((p) => p.status === "connected" && p.ready).length
);

const allReady = computed(
  () =>
    room.participants.length >= 2 &&
    room.participants.every((p) => p.status === "connected" && p.ready)
);

const emptySlotCount = computed(() => Math.max(0, 3 - room.participants.length));

const displayHint = computed(() => {
  if (customHint.value) return customHint.value;
  if (allReady.value) return "Готово к старту: нажмите «Запустить игру»";
  if (adminMode.value) return "Admin Mode: управляйте игроками, блокировкой и тестами сбоев";
  return "Следующее действие: выберите игру и подтвердите готовность";
});

const launchSubText = computed(() => {
  const title = activeGame.value ? activeGame.value.title : "игра";
  if (allReady.value) return `Все готовы! Можно запускать «${title}»`;
  return `Ожидание готовности (${readyCount.value} / ${room.participants.length})`;
});

function setTransientHint(text: string, durationMs = 2800) {
  customHint.value = text;
  hintPulseKey.value += 1;
  schedule(() => {
    if (customHint.value === text) {
      customHint.value = null;
    }
  }, durationMs);
}

function triggerUserPop(pid: string) {
  popUserPid.value = null;
  window.requestAnimationFrame(() => {
    popUserPid.value = pid;
  });
  schedule(() => {
    if (popUserPid.value === pid) popUserPid.value = null;
  }, 460);
}

function pushEvent(
  type: EventType,
  summary: string,
  options: { actorPid?: string; commandId?: string; bumpVersion?: boolean; tone?: "normal" | "admin" | "warn" } = {}
) {
  if (options.bumpVersion) {
    room.version += 1;
  }
  if (options.commandId) {
    seenActions.add(options.commandId);
  }
  room.seq += 1;
  events.value.unshift({
    seq: room.seq,
    ts: nowIso(),
    type,
    actorPid: options.actorPid,
    version: room.version,
    summary,
    tone: options.tone ?? "normal",
  });
  if (events.value.length > 256) {
    events.value.pop();
  }
}

function getCardPos(idx: number): number {
  const total = props.games.length;
  if (total === 0) return 0;
  let diff = (idx - activeIndex.value) % total;
  if (diff > total / 2) diff -= total;
  if (diff < -total / 2) diff += total;
  return diff;
}

function selectGame(newIndex: number) {
  const total = props.games.length;
  if (total === 0) return;

  if (gameSelectionLocked.value && !adminMode.value) {
    const curr = activeGame.value;
    if (curr) {
      lockedShakeId.value = null;
      window.requestAnimationFrame(() => {
        lockedShakeId.value = curr.id;
      });
      schedule(() => {
        if (lockedShakeId.value === curr.id) lockedShakeId.value = null;
      }, 450);
    }
    setTransientHint("🔒 Смена игры разрешена только организатору");
    pushEvent("command_rejected", "Попытка смены игры отклонена (lock организатора)", {
      actorPid: selfPid,
      tone: "warn",
    });
    return;
  }

  props.games.forEach((g, idx) => {
    prevPosMap.set(g.id, getCardPos(idx));
  });

  activeIndex.value = (newIndex + total) % total;
  const chosen = props.games[activeIndex.value];
  if (!chosen) return;

  const wrapThreshold = Math.ceil(total / 2);
  props.games.forEach((g, idx) => {
    const nextPos = getCardPos(idx);
    const prevPos = prevPosMap.get(g.id) ?? nextPos;
    if (total >= 3 && Math.abs(nextPos - prevPos) >= wrapThreshold) {
      wrappingIds.add(g.id);
      schedule(() => {
        wrappingIds.delete(g.id);
      }, 420);
    }
  });

  room.gameId = chosen.id;
  const commandId = `sel:${Date.now()}:${Math.random().toString(36).slice(2, 6)}`;

  if (resetReadyOnGameChange.value) {
    room.participants.forEach((p) => {
      p.ready = false;
    });
    pushEvent("game_changed", `Игра изменена на «${chosen.title}» — готовность сброшена`, {
      actorPid: selfPid,
      commandId,
      bumpVersion: true,
    });
  } else {
    pushEvent("game_changed", `Выбрана игра «${chosen.title}»`, {
      actorPid: selfPid,
      commandId,
      bumpVersion: true,
    });
  }
}

function handleCardClick(idx: number, gameId: string) {
  if (idx !== activeIndex.value) {
    selectGame(idx);
    return;
  }
  popCardId.value = null;
  window.requestAnimationFrame(() => {
    popCardId.value = gameId;
  });
  schedule(() => {
    if (popCardId.value === gameId) popCardId.value = null;
  }, 460);
}

function onStageWheel(e: WheelEvent) {
  if (wheelCooldown) return;
  if (Math.abs(e.deltaY) > 15 || Math.abs(e.deltaX) > 15) {
    wheelCooldown = true;
    const dir = (e.deltaY || e.deltaX) > 0 ? 1 : -1;
    selectGame(activeIndex.value + dir);
    schedule(() => {
      wheelCooldown = false;
    }, 220);
  }
}

function getParticipantVisualStatus(p: Participant): "ready" | "connected" | "offline" {
  if (p.status === "lost") return "offline";
  return p.ready ? "ready" : "connected";
}

function getParticipantStatusLabel(p: Participant): string {
  if (p.status === "lost") return "НЕТ СВЯЗИ";
  return p.ready ? "ГОТОВ" : "В СЕТИ";
}

function getAvatar(pid: string): AvatarConfig {
  const existing = avatars[pid];
  if (existing) return existing;
  const created = createSeededAvatar(`${props.roomCode}:${pid}`);
  avatars[pid] = created;
  return created;
}

function rerollAvatar(p: Participant) {
  avatars[p.pid] = createRandomAvatar(p.pid === selfPid && adminMode.value);
  pushEvent("status_changed", `${p.name}: обновлены аксессуары профиля`, { actorPid: p.pid });
  triggerUserPop(p.pid);
}

function toggleSelfReady() {
  const me = selfParticipant.value;
  if (!me || me.status === "lost") return;
  me.ready = !me.ready;
  pushEvent("ready_changed", `${me.name}: ${me.ready ? "Готов" : "Подключён"}`, {
    actorPid: me.pid,
    commandId: `ready:${me.pid}:${Date.now()}`,
    bumpVersion: true,
  });
  triggerUserPop(me.pid);
}

function cycleParticipantStatus(p: Participant) {
  if (p.status === "lost") {
    p.status = "connected";
    p.ready = false;
  } else if (!p.ready) {
    p.ready = true;
  } else {
    p.status = "lost";
    p.ready = false;
  }
  pushEvent("status_changed", `${p.name}: статус → ${getParticipantStatusLabel(p)}`, {
    actorPid: p.pid,
    commandId: `cycle:${p.pid}:${Date.now()}`,
    bumpVersion: true,
  });
  triggerUserPop(p.pid);
}

function adminToggleReady(p: Participant) {
  if (p.status === "lost") p.status = "connected";
  p.ready = !p.ready;
  pushEvent("ready_changed", `[ADMIN] ${p.name} → ${getParticipantStatusLabel(p)}`, {
    actorPid: p.pid,
    commandId: `admin_ready:${p.pid}:${Date.now()}`,
    bumpVersion: true,
    tone: "admin",
  });
  triggerUserPop(p.pid);
}

function simulateDrop(p: Participant) {
  const t0 = performance.now();
  p.status = "lost";
  p.ready = false;
  pushEvent("status_changed", `${p.name}: соединение потеряно...`, {
    actorPid: p.pid,
    commandId: `drop:${p.pid}:${Date.now()}`,
    bumpVersion: true,
    tone: "warn",
  });
  triggerUserPop(p.pid);

  schedule(() => {
    const stillHere = room.participants.find((item) => item.pid === p.pid);
    if (!stillHere) return;
    stillHere.status = "connected";
    const dt = Math.round(performance.now() - t0);
    recoveryMetric.value = `${dt} мс`;
    pushEvent("status_changed", `${stillHere.name}: восстановлен (v${room.version + 1}) за ${dt} мс`, {
      actorPid: stillHere.pid,
      commandId: `reconn:${stillHere.pid}:${Date.now()}`,
      bumpVersion: true,
    });
    setTransientHint(`Восстановлено за ${dt} мс`);
    triggerUserPop(stillHere.pid);
  }, 1250);
}

function kickParticipant(p: Participant) {
  if (p.pid === selfPid) return;
  const idx = room.participants.findIndex((item) => item.pid === p.pid);
  if (idx === -1) return;
  room.participants.splice(idx, 1);
  pushEvent("participant_left", `[ADMIN] Участник ${p.name} удалён из комнаты`, {
    actorPid: p.pid,
    commandId: `kick:${p.pid}:${Date.now()}`,
    bumpVersion: true,
    tone: "admin",
  });
}

function handleEmptySlotClick() {
  if (!adminMode.value) {
    setTransientHint("Нажмите «ИНВАЙТ» слева или включите Admin Mode, чтобы добавить игрока");
    return;
  }
  if (room.participants.length >= 8) return;
  const num = guestCounter.value++;
  const pid = `pid-guest-${num}`;
  avatars[pid] = createRandomAvatar(false);
  room.participants.push({
    pid,
    name: `ГОСТЬ #${num}`,
    ready: false,
    status: "connected",
    joinedAt: nowIso(),
  });
  pushEvent("participant_joined", `[ADMIN] Добавлен участник ГОСТЬ #${num}`, {
    actorPid: pid,
    commandId: `join:${pid}:${Date.now()}`,
    bumpVersion: true,
    tone: "admin",
  });
  triggerUserPop(pid);
}

function setAdminMode(enabled: boolean) {
  adminMode.value = enabled;
  const selfAv = getAvatar(selfPid);
  avatars[selfPid] = {
    ...selfAv,
    hat: enabled ? "crown" : createSeededAvatar(`${props.roomCode}:${selfPid}`).hat,
  };
  pushEvent(
    "host_changed",
    enabled ? "[ADMIN] Включён режим организатора" : "Возврат в обычный вид игрока",
    { actorPid: selfPid, tone: enabled ? "admin" : "normal" }
  );
  triggerUserPop(selfPid);
}

function toggleGameLock() {
  gameSelectionLocked.value = !gameSelectionLocked.value;
  pushEvent(
    "host_changed",
    gameSelectionLocked.value
      ? "[ADMIN] Смена игры заблокирована для обычных гостей"
      : "[ADMIN] Смена игры снова открыта для всех",
    { actorPid: selfPid, commandId: `lock:${Date.now()}`, bumpVersion: true, tone: "admin" }
  );
}

function readyAll() {
  room.participants.forEach((p) => {
    p.status = "connected";
    p.ready = true;
  });
  pushEvent("ready_changed", "[ADMIN] Все участники переведены в статус «Готов»", {
    actorPid: selfPid,
    commandId: `ready_all:${Date.now()}`,
    bumpVersion: true,
    tone: "admin",
  });
}

function testDuplicateCommand() {
  const fixedCommandId = "cmd:start:demo-42";
  if (seenActions.has(fixedCommandId)) {
    pushEvent(
      "duplicate_ignored",
      `[IDEMPOTENCY] Дубль ${fixedCommandId} проигнорирован — состояние v${room.version} не изменено`,
      { actorPid: selfPid, tone: "warn" }
    );
    setTransientHint(`Дубль ${fixedCommandId} отклонён (0 дублей)`);
  } else {
    pushEvent(
      "launched",
      `[ADMIN] Отправлена команда ${fixedCommandId} (нажмите ещё раз для проверки дубля)`,
      { actorPid: selfPid, commandId: fixedCommandId, bumpVersion: true, tone: "admin" }
    );
    setTransientHint(`Отправлен ${fixedCommandId} — нажмите ещё раз для теста дубля`);
  }
}

function rerollAllAvatars() {
  room.participants.forEach((p) => {
    avatars[p.pid] = createRandomAvatar(p.pid === selfPid && adminMode.value);
  });
  pushEvent("status_changed", "[ADMIN] Обновлены аксессуары всех участников", {
    actorPid: selfPid,
    tone: "admin",
  });
}

function launchGame(force = false) {
  const game = activeGame.value;
  if (!game) return;
  if (!force && !allReady.value) return;

  const launchId = `l-${Math.random().toString(36).slice(2, 6)}`;
  room.launch = { launchId, at: nowIso() };
  pushEvent(
    "launched",
    force
      ? `[ADMIN] ПРИНУДИТЕЛЬНЫЙ ЗАПУСК: «${game.title}» (${launchId})`
      : `ЗАПУСК СЕССИИ: «${game.title}» (${launchId})`,
    {
      actorPid: selfPid,
      commandId: `${force ? "force_" : ""}start:${game.id}:${Date.now()}`,
      bumpVersion: true,
      tone: force ? "admin" : "normal",
    }
  );
  setTransientHint(`Игра «${game.title}» запущена!`);
  window.open(game.launchUrl, "_blank", "noopener,noreferrer");
}

function copyInviteLink() {
  const url = `${window.location.origin}${window.location.pathname}?room=${encodeURIComponent(room.code)}`;
  if (navigator.clipboard) {
    navigator.clipboard.writeText(url).catch(() => {});
  }
  pushEvent("status_changed", "Ссылка-приглашение скопирована в буфер", { actorPid: selfPid });
  setTransientHint("Ссылка скопирована! Откройте её в окне Инкогнито");
}

function quickGuest2Ready() {
  const g2 = room.participants.find((p) => p.pid !== selfPid);
  if (!g2) return;
  g2.status = "connected";
  g2.ready = true;
  pushEvent("ready_changed", `${g2.name} подтвердил готовность`, {
    actorPid: g2.pid,
    commandId: `g2_ready:${Date.now()}`,
    bumpVersion: true,
  });
  triggerUserPop(g2.pid);
}

function quickGuest2Drop() {
  const g2 = room.participants.find((p) => p.pid !== selfPid);
  if (!g2) return;
  simulateDrop(g2);
}

function formatTime(iso: string): string {
  const d = new Date(iso);
  return d.toTimeString().slice(0, 8);
}

function onKeyDown(e: KeyboardEvent) {
  if (e.key === "ArrowLeft") selectGame(activeIndex.value - 1);
  if (e.key === "ArrowRight") selectGame(activeIndex.value + 1);
  if (e.key === "Escape" && settingsOpen.value) settingsOpen.value = false;
}

onMounted(() => {
  window.addEventListener("keydown", onKeyDown);
});

onBeforeUnmount(() => {
  window.removeEventListener("keydown", onKeyDown);
  activeTimers.forEach((id) => window.clearTimeout(id));
  activeTimers.clear();
});
</script>

<template>
  <div
    class="room-shell"
    :class="{ 'admin-mode': adminMode }"
    :style="{ '--game-accent': activeTheme.accent }"
  >
    <MetroBackground :games="games" :active-index="activeIndex" :admin-mode="adminMode" />

    <!-- ВЕРХНИЙ СТАТУС-БАР + КНОПКА ADMIN MODE -->
    <header class="top-hud">
      <div class="hud-left">
        <div class="metro-badge">
          <span class="dot" />
          <span>ROOM #{{ room.code }}</span>
        </div>

        <button
          type="button"
          class="admin-toggle-btn"
          title="Переключить вид организатора (Admin Mode)"
          @click="setAdminMode(!adminMode)"
        >
          <span class="switch-pill" />
          <span>{{ adminMode ? "Admin: ON" : "Admin Mode" }}</span>
        </button>
      </div>

      <div :key="hintPulseKey" class="action-hint anim-hint" aria-live="polite">
        {{ displayHint }}
      </div>
    </header>

    <!-- ЛЕНТА ОРГАНИЗАТОРА (ПОЯВЛЯЕТСЯ В ADMIN MODE) -->
    <aside class="admin-ribbon" aria-label="Панель организатора">
      <span class="admin-tag">Организатор</span>
      <span class="admin-stat">v{{ room.version }} • seen_actions: {{ seenActions.size }}</span>
      <button
        type="button"
        class="admin-cmd-btn"
        :class="{ 'active-lock': gameSelectionLocked }"
        @click="toggleGameLock"
      >
        {{ gameSelectionLocked ? "🔒 Только организатор" : "🔓 Игру меняют все" }}
      </button>
      <button type="button" class="admin-cmd-btn" @click="readyAll">✓ Все готовы</button>
      <button type="button" class="admin-cmd-btn" @click="testDuplicateCommand">
        ♻ Тест дубля commandId
      </button>
      <button type="button" class="admin-cmd-btn" @click="rerollAllAvatars">
        🎲 Новые аксессуары
      </button>
    </aside>

    <!-- 1. ЦЕНТРАЛЬНАЯ КАРУСЕЛЬ ИГР -->
    <main class="stage" @wheel.passive="onStageWheel">
      <button
        type="button"
        class="nav-arrow nav-prev"
        title="Предыдущая игра"
        aria-label="Предыдущая игра"
        @click="selectGame(activeIndex - 1)"
      >
        ◀
      </button>

      <div class="carousel-track">
        <article
          v-for="(game, idx) in games"
          :key="game.id"
          class="game-card"
          :class="{
            'is-wrapping': wrappingIds.has(game.id),
            'anim-pop': popCardId === game.id,
            'locked-shake': lockedShakeId === game.id,
          }"
          :data-pos="getCardPos(idx)"
          :style="{ background: getGameTheme(game.id).cardGradient }"
          @click="handleCardClick(idx, game.id)"
        >
          <div class="card-header">
            <span class="card-genre">{{ game.genres[0] ?? "Игра" }}</span>
            <span class="card-players">2+ ИГРОКА</span>
          </div>

          <div class="card-visual">
            <GameArtwork :game="game" />
          </div>

          <div class="card-footer">
            <div class="card-title">{{ game.title }}</div>
            <div class="card-desc">{{ game.description }}</div>
          </div>
        </article>
      </div>

      <button
        type="button"
        class="nav-arrow nav-next"
        title="Следующая игра"
        aria-label="Следующая игра"
        @click="selectGame(activeIndex + 1)"
      >
        ▶
      </button>
    </main>

    <!-- БАННЕР ЗАПУЩЕННОЙ СЕССИИ НАД ДОКОМ -->
    <div v-if="room.launch && activeGame" class="launched-banner" role="status" aria-live="polite">
      <span>Игра запущена: <strong>«{{ activeGame.title }}»</strong></span>
      <a
        class="open-game-link"
        :href="activeGame.launchUrl"
        target="_blank"
        rel="noopener noreferrer"
      >
        Открыть игру ↗
      </a>
    </div>

    <!-- 2. НИЖНЯЯ ПАНЕЛЬ -->
    <footer class="bottom-bar">
      <div class="left-controls">
        <button
          type="button"
          class="pill-btn"
          title="Скопировать ссылку-приглашение"
          @click="copyInviteLink"
        >
          <span>ИНВАЙТ</span>
          <span class="pill-sub">ССЫЛКА</span>
        </button>

        <button
          type="button"
          class="circle-btn"
          :class="{ 'is-ready': selfParticipant?.ready && selfParticipant?.status === 'connected' }"
          title="Переключить статус готовности"
          @click="toggleSelfReady"
        >
          ГОТОВ
        </button>
      </div>

      <section class="users-dock" aria-live="polite">
        <div class="users-list">
          <div
            v-for="p in room.participants"
            :key="p.pid"
            class="user-frame"
            :class="[
              `status-${getParticipantVisualStatus(p)}`,
              { 'anim-pop': popUserPid === p.pid },
            ]"
            :aria-label="`${p.name}: ${getParticipantStatusLabel(p)}`"
            @click="cycleParticipantStatus(p)"
          >
            <span class="user-status-pill">{{ getParticipantStatusLabel(p) }}</span>

            <button
              type="button"
              class="reroll-avatar-btn"
              title="Случайные аксессуары"
              @click.stop="rerollAvatar(p)"
            >
              🎲
            </button>

            <div class="user-inner">
              <PlayerAvatar :avatar="getAvatar(p.pid)" />
              <span class="user-label">{{ p.pid === selfPid ? "ВЫ" : p.name }}</span>
            </div>

            <div class="admin-user-actions">
              <button
                type="button"
                class="au-btn au-ready"
                title="Переключить готовность"
                @click.stop="adminToggleReady(p)"
              >
                ✓
              </button>
              <button
                type="button"
                class="au-btn au-drop"
                title="Симулировать обрыв и восстановление"
                @click.stop="simulateDrop(p)"
              >
                ⚡
              </button>
              <button
                v-if="p.pid !== selfPid"
                type="button"
                class="au-btn au-kick"
                title="Удалить из комнаты"
                @click.stop="kickParticipant(p)"
              >
                ✕
              </button>
            </div>
          </div>

          <div
            v-for="slot in emptySlotCount"
            :key="`empty-${slot}`"
            class="user-frame status-offline"
            @click="handleEmptySlotClick"
          >
            <div class="user-inner empty-slot">
              <svg
                width="36"
                height="36"
                viewBox="0 0 48 48"
                fill="none"
                stroke="#121212"
                stroke-width="4"
                stroke-linecap="round"
                aria-hidden="true"
              >
                <line x1="24" y1="12" x2="24" y2="36" />
                <line x1="12" y1="24" x2="36" y2="24" />
              </svg>
              <span class="user-label">{{ adminMode ? "+ ДОБАВИТЬ" : "СВОБОДНО" }}</span>
            </div>
          </div>
        </div>

        <div class="launch-zone">
          <div class="launch-actions">
            <button
              type="button"
              class="force-launch-btn"
              title="Принудительный запуск от организатора"
              @click="launchGame(true)"
            >
              ⚡ Форс-старт
            </button>
            <button
              type="button"
              class="launch-btn"
              :disabled="!allReady"
              @click="launchGame(false)"
            >
              Запустить игру
            </button>
          </div>
          <span class="launch-sub">{{ launchSubText }}</span>
        </div>
      </section>

      <!-- СПРАВА СНИЗУ — КНОПКА НАСТРОЕК И ВСПЛЫВАЮЩИЙ ЖУРНАЛ -->
      <div class="settings-anchor">
        <div class="settings-popover" :class="{ open: settingsOpen }">
          <div class="popover-title">
            <span>Настройки &amp; Журнал</span>
            <button type="button" class="mini-btn" @click="settingsOpen = false">✕</button>
          </div>

          <label class="setting-row">
            <span>Режим организатора (Admin Mode)</span>
            <input
              type="checkbox"
              :checked="adminMode"
              @change="setAdminMode(($event.target as HTMLInputElement).checked)"
            />
          </label>

          <label class="setting-row">
            <span>Смена игры сбрасывает «Готов»</span>
            <input v-model="resetReadyOnGameChange" type="checkbox" />
          </label>

          <div class="setting-row">
            <span>Гость #2 (тест статусов):</span>
            <div class="setting-btns">
              <button type="button" class="mini-btn" @click="quickGuest2Ready">Готов</button>
              <button type="button" class="mini-btn" @click="quickGuest2Drop">Обрыв</button>
            </div>
          </div>

          <div class="setting-row">
            <span>Время восстановления:</span>
            <strong>{{ recoveryMetric }}</strong>
          </div>

          <div class="event-log" aria-live="polite">
            <div
              v-for="ev in events"
              :key="ev.seq"
              :class="{
                'log-admin': ev.tone === 'admin',
                'log-warn': ev.tone === 'warn',
              }"
            >
              [#{{ ev.seq }} {{ formatTime(ev.ts) }}] {{ ev.summary }}
            </div>
          </div>

          <button type="button" class="leave-room-btn" @click="emit('leave')">
            Выйти из комнаты
          </button>
        </div>

        <button
          type="button"
          class="settings-btn"
          title="Настройки комнаты и журнал событий"
          aria-label="Настройки комнаты и журнал событий"
          @click="settingsOpen = !settingsOpen"
        >
          <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="#121212"
            stroke-width="2.4"
            stroke-linecap="round"
            stroke-linejoin="round"
            aria-hidden="true"
          >
            <circle cx="12" cy="12" r="3.2" />
            <path
              d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l-.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"
            />
          </svg>
        </button>
      </div>
    </footer>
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

@keyframes popSquash {
  0% { transform: scale(1); }
  30% { transform: scale(1.13, 0.89); }
  60% { transform: scale(0.95, 1.06); }
  82% { transform: scale(1.03, 0.98); }
  100% { transform: scale(1); }
}

@keyframes hintBounce {
  0% { transform: scale(0.92); }
  55% { transform: scale(1.05); }
  100% { transform: scale(1); }
}

@keyframes lockedShake {
  0%, 100% { transform: translateX(0) scale(1); }
  20% { transform: translateX(-14px) rotate(-2deg) scale(1.01); }
  45% { transform: translateX(12px) rotate(2deg) scale(1.01); }
  70% { transform: translateX(-7px) rotate(-1deg) scale(1); }
  85% { transform: translateX(5px) scale(1); }
}

@keyframes floatBadge {
  0%, 100% { transform: translateY(0); }
  50% { transform: translateY(-3px); }
}

.anim-pop { animation: popSquash 0.45s var(--spring-bounce); }
.anim-hint { animation: hintBounce 0.36s var(--spring-bounce); }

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
  color: #ffffff;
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
  transition: background 0.45s ease, box-shadow 0.45s ease;
}

.admin-toggle-btn {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  background: #ffffff;
  color: var(--ink-black);
  border: 3px solid var(--ink-black);
  border-radius: var(--r-pill);
  padding: 7px 14px;
  font-size: 12px;
  font-weight: 900;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  box-shadow: 0 5px 0 var(--ink-black);
  transition: transform 0.28s var(--spring-bounce), box-shadow 0.2s ease, background 0.25s ease, color 0.25s ease;
}

.admin-toggle-btn:hover {
  transform: translateY(-3px) scale(1.05);
  box-shadow: 0 8px 0 var(--ink-black);
}

.admin-toggle-btn:active {
  transform: translateY(3px) scale(0.94);
  box-shadow: 0 2px 0 var(--ink-black);
}

.switch-pill {
  width: 30px;
  height: 16px;
  border-radius: var(--r-pill);
  background: #d3d6dc;
  border: 2px solid var(--ink-black);
  position: relative;
  transition: background 0.25s ease;
}

.switch-pill::after {
  content: "";
  position: absolute;
  top: 1px;
  left: 1px;
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background: var(--ink-black);
  transition: transform 0.35s var(--spring-bounce);
}

.room-shell.admin-mode .admin-toggle-btn {
  background: var(--ink-black);
  color: var(--admin-lime);
  box-shadow: 0 5px 0 var(--admin-accent);
}

.room-shell.admin-mode .switch-pill {
  background: var(--admin-lime);
  border-color: #ffffff;
}

.room-shell.admin-mode .switch-pill::after {
  transform: translateX(13px);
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

.admin-ribbon {
  position: fixed;
  top: 64px;
  left: 50%;
  transform: translateX(-50%) translateY(-20px) scale(0.86);
  opacity: 0;
  pointer-events: none;
  z-index: 45;
  background: #141414;
  color: #ffffff;
  border: 3px solid var(--admin-lime);
  border-radius: 20px;
  padding: 8px 14px;
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  box-shadow: 0 10px 24px rgba(0, 0, 0, 0.32), 0 5px 0 var(--admin-accent);
  transition: transform 0.45s var(--spring-bounce), opacity 0.25s ease;
}

.room-shell.admin-mode .admin-ribbon {
  transform: translateX(-50%) translateY(0) scale(1);
  opacity: 1;
  pointer-events: auto;
}

.admin-tag {
  background: var(--admin-accent);
  color: #ffffff;
  font-size: 11px;
  font-weight: 900;
  letter-spacing: 0.06em;
  padding: 4px 10px;
  border-radius: var(--r-pill);
  text-transform: uppercase;
}

.admin-stat {
  font-family: "Consolas", "Courier New", monospace;
  font-size: 11px;
  color: var(--admin-lime);
  background: rgba(255, 255, 255, 0.08);
  padding: 4px 9px;
  border-radius: 8px;
}

.admin-cmd-btn {
  background: #ffffff;
  color: var(--ink-black);
  border: 2px solid var(--ink-black);
  border-radius: 10px;
  padding: 5px 10px;
  font-size: 11px;
  font-weight: 900;
  box-shadow: 0 3px 0 #555555;
  transition: transform 0.25s var(--spring-bounce), box-shadow 0.15s ease, background 0.2s ease;
}

.admin-cmd-btn:hover {
  background: var(--admin-lime);
  transform: translateY(-2px) scale(1.06);
  box-shadow: 0 5px 0 #555555;
}

.admin-cmd-btn:active {
  transform: translateY(2px) scale(0.92);
  box-shadow: 0 1px 0 #555555;
}

.admin-cmd-btn.active-lock {
  background: #ff2a3c;
  color: #ffffff;
}

.stage {
  position: relative;
  z-index: 10;
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  perspective: 1200px;
}

.carousel-track {
  position: relative;
  width: 100%;
  height: 410px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.game-card {
  position: absolute;
  width: 340px;
  height: 365px;
  border-radius: var(--r-lg);
  cursor: pointer;
  will-change: transform, opacity, filter;
  transition:
    transform 0.62s var(--spring-card),
    opacity 0.4s ease,
    box-shadow 0.45s var(--spring-bounce),
    filter 0.4s ease;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  padding: 22px;
  overflow: hidden;
  border: 4px solid var(--ink-black);
  box-shadow:
    0 18px 34px rgba(0, 0, 0, 0.28),
    inset 0 3px 0 rgba(255, 255, 255, 0.65);
}

.game-card::before {
  content: "";
  position: absolute;
  top: -35%;
  left: -25%;
  width: 150%;
  height: 68%;
  background: linear-gradient(
    180deg,
    rgba(255, 255, 255, 0.6) 0%,
    rgba(255, 255, 255, 0.14) 75%,
    rgba(255, 255, 255, 0) 100%
  );
  transform: rotate(-11deg);
  pointer-events: none;
  z-index: 2;
}

.game-card::after {
  content: "";
  position: absolute;
  right: -38px;
  bottom: -38px;
  width: 170px;
  height: 170px;
  border-radius: 50%;
  border: 18px solid rgba(255, 255, 255, 0.22);
  box-shadow: inset 0 0 0 12px rgba(18, 18, 18, 0.12);
  pointer-events: none;
  z-index: 1;
}

.card-header {
  position: relative;
  z-index: 3;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card-genre {
  background: var(--ink-black);
  color: #ffffff;
  font-size: 11px;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  padding: 5px 11px;
  border-radius: var(--r-pill);
}

.card-players {
  background: rgba(255, 255, 255, 0.92);
  color: var(--ink-black);
  font-size: 12px;
  font-weight: 900;
  padding: 4px 10px;
  border-radius: var(--r-pill);
  border: 2px solid var(--ink-black);
}

.card-visual {
  position: relative;
  z-index: 3;
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 10px 0;
}

.card-footer {
  position: relative;
  z-index: 3;
  background: rgba(255, 255, 255, 0.93);
  border: 2.5px solid var(--ink-black);
  border-radius: 16px;
  padding: 12px 14px;
  box-shadow: 0 4px 0 var(--ink-black);
}

.card-title {
  font-size: 19px;
  font-weight: 900;
  letter-spacing: -0.02em;
  line-height: 1.15;
  margin-bottom: 4px;
}

.card-desc {
  font-size: 12px;
  font-weight: 700;
  color: #333333;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.game-card[data-pos="0"] {
  transform: translateX(0) translateY(0) scale(1) rotate(0deg);
  z-index: 30;
  opacity: 1;
  filter: brightness(1);
  box-shadow:
    0 26px 46px rgba(0, 0, 0, 0.36),
    0 0 0 5px #ffffff,
    inset 0 4px 0 rgba(255, 255, 255, 0.82);
}

.game-card[data-pos="0"]:hover {
  transform: translateX(0) translateY(-10px) scale(1.035) rotate(0deg);
}

.game-card[data-pos="0"]:hover :deep(.game-art-svg),
.game-card[data-pos="0"]:hover :deep(.game-cover-img) {
  transform: scale(1.12) rotate(-6deg);
}

.game-card[data-pos="0"]:active {
  transform: translateX(0) translateY(-2px) scale(0.97);
}

.game-card[data-pos="-1"] {
  transform: translateX(-238px) translateY(4px) scale(0.81) rotate(-2.2deg);
  z-index: 20;
  opacity: 0.97;
  filter: brightness(0.95);
}

.game-card[data-pos="-1"]:hover {
  transform: translateX(-246px) translateY(-8px) scale(0.855) rotate(-3.2deg);
  filter: brightness(1);
}

.game-card[data-pos="1"] {
  transform: translateX(238px) translateY(4px) scale(0.81) rotate(2.2deg);
  z-index: 20;
  opacity: 0.97;
  filter: brightness(0.95);
}

.game-card[data-pos="1"]:hover {
  transform: translateX(246px) translateY(-8px) scale(0.855) rotate(3.2deg);
  filter: brightness(1);
}

.game-card[data-pos="-2"] {
  transform: translateX(-418px) translateY(10px) scale(0.64) rotate(-4deg);
  z-index: 10;
  opacity: 0.88;
  filter: brightness(0.88);
}

.game-card[data-pos="2"] {
  transform: translateX(418px) translateY(10px) scale(0.64) rotate(4deg);
  z-index: 10;
  opacity: 0.88;
  filter: brightness(0.88);
}

.game-card.is-wrapping {
  z-index: 2 !important;
  opacity: 0.55 !important;
}

.game-card.locked-shake {
  animation: lockedShake 0.42s ease;
}

.nav-arrow {
  position: absolute;
  top: 50%;
  transform: translateY(-50%) scale(1);
  z-index: 40;
  width: 52px;
  height: 52px;
  border-radius: 50%;
  background: #ffffff;
  border: 3px solid var(--ink-black);
  box-shadow: 0 6px 0 var(--ink-black);
  font-size: 22px;
  font-weight: 900;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: transform 0.3s var(--spring-bounce), box-shadow 0.2s ease, background 0.2s ease;
}

.nav-arrow:hover {
  background: #fff9d6;
  transform: translateY(calc(-50% - 4px)) scale(1.13);
  box-shadow: 0 9px 0 var(--ink-black);
}

.nav-arrow:active {
  transform: translateY(calc(-50% + 4px)) scale(0.88);
  box-shadow: 0 2px 0 var(--ink-black);
}

.nav-prev { left: max(24px, calc(50% - 575px)); }
.nav-next { right: max(24px, calc(50% - 575px)); }

.launched-banner {
  position: relative;
  z-index: 26;
  align-self: center;
  margin-bottom: 10px;
  background: #141414;
  color: #ffffff;
  border: 3px solid #ffffff;
  border-radius: var(--r-pill);
  padding: 8px 18px;
  display: flex;
  align-items: center;
  gap: 14px;
  font-size: 13px;
  font-weight: 800;
  box-shadow: 0 6px 0 rgba(0, 0, 0, 0.28);
  animation: hintBounce 0.38s var(--spring-bounce);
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
  background: linear-gradient(180deg, #ffffff 0%, #eceef2 100%);
  border: 3px solid var(--ink-black);
  box-shadow: 0 6px 0 var(--ink-black), inset 0 3px 0 #ffffff;
  font-weight: 900;
  font-size: 12px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  line-height: 1.1;
  transition: transform 0.3s var(--spring-bounce), box-shadow 0.2s ease, background 0.2s ease;
}

.pill-sub {
  font-size: 9px;
  opacity: 0.75;
}

.pill-btn:hover {
  background: #fff9cc;
  transform: translateY(-4px) scale(1.07);
  box-shadow: 0 9px 0 var(--ink-black), inset 0 3px 0 #ffffff;
}

.pill-btn:active {
  transform: translateY(4px) scale(0.92);
  box-shadow: 0 2px 0 var(--ink-black);
}

.circle-btn {
  width: 70px;
  height: 70px;
  border-radius: 50%;
  background: linear-gradient(180deg, #ffffff 0%, #e5e8ef 100%);
  border: 3px solid var(--ink-black);
  box-shadow: 0 7px 0 var(--ink-black), inset 0 4px 0 #ffffff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 900;
  font-size: 11px;
  text-transform: uppercase;
  transition: transform 0.32s var(--spring-bounce), box-shadow 0.2s ease, background 0.25s ease;
}

.circle-btn:hover {
  transform: translateY(-5px) scale(1.09);
  box-shadow: 0 11px 0 var(--ink-black), inset 0 4px 0 #ffffff;
}

.circle-btn.is-ready {
  background: linear-gradient(180deg, #4df55d 0%, #16bf27 100%);
  color: #ffffff;
  text-shadow: 0 1px 0 rgba(0, 0, 0, 0.45);
}

.circle-btn:active {
  transform: translateY(4px) scale(0.9);
  box-shadow: 0 2px 0 var(--ink-black);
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
  transition: box-shadow 0.4s ease;
}

.room-shell.admin-mode .users-dock {
  box-shadow:
    0 10px 0 rgba(255, 42, 133, 0.38),
    inset 0 4px 0 rgba(255, 255, 255, 0.95);
}

.users-list {
  display: flex;
  align-items: center;
  gap: 24px;
  flex-wrap: wrap;
}

.user-frame {
  width: 116px;
  height: 116px;
  border-radius: 22px;
  padding: 8px;
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: transform 0.36s var(--spring-bounce), box-shadow 0.25s ease;
  cursor: pointer;
}

.user-frame:hover {
  transform: translateY(-7px) scale(1.07) rotate(-1.5deg);
}

.user-frame:hover :deep(.player-avatar-svg) {
  transform: translateX(-50%) scale(1.09) translateY(-2px);
}

.user-frame:active {
  transform: translateY(2px) scale(0.94);
}

.user-frame.status-ready {
  background: linear-gradient(180deg, #3df24f 0%, var(--ready) 100%);
  border: 2.5px solid var(--ink-black);
  box-shadow:
    0 6px 0 var(--ready-dark),
    0 9px 0 var(--ink-black),
    inset 0 3px 2px rgba(255, 255, 255, 0.75);
}

.user-frame.status-connected {
  background: linear-gradient(180deg, #f9fc49 0%, var(--connected) 100%);
  border: 2.5px solid var(--ink-black);
  box-shadow:
    0 6px 0 var(--connected-dark),
    0 9px 0 var(--ink-black),
    inset 0 3px 2px rgba(255, 255, 255, 0.75);
}

.user-frame.status-offline {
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

.user-inner.empty-slot {
  background: linear-gradient(160deg, #cfd1d8 0%, #a9acb8 100%);
  justify-content: center;
  gap: 4px;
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
  color: #ffffff;
  font-size: 10px;
  font-weight: 800;
  padding: 3px 7px;
  border-radius: var(--r-pill);
  border: 2px solid #ffffff;
  z-index: 6;
  animation: floatBadge 2.6s ease-in-out infinite;
}

.reroll-avatar-btn {
  position: absolute;
  top: -10px;
  left: -8px;
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: #ffe853;
  border: 2px solid var(--ink-black);
  font-size: 12px;
  line-height: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 7;
  box-shadow: 0 2px 0 var(--ink-black);
  transition: transform 0.3s var(--spring-bounce);
}

.reroll-avatar-btn:hover { transform: scale(1.22) rotate(22deg); }
.reroll-avatar-btn:active { transform: scale(0.86) rotate(-18deg); }

.admin-user-actions {
  position: absolute;
  bottom: -16px;
  left: 50%;
  transform: translateX(-50%) scale(0.75);
  opacity: 0;
  pointer-events: none;
  display: flex;
  gap: 4px;
  z-index: 9;
  background: #141414;
  padding: 3px 5px;
  border-radius: var(--r-pill);
  border: 2px solid var(--admin-lime);
  box-shadow: 0 4px 10px rgba(0, 0, 0, 0.3);
  transition: transform 0.35s var(--spring-bounce), opacity 0.2s ease;
}

.room-shell.admin-mode .admin-user-actions {
  transform: translateX(-50%) scale(1);
  opacity: 1;
  pointer-events: auto;
}

.au-btn {
  width: 22px;
  height: 22px;
  border-radius: 50%;
  border: 1.5px solid var(--ink-black);
  background: #ffffff;
  font-size: 11px;
  font-weight: 900;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: transform 0.25s var(--spring-bounce);
}

.au-btn:hover { transform: scale(1.22); }
.au-btn:active { transform: scale(0.85); }
.au-btn.au-ready { background: #4df55d; }
.au-btn.au-drop { background: #ffe853; }
.au-btn.au-kick { background: #ff4757; color: #ffffff; }

.launch-zone {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 6px;
}

.launch-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.launch-btn {
  background: linear-gradient(180deg, var(--game-accent) 0%, #121212 195%);
  color: #ffffff;
  border: 3px solid var(--ink-black);
  border-radius: 20px;
  padding: 14px 24px;
  font-size: 15px;
  font-weight: 900;
  letter-spacing: 0.03em;
  text-transform: uppercase;
  text-shadow: 0 1.5px 0 rgba(0, 0, 0, 0.55);
  box-shadow: 0 6px 0 var(--ink-black), inset 0 3px 0 rgba(255, 255, 255, 0.5);
  transition: transform 0.3s var(--spring-bounce), box-shadow 0.2s ease, opacity 0.2s ease, background 0.4s ease;
}

.launch-btn:not(:disabled):hover {
  transform: translateY(-4px) scale(1.06);
  box-shadow: 0 10px 0 var(--ink-black), inset 0 3px 0 rgba(255, 255, 255, 0.55);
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

.force-launch-btn {
  display: none;
  background: linear-gradient(180deg, #ff2a85 0%, #c90057 100%);
  color: #ffffff;
  border: 3px solid var(--ink-black);
  border-radius: 18px;
  padding: 14px;
  font-size: 12px;
  font-weight: 900;
  text-transform: uppercase;
  box-shadow: 0 6px 0 var(--ink-black);
  transition: transform 0.3s var(--spring-bounce), box-shadow 0.2s ease;
}

.room-shell.admin-mode .force-launch-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.force-launch-btn:hover {
  transform: translateY(-4px) scale(1.07);
  box-shadow: 0 10px 0 var(--ink-black);
}

.force-launch-btn:active {
  transform: translateY(3px) scale(0.92);
  box-shadow: 0 2px 0 var(--ink-black);
}

.launch-sub {
  font-size: 11px;
  font-weight: 800;
  color: #333333;
}

.settings-anchor {
  position: relative;
  flex-shrink: 0;
}

.settings-btn {
  width: 72px;
  height: 72px;
  border-radius: 24px;
  background: linear-gradient(180deg, #ffffff 0%, #e1e5ed 100%);
  border: 3.5px solid var(--ink-black);
  box-shadow: 0 7px 0 var(--ink-black), inset 0 4px 0 #ffffff;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: transform 0.32s var(--spring-bounce), box-shadow 0.2s ease;
}

.settings-btn:hover {
  transform: translateY(-5px) scale(1.09);
  box-shadow: 0 11px 0 var(--ink-black), inset 0 4px 0 #ffffff;
}

.settings-btn:hover svg {
  transform: rotate(65deg);
}

.settings-btn svg {
  width: 36px;
  height: 36px;
  transition: transform 0.45s var(--spring-bounce);
}

.settings-btn:active {
  transform: translateY(4px) scale(0.9);
  box-shadow: 0 2px 0 var(--ink-black);
}

.settings-popover {
  position: absolute;
  right: 0;
  bottom: 88px;
  width: 380px;
  background: #fffdf7;
  border: 3.5px solid var(--ink-black);
  border-radius: 24px;
  padding: 18px;
  box-shadow: 0 14px 0 rgba(18, 18, 18, 0.25);
  display: flex;
  flex-direction: column;
  gap: 11px;
  z-index: 60;
  transform-origin: bottom right;
  transform: scale(0.75) translateY(20px);
  opacity: 0;
  pointer-events: none;
  transition: transform 0.4s var(--spring-bounce), opacity 0.22s ease;
}

.settings-popover.open {
  transform: scale(1) translateY(0);
  opacity: 1;
  pointer-events: auto;
}

.popover-title {
  font-size: 15px;
  font-weight: 900;
  text-transform: uppercase;
  display: flex;
  justify-content: space-between;
  align-items: center;
  border-bottom: 2px solid var(--ink-black);
  padding-bottom: 8px;
}

.setting-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 12px;
  font-weight: 800;
  gap: 8px;
}

.setting-btns {
  display: flex;
  gap: 4px;
}

.mini-btn {
  background: #ffe853;
  border: 2px solid var(--ink-black);
  border-radius: 10px;
  padding: 5px 10px;
  font-size: 11px;
  font-weight: 900;
  box-shadow: 0 3px 0 var(--ink-black);
  transition: transform 0.25s var(--spring-bounce), box-shadow 0.15s ease;
}

.mini-btn:hover {
  transform: translateY(-2px) scale(1.07);
  box-shadow: 0 5px 0 var(--ink-black);
}

.mini-btn:active {
  transform: translateY(2px) scale(0.92);
  box-shadow: 0 1px 0 var(--ink-black);
}

.event-log {
  background: #141414;
  color: #7dff8a;
  font-family: "Consolas", "Courier New", monospace;
  font-size: 11px;
  border-radius: 12px;
  padding: 10px;
  height: 135px;
  overflow-y: auto;
  line-height: 1.45;
}

.event-log div { margin-bottom: 3px; }
.event-log .log-admin { color: #ff7ac6; }
.event-log .log-warn { color: #ffe853; }

.leave-room-btn {
  background: #ffffff;
  color: #d90429;
  border: 2.5px solid var(--ink-black);
  border-radius: 12px;
  padding: 8px 12px;
  font-size: 12px;
  font-weight: 900;
  text-transform: uppercase;
  box-shadow: 0 3px 0 var(--ink-black);
  transition: transform 0.25s var(--spring-bounce), box-shadow 0.15s ease;
}

.leave-room-btn:hover {
  background: #ffe5e8;
  transform: translateY(-2px);
  box-shadow: 0 5px 0 var(--ink-black);
}

@media (max-width: 960px) {
  .game-card { width: 260px; height: 290px; }
  .game-card[data-pos="-1"] { transform: translateX(-165px) scale(0.8) rotate(-2deg); }
  .game-card[data-pos="1"] { transform: translateX(165px) scale(0.8) rotate(2deg); }
  .bottom-bar { padding: 0 16px 16px; }
  .users-dock { padding: 12px 16px; }
  .user-frame { width: 92px; height: 92px; }
}
</style>
