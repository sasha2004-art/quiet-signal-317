<script setup lang="ts">
import { ref } from "vue";
import type { Game } from "../api/types";
import MetroBackground from "../components/MetroBackground.vue";

const props = defineProps<{
  games: readonly Game[];
  initialName: string;
  initialCode: string;
}>();

const emit = defineEmits<{
  create: [name: string];
  join: [code: string, name: string];
}>();

const name = ref(props.initialName);
const roomCode = ref(props.initialCode);
const errorText = ref("");

function extractRoomCode(raw: string): string {
  const trimmed = raw.trim();
  const match = trimmed.match(/[?&]room=([A-Za-z0-9_-]+)/i);
  const extracted = match && match[1] ? match[1] : trimmed;
  return extracted.replace(/[^A-Za-z0-9]/g, "").toUpperCase().slice(0, 12);
}

function validateName(): string | null {
  const clean = name.value.trim();
  if (clean.length < 1 || clean.length > 24) {
    errorText.value = "Имя должно быть от 1 до 24 символов";
    return null;
  }
  errorText.value = "";
  return clean;
}

function onCodeInput(e: Event) {
  const target = e.target as HTMLInputElement;
  roomCode.value = extractRoomCode(target.value);
}

function handleCreate() {
  const cleanName = validateName();
  if (!cleanName) return;
  emit("create", cleanName);
}

function handleJoin() {
  const cleanName = validateName();
  if (!cleanName) return;
  const cleanCode = extractRoomCode(roomCode.value);
  if (cleanCode.length < 4) {
    errorText.value = "Введите код комнаты или вставьте ссылку-приглашение";
    return;
  }
  emit("join", cleanCode, cleanName);
}
</script>

<template>
  <div class="home-shell">
    <MetroBackground :games="games" :active-index="0" />

    <main class="home-card">
      <div class="eyebrow-pill">
        <span class="dot" />
        <span>ЯНДЕКС ИГРЫ · КОМНАТА ДЛЯ ДРУЗЕЙ</span>
      </div>

      <h1>ВО ЧТО ИГРАЕМ?</h1>
      <p class="lead">
        Создайте комнату, отправьте ссылку другу, выберите игру и стартуйте синхронно. При обрыве
        связи состояние восстановится автоматически.
      </p>

      <div class="home-grid">
        <section class="metro-panel">
          <label class="field">
            <span>Ваше имя (до 24 символов)</span>
            <input
              v-model="name"
              type="text"
              placeholder="Аня"
              maxlength="24"
              autocomplete="nickname"
              @keydown.enter="handleCreate"
            />
          </label>
          <button class="bouncy-cta primary" type="button" @click="handleCreate">
            Создать комнату
          </button>
        </section>

        <section class="metro-panel">
          <label class="field">
            <span>Войти по коду или ссылке</span>
            <input
              :value="roomCode"
              type="text"
              placeholder="K7M2QX9P"
              inputmode="text"
              autocomplete="off"
              @input="onCodeInput"
              @keydown.enter="handleJoin"
            />
          </label>
          <button class="bouncy-cta secondary" type="button" @click="handleJoin">
            Войти в комнату
          </button>
        </section>
      </div>

      <p v-if="errorText" class="error-banner" role="alert">{{ errorText }}</p>

      <p class="incognito-tip">
        Подсказка для демо: второго игрока открывайте в окне <strong>Инкогнито</strong> или во
        втором профиле браузера.
      </p>
    </main>
  </div>
</template>

<style scoped>
.home-shell {
  position: relative;
  min-height: 100vh;
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 28px;
}

.home-card {
  position: relative;
  z-index: 10;
  width: min(860px, 100%);
  background: rgba(255, 253, 247, 0.92);
  backdrop-filter: blur(8px);
  border: 4px solid var(--ink-black);
  border-radius: 32px;
  padding: 34px 36px;
  box-shadow:
    0 14px 0 rgba(18, 18, 18, 0.24),
    inset 0 4px 0 #ffffff;
}

.eyebrow-pill {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  background: var(--ink-black);
  color: #ffffff;
  font-size: 12px;
  font-weight: 900;
  letter-spacing: 0.06em;
  padding: 6px 14px;
  border-radius: var(--r-pill);
  margin-bottom: 14px;
}

.eyebrow-pill .dot {
  width: 9px;
  height: 9px;
  border-radius: 50%;
  background: var(--ready);
  box-shadow: 0 0 8px var(--ready);
}

h1 {
  font-size: 42px;
  font-weight: 900;
  line-height: 1.05;
  letter-spacing: -0.02em;
  margin-bottom: 10px;
}

.lead {
  font-size: 15px;
  font-weight: 700;
  color: var(--muted);
  max-width: 60ch;
  margin-bottom: 24px;
}

.home-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 18px;
}

.metro-panel {
  background: #ffffff;
  border: 3px solid var(--ink-black);
  border-radius: 22px;
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 14px;
  box-shadow: 0 6px 0 var(--ink-black);
}

.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 12px;
  font-weight: 900;
  text-transform: uppercase;
  letter-spacing: 0.04em;
}

.field input {
  height: 46px;
  padding: 0 14px;
  border: 2.5px solid var(--ink-black);
  border-radius: 14px;
  background: #fffdf5;
  font-size: 16px;
  font-weight: 800;
  transition: transform 0.25s var(--spring-bounce), box-shadow 0.2s ease;
}

.field input:focus {
  transform: translateY(-2px);
  box-shadow: 0 4px 0 var(--ink-black);
}

.bouncy-cta {
  height: 48px;
  border-radius: 16px;
  border: 3px solid var(--ink-black);
  font-size: 15px;
  font-weight: 900;
  text-transform: uppercase;
  letter-spacing: 0.03em;
  box-shadow: 0 5px 0 var(--ink-black), inset 0 3px 0 rgba(255, 255, 255, 0.5);
  transition: transform 0.3s var(--spring-bounce), box-shadow 0.2s ease;
}

.bouncy-cta.primary {
  background: linear-gradient(180deg, #ff4757 0%, #d90429 100%);
  color: #ffffff;
  text-shadow: 0 1px 0 rgba(0, 0, 0, 0.45);
}

.bouncy-cta.secondary {
  background: linear-gradient(180deg, #ffe853 0%, #ffb800 100%);
  color: var(--ink-black);
}

.bouncy-cta:hover {
  transform: translateY(-4px) scale(1.03);
  box-shadow: 0 9px 0 var(--ink-black), inset 0 3px 0 rgba(255, 255, 255, 0.55);
}

.bouncy-cta:active {
  transform: translateY(3px) scale(0.96);
  box-shadow: 0 2px 0 var(--ink-black);
}

.error-banner {
  margin-top: 16px;
  padding: 10px 14px;
  border-radius: 14px;
  background: #ff2a3c;
  color: #ffffff;
  border: 2.5px solid var(--ink-black);
  font-size: 13px;
  font-weight: 900;
  box-shadow: 0 4px 0 var(--ink-black);
}

.incognito-tip {
  margin-top: 18px;
  font-size: 13px;
  font-weight: 700;
  color: var(--muted);
}

@media (max-width: 720px) {
  .home-grid {
    grid-template-columns: 1fr;
  }
}
</style>
