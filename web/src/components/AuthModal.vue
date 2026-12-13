<script setup lang="ts">
import { ref } from "vue";
import { api, ApiError } from "../api/client";
import type { User } from "../api/types";

const emit = defineEmits<{
  (e: "authenticated", user: User): void;
  (e: "close"): void;
}>();

const mode = ref<"login" | "register">("login");
const username = ref("");
const password = ref("");
const name = ref("");

const error = ref<string | null>(null);
const loading = ref(false);

async function handleSubmit() {
  error.value = null;
  loading.value = true;
  try {
    let user: User;
    if (mode.value === "register") {
      user = await api.register(username.value, password.value, name.value);
    } else {
      user = await api.login(username.value, password.value);
    }
    emit("authenticated", user);
    emit("close");
  } catch (err) {
    if (err instanceof ApiError) {
      error.value = err.message;
    } else {
      error.value = "Ошибка сервера";
    }
  } finally {
    loading.value = false;
  }
}
</script>

<template>
  <div class="modal-backdrop" @click.self="$emit('close')">
    <div class="metro-card">
      <button type="button" class="close-btn" @click="$emit('close')">✖</button>

      <div class="metro-tabs">
        <button
          type="button"
          :class="{ active: mode === 'login' }"
          @click="mode = 'login'; error = null"
        >
          ВХОД
        </button>
        <button
          type="button"
          :class="{ active: mode === 'register' }"
          @click="mode = 'register'; error = null"
        >
          РЕГИСТРАЦИЯ
        </button>
      </div>

      <form class="auth-form" @submit.prevent="handleSubmit">
        <div v-if="mode === 'register'" class="form-group">
          <label>ИМЯ В ИГРЕ</label>
          <input
            v-model="name"
            type="text"
            placeholder="Ваше имя"
            required
            maxlength="24"
          />
        </div>

        <div class="form-group">
          <label>ЛОГИН (USERNAME)</label>
          <input
            v-model="username"
            type="text"
            placeholder="gamer123"
            required
            minlength="3"
            maxlength="30"
          />
        </div>

        <div class="form-group">
          <label>ПАРОЛЬ</label>
          <input
            v-model="password"
            type="password"
            placeholder="••••••••"
            required
            minlength="4"
          />
        </div>

        <div v-if="error" class="error-banner">
          {{ error }}
        </div>

        <button type="submit" class="metro-submit-btn" :disabled="loading">
          {{ loading ? "ЗАГРУЗКА…" : mode === "login" ? "ВОЙТИ" : "ЗАРЕГИСТРИРОВАТЬСЯ" }}
        </button>
      </form>
    </div>
  </div>
</template>

<style scoped>
.modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 900;
  background: rgba(18, 18, 18, 0.75);
  backdrop-filter: blur(8px);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
}

.metro-card {
  position: relative;
  width: 100%;
  max-width: 420px;
  background: #fffdf5;
  border: 4px solid var(--ink-black);
  border-radius: 28px;
  padding: 28px;
  box-shadow: 0 12px 0 var(--ink-black), inset 0 3px 0 #fff;
}

.close-btn {
  position: absolute;
  top: 18px;
  right: 18px;
  background: var(--ink-black);
  color: #fff;
  border: none;
  border-radius: 50%;
  width: 32px;
  height: 32px;
  font-weight: 900;
  font-size: 14px;
  cursor: pointer;
}

.metro-tabs {
  display: flex;
  gap: 10px;
  margin-bottom: 22px;
}

.metro-tabs button {
  flex: 1;
  background: #eee;
  border: 2.5px solid var(--ink-black);
  border-radius: 14px;
  color: var(--ink-black);
  font-size: 13px;
  font-weight: 900;
  padding: 10px;
  cursor: pointer;
  box-shadow: 0 4px 0 var(--ink-black);
  transition: transform 0.2s, background 0.2s;
}

.metro-tabs button.active {
  background: linear-gradient(180deg, #ffe853 0%, #ffb800 100%);
  transform: translateY(-2px);
  box-shadow: 0 6px 0 var(--ink-black);
}

.auth-form {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.form-group {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.form-group label {
  font-size: 11px;
  font-weight: 900;
  letter-spacing: 0.05em;
  color: var(--ink-black);
}

.form-group input {
  background: #fff;
  border: 2.5px solid var(--ink-black);
  border-radius: 14px;
  padding: 10px 14px;
  color: var(--ink-black);
  font-weight: 800;
  font-size: 15px;
  outline: none;
}

.form-group input:focus {
  box-shadow: 0 4px 0 var(--ink-black);
}

.error-banner {
  background: #ff2a3c;
  color: #fff;
  border: 2px solid var(--ink-black);
  border-radius: 12px;
  padding: 8px 12px;
  font-size: 12px;
  font-weight: 900;
}

.metro-submit-btn {
  background: linear-gradient(180deg, #00e5ff 0%, #00b0ff 100%);
  color: var(--ink-black);
  border: 3px solid var(--ink-black);
  border-radius: 16px;
  padding: 14px;
  font-weight: 900;
  font-size: 15px;
  cursor: pointer;
  box-shadow: 0 5px 0 var(--ink-black);
  margin-top: 8px;
  transition: transform 0.2s;
}

.metro-submit-btn:hover:not(:disabled) {
  transform: translateY(-3px);
  box-shadow: 0 8px 0 var(--ink-black);
}

.metro-submit-btn:disabled {
  opacity: 0.5;
}
</style>
