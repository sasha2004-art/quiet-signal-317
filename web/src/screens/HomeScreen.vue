<script setup lang="ts">
import { ref, watch, onMounted } from "vue";
import MetroBackground from "../components/MetroBackground.vue";
import AuthModal from "../components/AuthModal.vue";
import { useAuth } from "../composables/useAuth";

const props = defineProps<{
  initialName: string;
  initialCode: string;
  loading: boolean;
  error: string | null;
}>();

const emit = defineEmits<{
  create: [name: string, isPersistent: boolean];
  join: [code: string, name: string];
}>();

const { currentUser, checkAuth } = useAuth();
const authModalOpen = ref(false);

const name = ref(props.initialName);
const code = ref(props.initialCode);
const isPersistent = ref(false);
const localError = ref("");

onMounted(() => {
  void checkAuth();
});

watch(
  currentUser,
  (user) => {
    if (user && user.name) {
      name.value = user.name;
    }
  },
  { immediate: true }
);

watch(
  () => props.initialCode,
  (value) => {
    code.value = value;
  }
);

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
  emit("create", clean, isPersistent.value);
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
      <header class="home-header">
        <div class="eyebrow-pill">
          <span class="dot" />
          <span>ЯНДЕКС ИГРЫ · КОМНАТА ДЛЯ ДРУЗЕЙ</span>
        </div>

        <button type="button" class="auth-top-btn" @click="authModalOpen = true">
          <span class="user-icon">👤</span>
          <span>{{ currentUser ? currentUser.name : 'ВХОД / РЕГ' }}</span>
        </button>
      </header>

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
              data-testid="name-input"
              type="text"
              placeholder="Аня"
              maxlength="24"
              autocomplete="nickname"
              :disabled="loading"
              @keydown.enter="handleCreate"
            />
          </label>

          <label class="persistent-checkbox">
            <input v-model="isPersistent" type="checkbox" :disabled="loading" />
            <span>💾 Постоянная комната (с сохранением прогресса)</span>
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

      <p v-if="localError || error" class="error-banner" role="alert">
        {{ localError || error }}
      </p>

      <p class="incognito-tip">
        Подсказка для демо: второго игрока открывайте в окне <strong>Инкогнито</strong> или во
        втором профиле браузера.
      </p>

      <AuthModal
        v-if="authModalOpen"
        @authenticated="(u) => { currentUser = u; name = u.name; }"
        @close="authModalOpen = false"
      />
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

.home-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 14px;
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
}

.eyebrow-pill .dot {
  width: 9px;
  height: 9px;
  border-radius: 50%;
  background: var(--ready);
  box-shadow: 0 0 8px var(--ready);
}

.auth-top-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  background: #00e5ff;
  color: var(--ink-black);
  border: 2.5px solid var(--ink-black);
  border-radius: var(--r-pill);
  padding: 6px 14px;
  font-size: 12px;
  font-weight: 900;
  cursor: pointer;
  box-shadow: 0 4px 0 var(--ink-black);
  transition: transform 0.2s;
}

.auth-top-btn:hover {
  transform: translateY(-2px);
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

.persistent-checkbox {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  font-weight: 800;
  color: var(--ink-black);
  cursor: pointer;
  user-select: none;
}

.persistent-checkbox input {
  width: 18px;
  height: 18px;
  accent-color: var(--ink-black);
  cursor: pointer;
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
