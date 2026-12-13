<script setup lang="ts">
import { ref, onMounted } from "vue";
import { api, ApiError } from "../api/client";
import type { User } from "../api/types";

import { useAuth } from "../composables/useAuth";

const props = defineProps<{
  roomCode: string;
}>();

const emit = defineEmits<{
  (e: "invited", username: string): void;
  (e: "close"): void;
}>();

const { currentUser } = useAuth();
const username = ref("");
const usersList = ref<User[]>([]);
const error = ref<string | null>(null);
const loading = ref(false);

onMounted(async () => {
  try {
    const res = await api.listUsers(props.roomCode);
    if (res?.users) {
      usersList.value = res.users.filter(
        (u) =>
          !currentUser.value?.login ||
          u.username.toLowerCase() !== currentUser.value.login.toLowerCase()
      );
    }
  } catch {
    // Ignore error if not auth
  }
});

async function sendInvite(targetUsername: string) {
  const val = targetUsername.trim();
  if (!val) return;
  error.value = null;
  loading.value = true;
  try {
    await api.inviteUser(props.roomCode, val);
    emit("invited", val);
    emit("close");
  } catch (err) {
    if (err instanceof ApiError) {
      error.value = err.message;
    } else {
      error.value = "Не удалось отправить приглашение";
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

      <h3>ПРИГЛАСИТЬ ИГРОКА</h3>
      <p class="subtitle">Выберите из зарегистрированных или введите логин</p>

      <div v-if="usersList.length > 0" class="users-scroll-list">
        <div
          v-for="u in usersList"
          :key="u.id"
          class="user-item"
          :class="{ 'is-busy': u.status === 'in_other_room' }"
          @click="u.status !== 'in_other_room' && (username = u.username, sendInvite(u.username))"
        >
          <span class="user-avatar-icon">👤</span>
          <div class="user-info">
            <span class="u-name">{{ u.name }}</span>
            <span class="u-uname">@{{ u.username }}</span>
          </div>
          <button
            type="button"
            class="mini-invite-btn"
            :class="{ 'busy-badge': u.status === 'in_other_room' }"
            :disabled="u.status === 'in_other_room'"
          >
            {{ u.status === 'in_other_room' ? 'В ДРУГОЙ КОМНАТЕ' : 'Инвайт ➔' }}
          </button>
        </div>
      </div>

      <form class="invite-form" @submit.prevent="sendInvite(username)">
        <div class="form-group">
          <input
            v-model="username"
            type="text"
            placeholder="или введите @username"
            required
          />
        </div>

        <div v-if="error" class="error-banner">
          {{ error }}
        </div>

        <button type="submit" class="metro-submit-btn" :disabled="loading || !username.trim()">
          {{ loading ? "ОТПРАВКА…" : "ОТПРАВИТЬ ИНВАЙТ" }}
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
  max-width: 440px;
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

h3 {
  margin: 0 0 4px 0;
  color: var(--ink-black);
  font-size: 18px;
  font-weight: 900;
}

.subtitle {
  margin: 0 0 14px 0;
  color: var(--muted);
  font-size: 12px;
  font-weight: 700;
}

.users-scroll-list {
  max-height: 180px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-bottom: 16px;
  padding-right: 4px;
}

.user-item {
  display: flex;
  align-items: center;
  gap: 10px;
  background: #fff;
  border: 2px solid var(--ink-black);
  border-radius: 14px;
  padding: 8px 12px;
  cursor: pointer;
  box-shadow: 0 3px 0 var(--ink-black);
  transition: transform 0.15s, background 0.15s;
}

.user-item:hover:not(.is-busy) {
  transform: translateY(-2px);
  background: #ffe853;
}

.user-item.is-busy {
  opacity: 0.65;
  cursor: not-allowed;
  background: #eee;
}

.mini-invite-btn.busy-badge {
  background: #ff5252;
  color: #fff;
}

.user-avatar-icon {
  font-size: 1.2rem;
}

.user-info {
  display: flex;
  flex-direction: column;
  flex: 1;
}

.u-name {
  font-size: 13px;
  font-weight: 900;
  color: var(--ink-black);
}

.u-uname {
  font-size: 11px;
  font-weight: 700;
  color: #666;
}

.mini-invite-btn {
  background: #00e5ff;
  color: var(--ink-black);
  border: 1.5px solid var(--ink-black);
  border-radius: 10px;
  padding: 4px 8px;
  font-size: 11px;
  font-weight: 900;
  cursor: pointer;
}

.invite-form {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.form-group input {
  width: 100%;
  background: #fff;
  border: 2.5px solid var(--ink-black);
  border-radius: 14px;
  padding: 10px 14px;
  color: var(--ink-black);
  font-weight: 800;
  font-size: 14px;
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
  background: linear-gradient(180deg, #ffe853 0%, #ffb800 100%);
  color: var(--ink-black);
  border: 3px solid var(--ink-black);
  border-radius: 16px;
  padding: 12px;
  font-weight: 900;
  font-size: 14px;
  cursor: pointer;
  box-shadow: 0 5px 0 var(--ink-black);
  transition: transform 0.2s;
}

.metro-submit-btn:hover:not(:disabled) {
  transform: translateY(-2px);
}

.metro-submit-btn:disabled {
  opacity: 0.5;
}
</style>
