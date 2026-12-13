<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from "vue";
import HomeScreen from "./screens/HomeScreen.vue";
import RoomScreen from "./screens/RoomScreen.vue";
import { api, ApiError } from "./api/client";
import type { Me, Snapshot } from "./api/types";

const STORAGE_NAME = "lastName";
const STORAGE_CODE = "lastRoomCode";

function readRoomFromUrl(): string {
  const params = new URLSearchParams(window.location.search);
  return (params.get("room") ?? "").replace(/[^A-Za-z0-9]/g, "").toUpperCase();
}

const playerName = ref(window.localStorage.getItem(STORAGE_NAME) ?? "");
const urlCode = readRoomFromUrl();

const snapshot = ref<Snapshot | null>(null);
const joinCode = ref(urlCode || window.localStorage.getItem(STORAGE_CODE) || "");
const error = ref<string | null>(null);
const loading = ref(false);
const me = ref<Me | null>(null);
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

async function loadMe() {
  try {
    const value = await api.me();
    me.value = value;
    if (value.authenticated && value.account && !playerName.value.trim()) {
      playerName.value = value.account.displayName;
    }
  } catch {
    // Гостевой режим: комната работает без аккаунта.
  }
}

async function logout() {
  try {
    await api.logout();
  } catch {
    // Сессия могла истечь — локально всё равно показываем гостя.
  }
  me.value = { enabled: true, authenticated: false };
}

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

async function createRoom(name: string) {
  loading.value = true;
  error.value = null;
  try {
    const snap = await api.createRoom(name);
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

function leaveRoom() {
  snapshot.value = null;
  clearRoomUrl();
  joinCode.value = "";
  error.value = null;
}

function onPopState() {
  const code = readRoomFromUrl();
  if (!code) {
    snapshot.value = null;
    return;
  }
  if (snapshot.value?.room.code === code) return;
  // Другая комната в истории: возвращаемся на Home с предзаполненным кодом.
  snapshot.value = null;
  joinCode.value = code;
}

onMounted(() => {
  window.addEventListener("popstate", onPopState);
  void loadMe();
  void autoJoin();
});

onBeforeUnmount(() => {
  window.removeEventListener("popstate", onPopState);
});
</script>

<template>
  <RoomScreen v-if="snapshot" :key="snapshot.room.code" :initial="snapshot" @leave="leaveRoom" />
  <HomeScreen
    v-else
    :initial-name="playerName"
    :initial-code="joinCode"
    :loading="loading"
    :error="error"
    :auth-enabled="me?.enabled ?? false"
    :account="me?.account ?? null"
    :auth-error="authError"
    @create="createRoom"
    @join="joinRoom"
    @logout="logout"
  />
</template>
