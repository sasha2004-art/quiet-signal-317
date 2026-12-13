<script setup lang="ts">
const props = defineProps<{
  fromName: string;
  roomCode: string;
}>();

const emit = defineEmits<{
  (e: "accept", roomCode: string): void;
  (e: "reject"): void;
}>();
</script>

<template>
  <div class="invite-overlay">
    <div class="invite-popup-card">
      <div class="badge-pill">🎮 ПРИГЛАШЕНИЕ В КОМНАТУ</div>
      <h2>ВАС ЗОВУТ ИГРАТЬ!</h2>

      <p class="invite-msg">
        Игрок <strong>{{ fromName }}</strong> приглашает вас присоединиться к совместной игре в комнате <strong>#{{ roomCode }}</strong>.
      </p>

      <div class="popup-actions">
        <button type="button" class="btn-accept" @click="emit('accept', roomCode)">
          🎮 ПРИНЯТЬ И ВОЙТИ
        </button>
        <button type="button" class="btn-reject" @click="emit('reject')">
          ✖ ОТКЛОНИТЬ
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.invite-overlay {
  position: fixed;
  inset: 0;
  z-index: 1000;
  background: rgba(18, 18, 18, 0.85);
  backdrop-filter: blur(12px);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
}

.invite-popup-card {
  width: 100%;
  max-width: 480px;
  background: #fffdf5;
  border: 4px solid var(--ink-black);
  border-radius: 32px;
  padding: 32px;
  text-align: center;
  box-shadow: 0 16px 0 var(--ink-black), inset 0 4px 0 #fff;
  animation: popIn 0.35s var(--spring-bounce);
}

@keyframes popIn {
  0% { transform: scale(0.8); opacity: 0; }
  100% { transform: scale(1); opacity: 1; }
}

.badge-pill {
  display: inline-block;
  background: var(--ink-black);
  color: #fff;
  font-size: 11px;
  font-weight: 900;
  letter-spacing: 0.06em;
  padding: 6px 14px;
  border-radius: var(--r-pill);
  margin-bottom: 12px;
}

h2 {
  font-size: 28px;
  font-weight: 900;
  color: var(--ink-black);
  margin: 0 0 10px 0;
}

.invite-msg {
  font-size: 15px;
  font-weight: 700;
  color: var(--muted);
  line-height: 1.4;
  margin-bottom: 24px;
}

.popup-actions {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.btn-accept {
  background: linear-gradient(180deg, #3df24f 0%, #16bf27 100%);
  color: #fff;
  text-shadow: 0 1.5px 0 rgba(0, 0, 0, 0.5);
  border: 3px solid var(--ink-black);
  border-radius: 18px;
  padding: 14px;
  font-weight: 900;
  font-size: 16px;
  cursor: pointer;
  box-shadow: 0 6px 0 var(--ink-black);
  transition: transform 0.2s;
}

.btn-accept:hover {
  transform: translateY(-3px) scale(1.03);
}

.btn-reject {
  background: #ffffff;
  color: #ff2a3c;
  border: 2.5px solid var(--ink-black);
  border-radius: 14px;
  padding: 10px;
  font-weight: 900;
  font-size: 13px;
  cursor: pointer;
  box-shadow: 0 3px 0 var(--ink-black);
}
</style>
