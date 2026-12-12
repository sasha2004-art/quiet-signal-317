<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from "vue";
import HomeScreen from "./screens/HomeScreen.vue";
import RoomScreen from "./screens/RoomScreen.vue";
import { DEFAULT_GAMES } from "./utils/gameThemes";

const CROCKFORD = "0123456789ABCDEFGHJKMNPQRSTVWXYZ";

function generateRoomCode(): string {
  let code = "";
  for (let i = 0; i < 8; i += 1) {
    const idx = Math.floor(Math.random() * CROCKFORD.length);
    code += CROCKFORD[idx] ?? "A";
  }
  return code;
}

function readRoomFromUrl(): string {
  const params = new URLSearchParams(window.location.search);
  const raw = params.get("room") ?? "";
  return raw.replace(/[^A-Za-z0-9]/g, "").toUpperCase();
}

const activeRoomCode = ref(readRoomFromUrl());
const playerName = ref(window.localStorage.getItem("lastName") ?? "Аня");
const lastRoomCode = ref(window.localStorage.getItem("lastRoomCode") ?? "");

function syncUrl(code: string) {
  const url = new URL(window.location.href);
  if (code) {
    url.searchParams.set("room", code);
  } else {
    url.searchParams.delete("room");
  }
  window.history.pushState({}, "", url.toString());
}

function enterRoom(code: string, name: string) {
  playerName.value = name;
  activeRoomCode.value = code;
  lastRoomCode.value = code;
  window.localStorage.setItem("lastName", name);
  window.localStorage.setItem("lastRoomCode", code);
  syncUrl(code);
}

function handleCreate(name: string) {
  enterRoom(generateRoomCode(), name);
}

function handleJoin(code: string, name: string) {
  enterRoom(code, name);
}

function handleLeave() {
  activeRoomCode.value = "";
  syncUrl("");
}

function onPopState() {
  activeRoomCode.value = readRoomFromUrl();
}

onMounted(() => {
  window.addEventListener("popstate", onPopState);
});

onBeforeUnmount(() => {
  window.removeEventListener("popstate", onPopState);
});
</script>

<template>
  <RoomScreen
    v-if="activeRoomCode"
    :key="activeRoomCode"
    :room-code="activeRoomCode"
    :player-name="playerName"
    :games="DEFAULT_GAMES"
    @leave="handleLeave"
  />
  <HomeScreen
    v-else
    :games="DEFAULT_GAMES"
    :initial-name="playerName"
    :initial-code="lastRoomCode"
    @create="handleCreate"
    @join="handleJoin"
  />
</template>
