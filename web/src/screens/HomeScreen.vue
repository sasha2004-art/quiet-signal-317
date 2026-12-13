<script setup lang="ts">
import { computed, ref, watch, onMounted } from "vue";
import MetroBackground from "../components/MetroBackground.vue";
import { useAuth } from "../composables/useAuth";

const props = defineProps<{
  initialName: string;
  initialCode: string;
  loading: boolean;
  error: string | null;
  authError?: string | null;
}>();

const emit = defineEmits<{
  create: [name: string, isPersistent: boolean];
  join: [code: string, name: string];
}>();

const { currentUser, authEnabled, checkAuth, logout } = useAuth();

const name = ref(props.initialName);
const code = ref(props.initialCode);
const isPersistent = ref(false);
const localError = ref("");

onMounted(() => {
  void checkAuth().then((account) => {
    if (account?.displayName && !name.value.trim()) {
      name.value = account.displayName;
    }
  });
});

watch(
  currentUser,
  (account) => {
    if (account?.displayName && !name.value.trim()) {
      name.value = account.displayName;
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
      <div class="brand-header">
        <div class="brand-badge">
          <span class="brand-mark" aria-hidden="true">
            <svg width="15" height="15" viewBox="0 0 24 24" fill="currentColor">
              <path
                d="M6.5 7h11a4.5 4.5 0 0 1 4.44 5.24l-.68 4.06a3 3 0 0 1-5.08 1.62L14 15.75h-4l-2.18 2.17a3 3 0 0 1-5.08-1.62l-.68-4.06A4.5 4.5 0 0 1 6.5 7zm1.5 3v1.5H6.5V13H8v1.5h1.5V13H11v-1.5H9.5V10H8zm7.25.5a1 1 0 1 0 0 2 1 1 0 0 0 0-2zm2.5 1.5a1 1 0 1 0 0 2 1 1 0 0 0 0-2z"
              />
            </svg>
          </span>
          <span class="brand-name">Яндекс Игры</span>
          <span class="brand-sep">·</span>
          <span class="brand-sub">Комната для друзей</span>
        </div>
        <div class="brand-right">
          <a v-if="authEnabled && !currentUser" class="auth-chip" :href="loginUrl">
            👤 Войти с Яндекс ID
          </a>
          <template v-else-if="currentUser">
            <img
              v-if="currentUser.avatarUrl"
              class="auth-chip-avatar"
              :src="currentUser.avatarUrl"
              :alt="currentUser.displayName"
            />
            <span class="auth-chip">👤 {{ currentUser.displayName }}</span>
            <button class="auth-logout" type="button" @click="logout()">Выйти</button>
          </template>
          <span class="status-indicator">
            <span class="status-dot" />
            Онлайн
          </span>
        </div>
      </div>

      <h1>Во что играем?</h1>
      <p class="lead">
        Создайте комнату, отправьте ссылку другу, выберите игру из каталога и начните сессию
        синхронно. При обрыве связи состояние восстановится автоматически.
      </p>

      <div class="home-grid">
        <section class="action-panel">
          <div class="panel-head">
            <span class="panel-title">Новая комната</span>
            <span class="panel-tag">Хост</span>
          </div>
          <label class="field">
            <span>Ваше имя</span>
            <input
              v-model="name"
              data-testid="name-input"
              type="text"
              placeholder="Например, Аня"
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
            class="cta-btn primary"
            data-testid="create-room-btn"
            type="button"
            :disabled="loading"
            @click="handleCreate"
          >
            {{ loading ? "Создаём…" : "Создать комнату" }}
          </button>
        </section>

        <section class="action-panel">
          <div class="panel-head">
            <span class="panel-title">Подключиться к другу</span>
            <span class="panel-tag">По коду</span>
          </div>
          <label class="field">
            <span>Код комнаты или ссылка</span>
            <input
              :value="code"
              data-testid="code-input"
              class="code-field"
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
            class="cta-btn secondary"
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

      <footer class="home-footer">
        <span>
          Второго участника для проверки открывайте в окне <strong>Инкогнито</strong> или другом
          профиле браузера.
        </span>
      </footer>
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
  padding: 24px;
}

.home-card {
  position: relative;
  z-index: 10;
  width: min(760px, 100%);
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 20px;
  padding: 32px;
  box-shadow:
    var(--shadow-lg),
    0 1px 0 rgba(255, 255, 255, 0.8) inset;
}

.brand-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 20px;
}

.brand-right {
  display: flex;
  align-items: center;
  gap: 10px;
}

.brand-badge {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  background: var(--surface-2);
  border: 1px solid var(--border);
  color: var(--text);
  font-size: 12.5px;
  font-weight: 500;
  padding: 5px 12px 5px 6px;
  border-radius: var(--r-pill);
}

.brand-mark {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: var(--accent);
  color: var(--accent-ink);
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.brand-name {
  font-weight: 500;
}

.brand-sep {
  color: var(--faint);
}

.brand-sub {
  color: var(--muted);
  font-weight: 400;
}

.auth-chip {
  height: 30px;
  padding: 0 12px;
  border-radius: var(--r-pill);
  background: var(--accent);
  color: var(--accent-ink);
  border: 1px solid transparent;
  font-size: 12.5px;
  font-weight: 500;
  transition: background 0.16s var(--ease-out);
}

.auth-chip:hover {
  background: var(--accent-hover);
}

.auth-chip-avatar {
  width: 26px;
  height: 26px;
  border-radius: 50%;
  object-fit: cover;
  border: 1px solid var(--border);
}

.status-indicator {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12.5px;
  font-weight: 400;
  color: var(--muted);
}

.status-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--ready);
  box-shadow: 0 0 0 3px rgba(31, 200, 82, 0.16);
}

