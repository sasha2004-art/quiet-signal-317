<script setup lang="ts">
import { ref } from "vue";

const emit = defineEmits<{
  (e: "add", urlOrAppId: string, title?: string): void;
  (e: "close"): void;
}>();

const urlOrAppId = ref("");
const title = ref("");

function handleAdd() {
  const val = urlOrAppId.value.trim();
  if (!val) return;
  emit("add", val, title.value.trim() || undefined);
  emit("close");
}
</script>

<template>
  <div class="modal-backdrop" @click.self="$emit('close')">
    <div class="metro-card">
      <button type="button" class="close-btn" @click="$emit('close')">✖</button>

      <h3>ДОБАВИТЬ ИГРУ YANDEX</h3>
      <p class="subtitle">Введите ссылку или ID игры из Яндекс Игр</p>

      <form class="add-form" @submit.prevent="handleAdd">
        <div class="form-group">
          <label>ССЫЛКА ИЛИ ID ИГРЫ</label>
          <input
            v-model="urlOrAppId"
            type="text"
            placeholder="https://yandex.ru/games/app/184531"
            required
          />
        </div>

        <div class="form-group">
          <label>СВОЁ НАЗВАНИЕ (ОПЦИОНАЛЬНО)</label>
          <input
            v-model="title"
            type="text"
            placeholder="Авто-определение из Яндекс Игр"
          />
        </div>

        <button type="submit" class="metro-submit-btn" :disabled="!urlOrAppId.trim()">
          ДОБАВИТЬ В КАТАЛОГ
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
  margin: 0 0 6px 0;
  color: var(--ink-black);
  font-size: 18px;
  font-weight: 900;
}

.subtitle {
  margin: 0 0 18px 0;
  color: var(--muted);
  font-size: 13px;
  font-weight: 700;
}

.add-form {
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
  font-size: 14px;
  outline: none;
}

.form-group input:focus {
  box-shadow: 0 4px 0 var(--ink-black);
}

.metro-submit-btn {
  background: linear-gradient(180deg, #3df24f 0%, #16bf27 100%);
  color: #fff;
  text-shadow: 0 1px 0 rgba(0, 0, 0, 0.45);
  border: 3px solid var(--ink-black);
  border-radius: 16px;
  padding: 14px;
  font-weight: 900;
  font-size: 14px;
  cursor: pointer;
  box-shadow: 0 5px 0 var(--ink-black);
  margin-top: 6px;
  transition: transform 0.2s;
}

.metro-submit-btn:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 7px 0 var(--ink-black);
}

.metro-submit-btn:disabled {
  opacity: 0.5;
}
</style>
