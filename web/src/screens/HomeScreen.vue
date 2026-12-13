<script setup lang="ts">
import { computed, ref, watch } from "vue";
import MetroBackground from "../components/MetroBackground.vue";
import type { Account } from "../api/types";

const props = defineProps<{
  initialName: string;
  initialCode: string;
  loading: boolean;
  error: string | null;
  authEnabled: boolean;
  account: Account | null;
  authError: string | null;
}>();

const emit = defineEmits<{
  create: [name: string];
  join: [code: string, name: string];
  logout: [];
}>();

const name = ref(props.initialName);
const code = ref(props.initialCode);
const localError = ref("");

watch(
  () => props.initialCode,
  (value) => {
    code.value = value;
  }
);

watch(
  () => props.initialName,
  (value) => {
    if (!name.value.trim()) name.value = value;
  }
);

const loginUrl = computed(() => {
  const returnTo = window.location.pathname + window.location.search;
  return `/api/auth/yandex?returnTo=${encodeURIComponent(returnTo)}`;
});

function extractRoomCode(raw: string): string {
  const trimmed = raw.trim();
  const match = trimmed.match(/[?&]room=([A-Za-z0-9_-]+)/i);
  const extracted = match && match[1] ? match[1] : trimmed;
  return extracted.replace(/[^A-Za-z0-9]/g, "").toUpperCase().slice(0, 12);
}

function validateName(): string | null {
  const clean = name.value.trim();
  if (clean.length < 1 || clean.length > 24) {
    localError.value = "Имя должно быть от 1 до 24 символов";
    return null;
  }
  localError.value = "";
  return clean;
}

function onCodeInput(event: Event) {
  code.value = extractRoomCode((event.target as HTMLInputElement).value);
}

function handleCreate() {
  const clean = validateName();
  if (!clean) return;
  emit("create", clean);
}

function handleJoin() {
  const clean = validateName();
  if (!clean) return;
  const roomCode = extractRoomCode(code.value);
  if (roomCode.length < 4) {
    localError.value = "Введите код комнаты или вставьте ссылку";
    return;
  }
  emit("join", roomCode, clean);
}
</script>

<template>
  <div class="home-shell">
    <MetroBackground :games="[]" :active-index="0" />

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

      <div v-if="authEnabled" class="auth-strip">
        <template v-if="account">
          <img
            v-if="account.avatarUrl"
            class="auth-avatar"
            :src="account.avatarUrl"
            :alt="account.displayName"
          />
          <span v-else class="auth-avatar auth-avatar-fallback">
            {{ account.displayName.slice(0, 1) }}
          </span>
          <span class="auth-text">Вы вошли как <strong>{{ account.displayName }}</strong></span>
          <button class="auth-logout" type="button" @click="emit('logout')">Выйти</button>
        </template>
        <a v-else class="yandex-login" :href="loginUrl">
          <span class="ya-mark">Я</span>
          Войти с Яндекс ID
        </a>
      </div>

      <div class="home-grid">
        <section class="metro-panel">
          <label class="field">
            <span>Ваше имя (до 24 символов)</span>
            <input
              v-model="name"
              data-testid="name-input"
              type="text"
              placeholder="Аня"
              maxlength="24"
              autocomplete="nickname"
              :disabled="loading"
              @keydown.enter="handleCreate"
            />
          </label>
          <button
            class="bouncy-cta primary"
            data-testid="create-room-btn"
            type="button"
            :disabled="loading"
            @click="handleCreate"
          >
            {{ loading ? "Создаём…" : "Создать комнату" }}
          </button>
        </section>

        <section class="metro-panel">
          <label class="field">
            <span>Войти по коду или ссылке</span>
            <input
              :value="code"
              data-testid="code-input"
              type="text"
              placeholder="K7M2QX9P"
              inputmode="text"
              autocomplete="off"
              :disabled="loading"
              @input="onCodeInput"
              @keydown.enter="handleJoin"
            />
          </label>
          <button
            class="bouncy-cta secondary"
            data-testid="join-room-btn"
            type="button"
            :disabled="loading"
            @click="handleJoin"
          >
            {{ loading ? "Входим…" : "Войти в комнату" }}
          </button>
        </section>
      </div>

      <p v-if="localError || error || authError" class="error-banner" role="alert">
        {{ localError || error || authError }}
      </p>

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
    inset 0 4px 0 #fff;
}

.eyebrow-pill {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  background: var(--ink-black);
  color: #fff;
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

.auth-strip {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
  width: fit-content;
  margin: 0 0 22px;
  padding: 9px 13px;
  background: #fff;
  border: 3px solid var(--ink-black);
  border-radius: 18px;
  box-shadow: 0 4px 0 var(--ink-black);
}

.auth-avatar {
  width: 38px;
  height: 38px;
  border-radius: 50%;
  object-fit: cover;
  border: 2.5px solid var(--ink-black);
}

.auth-avatar-fallback {
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--accent);
  font-size: 18px;
  font-weight: 900;
}

.auth-text {
  font-size: 14px;
  font-weight: 700;
}

.auth-text strong {
  font-weight: 900;
}

.auth-logout {
  border: none;
  background: none;
  color: #d90429;
  font-size: 12px;
  font-weight: 900;
  text-transform: uppercase;
  text-decoration: underline;
  cursor: pointer;
}

.yandex-login {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  background: #fc3f1d;
  color: #fff;
  border: 2.5px solid var(--ink-black);
  border-radius: 12px;
  box-shadow: 0 3px 0 var(--ink-black);
  font-size: 13px;
  font-weight: 900;
  text-decoration: none;
  transition: transform 0.25s var(--spring-bounce);
}

.yandex-login:hover {
  transform: translateY(-2px);
}

.ya-mark {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border-radius: 50%;
  background: #fff;
  color: #fc3f1d;
  font-weight: 900;
}

.home-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 18px;
}

.metro-panel {
  background: #fff;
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
  transition:
    transform 0.25s var(--spring-bounce),
    box-shadow 0.2s ease;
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
  box-shadow:
    0 5px 0 var(--ink-black),
    inset 0 3px 0 rgba(255, 255, 255, 0.5);
  transition:
    transform 0.3s var(--spring-bounce),
    box-shadow 0.2s ease;
}

.bouncy-cta.primary {
  background: linear-gradient(180deg, #ff4757 0%, #d90429 100%);
  color: #fff;
  text-shadow: 0 1px 0 rgba(0, 0, 0, 0.45);
}

.bouncy-cta.secondary {
  background: linear-gradient(180deg, #ffe853 0%, #ffb800 100%);
  color: var(--ink-black);
}

.bouncy-cta:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.bouncy-cta:not(:disabled):hover {
  transform: translateY(-4px) scale(1.03);
  box-shadow:
    0 9px 0 var(--ink-black),
    inset 0 3px 0 rgba(255, 255, 255, 0.55);
}

.bouncy-cta:not(:disabled):active {
  transform: translateY(3px) scale(0.96);
  box-shadow: 0 2px 0 var(--ink-black);
}

.error-banner {
  margin-top: 16px;
  padding: 10px 14px;
  border-radius: 14px;
  background: #ff2a3c;
  color: #fff;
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
