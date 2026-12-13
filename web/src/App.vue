<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from "vue";
import HomeScreen from "./screens/HomeScreen.vue";
import RoomScreen from "./screens/RoomScreen.vue";
import InviteNotificationModal from "./components/InviteNotificationModal.vue";
import GThemeProvider from "./components/gravity/GThemeProvider.vue";
import GAlert from "./components/gravity/GAlert.vue";
import { api, ApiError } from "./api/client";
import type { Snapshot } from "./api/types";
import { useAuth } from "./composables/useAuth";
import { useTheme } from "./composables/useTheme";

const { theme } = useTheme();

const STORAGE_NAME = "lastName";
const STORAGE_CODE = "lastRoomCode";

function readRoomFromUrl(): string {
  const params = new URLSearchParams(window.location.search);
  return (params.get("room") ?? "").replace(/[^A-Za-z0-9]/g, "").toUpperCase();
}

const { currentUser, checkAuth, logout } = useAuth();
const playerName = ref(window.localStorage.getItem(STORAGE_NAME) ?? "");
const urlCode = readRoomFromUrl();

const snapshot = ref<Snapshot | null>(null);
const joinCode = ref(urlCode || window.localStorage.getItem(STORAGE_CODE) || "");
const error = ref<string | null>(null);
const loading = ref(false);
const authError = ref<string | null>(readAuthError());

function readAuthError(): string | null {
  const params = new URLSearchParams(window.location.search);
  const value = params.get("auth");
  if (!value) return null;

  params.delete("auth");
  const url = new URL(window.location.href);
  url.search = params.toString();
  window.history.replaceState({}, "", url.toString());

  if (value === "denied") return "Вход через Яндекс ID отменён";
  return "Не удалось войти через Яндекс ID. Попробуйте ещё раз.";
}

const activeInvite = ref<{ id: string; fromName: string; roomCode: string } | null>(null);
let userEventSource: EventSource | null = null;

function remember(name: string, code: string) {
  playerName.value = name;
  window.localStorage.setItem(STORAGE_NAME, name);
  window.localStorage.setItem(STORAGE_CODE, code);
}

function pushRoomUrl(code: string) {
  const url = new URL(window.location.href);
  url.searchParams.set("room", code);
  window.history.pushState({}, "", url.toString());
}

function clearRoomUrl() {
  const url = new URL(window.location.href);
  url.searchParams.delete("room");
  window.history.pushState({}, "", url.toString());
}

function messageOf(err: unknown): string {
  if (err instanceof ApiError) {
    if (err.code === "room_not_found") return "Комнаты нет. Возможно, сервер перезапускали.";
    if (err.code === "room_full") return "В комнате уже нет свободных мест.";
    return err.message;
  }
  return "Сервер недоступен. Проверьте соединение.";
}

async function createRoom(name: string, isPersistent = false) {
  loading.value = true;
  error.value = null;
  try {
    const snap = await api.createRoom(name, isPersistent);
    snapshot.value = snap;
    remember(name, snap.room.code);
    pushRoomUrl(snap.room.code);
  } catch (err) {
    error.value = messageOf(err);
  } finally {
    loading.value = false;
  }
}

async function joinRoom(code: string, name: string) {
  loading.value = true;
  error.value = null;
  try {
    const snap = await api.joinRoom(code, name);
    snapshot.value = snap;
    remember(name, snap.room.code);
    pushRoomUrl(snap.room.code);
  } catch (err) {
    error.value = messageOf(err);
  } finally {
    loading.value = false;
  }
}

async function autoJoin() {
  const lastCode = window.localStorage.getItem(STORAGE_CODE) ?? "";
  if (!urlCode || !playerName.value || urlCode !== lastCode) return;
  loading.value = true;
  try {
    const snap = await api.joinRoom(urlCode, playerName.value);
    snapshot.value = snap;
    joinCode.value = snap.room.code;
  } catch (err) {
    error.value = messageOf(err);
  } finally {
    loading.value = false;
  }
}

function leaveRoom(message?: string) {
  snapshot.value = null;
  clearRoomUrl();
  joinCode.value = "";
  error.value = message ?? null;
}

function setupUserEvents() {
  if (userEventSource) {
    userEventSource.close();
    userEventSource = null;
  }
  if (!currentUser.value) return;

  const es = new EventSource("/api/user/events", { withCredentials: true });
  userEventSource = es;

  es.addEventListener("user_invited", (event) => {
    try {
      const data = JSON.parse((event as MessageEvent<string>).data);
      if (data && data.roomCode) {
        activeInvite.value = {
          id: data.inviteId ?? "",
          fromName: data.fromName || "Друг",
          roomCode: data.roomCode,
        };
      }
    } catch {
      // Ignore parse error
    }
  });

  // Также проверяем нераспределенные инвайты из БД
  api.getPendingInvites().then((res) => {
    if (res?.invites && res.invites.length > 0) {
      const first = res.invites[0];
      if (first) {
        activeInvite.value = {
          id: first.inviteId,
          fromName: first.fromName || "Друг",
          roomCode: first.roomCode,
        };
      }
    }
  }).catch(() => {});
}

watch(currentUser, () => {
  setupUserEvents();
});

function handleAcceptInvite(targetRoomCode: string) {
  const invite = activeInvite.value;
  activeInvite.value = null;
  if (invite?.id) {
    void api.dismissInvite(invite.id).catch(() => {});
  }
  const nameToUse = currentUser.value?.displayName || playerName.value || "Игрок";
  void joinRoom(targetRoomCode, nameToUse);
}

function handleRejectInvite() {
  const invite = activeInvite.value;
  activeInvite.value = null;
  if (invite?.id) {
    void api.dismissInvite(invite.id).catch(() => {});
  }
}

function onPopState() {
  const code = readRoomFromUrl();
  if (!code) {
    snapshot.value = null;
    return;
  }
  if (snapshot.value?.room.code === code) return;
  snapshot.value = null;
  joinCode.value = code;
}

onMounted(() => {
  window.addEventListener("popstate", onPopState);
  void checkAuth().then(() => {
    if (currentUser.value?.displayName && !playerName.value.trim()) {
      playerName.value = currentUser.value.displayName;
    }
    setupUserEvents();
  });
  void autoJoin();
});

onBeforeUnmount(() => {
  if (userEventSource) userEventSource.close();
  window.removeEventListener("popstate", onPopState);
});
</script>

<template>
  <GThemeProvider :theme="theme">
    <div class="app-root">
      <RoomScreen v-if="snapshot" :key="snapshot.room.code" :initial="snapshot" @leave="leaveRoom" />
      <HomeScreen
        v-else
        :initial-name="playerName"
        :initial-code="joinCode"
        :loading="loading"
        :error="error"
        :auth-error="authError"
        @create="createRoom"
        @join="joinRoom"
        @logout="logout"
      />

      <InviteNotificationModal
        v-if="activeInvite"
        :from-name="activeInvite.fromName"
        :room-code="activeInvite.roomCode"
        @accept="handleAcceptInvite"
        @reject="handleRejectInvite"
      />

      <div v-if="error && snapshot" class="app-toast" role="alert">
        <GAlert theme="danger" view="filled" corners="rounded" :message="error" />
      </div>
    </div>
  </GThemeProvider>
</template>

<style scoped>
.app-root {
  width: 100%;
  min-height: 100dvh;
}

.app-toast {
  position: fixed;
  bottom: 24px;
  left: 50%;
  transform: translateX(-50%);
  z-index: 2000;
  max-width: min(520px, calc(100vw - 32px));
}
</style>