h1 {
  font-family: var(--font-display);
  font-size: 34px;
  font-weight: 500;
  line-height: 1.15;
  letter-spacing: -0.02em;
  color: var(--text);
  margin-bottom: 8px;
}

.lead {
  font-size: 15px;
  font-weight: 400;
  color: var(--muted);
  max-width: 62ch;
  line-height: 1.5;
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
  gap: 14px;
}

.action-panel {
  background: var(--surface-2);
  border: 1px solid var(--border);
  border-radius: var(--r-lg);
  padding: 18px;
  display: flex;
  flex-direction: column;
  gap: 14px;
  transition:
    border-color 0.2s var(--ease-out),
    background 0.2s var(--ease-out);
}

.action-panel:focus-within {
  background: #ffffff;
  border-color: rgba(255, 208, 13, 0.75);
}

.panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.panel-title {
  font-size: 14.5px;
  font-weight: 500;
  color: var(--text);
}

.panel-tag {
  font-size: 11px;
  font-weight: 400;
  color: var(--muted);
  background: var(--surface-3);
  padding: 2px 8px;
  border-radius: var(--r-pill);
}

.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 12.5px;
  font-weight: 400;
  color: var(--muted);
}

.field input {
  height: 42px;
  padding: 0 13px;
  border: 1px solid var(--border-strong);
  border-radius: 10px;
  background: var(--surface);
  color: var(--text);
  font-size: 14.5px;
  font-weight: 400;
  transition:
    border-color 0.16s var(--ease-out),
    box-shadow 0.16s var(--ease-out);
}

.field input::placeholder {
  color: var(--faint);
}

.field input.code-field {
  font-family: var(--font-mono);
  letter-spacing: 0.04em;
  font-weight: 500;
}

.field input:focus {
  outline: none;
  border-color: var(--accent);
  box-shadow: 0 0 0 3px rgba(255, 208, 13, 0.3);
}

.persistent-checkbox {
  display: flex;
  align-items: center;
  gap: 7px;
  font-size: 12.5px;
  font-weight: 400;
  color: var(--muted);
  cursor: pointer;
  user-select: none;
}

.persistent-checkbox input {
  width: 16px;
  height: 16px;
  accent-color: var(--accent);
  cursor: pointer;
}

.cta-btn {
  height: 42px;
  border-radius: 10px;
  border: 1px solid transparent;
  font-size: 14.5px;
  font-weight: 500;
  transition:
    background 0.16s var(--ease-out),
    border-color 0.16s var(--ease-out),
    transform 0.12s var(--ease-out),
    opacity 0.16s var(--ease-out);
}

.cta-btn.primary {
  background: var(--accent);
  color: var(--accent-ink);
}

.cta-btn.primary:not(:disabled):hover {
  background: var(--accent-hover);
}

.cta-btn.secondary {
  background: var(--surface);
  color: var(--text);
  border-color: var(--border-strong);
}

.cta-btn.secondary:not(:disabled):hover {
  background: var(--surface-2);
  border-color: rgba(45, 45, 47, 0.24);
}

.cta-btn:not(:disabled):active {
  transform: scale(0.985);
}

.cta-btn:disabled {
  opacity: 0.5;
}

.error-banner {
  margin-top: 16px;
  padding: 10px 14px;
  border-radius: 10px;
  background: var(--danger-bg);
  color: var(--danger-text);
  border: 1px solid var(--danger-border);
  font-size: 13px;
  font-weight: 400;
}

.home-footer {
  margin-top: 20px;
  padding-top: 16px;
  border-top: 1px solid var(--border);
  font-size: 12.5px;
  color: var(--faint);
}

.home-footer strong {
  color: var(--muted);
  font-weight: 500;
}

@media (max-width: 680px) {
  .home-card {
    padding: 22px;
  }
  .home-grid {
    grid-template-columns: 1fr;
  }
}
</style>
