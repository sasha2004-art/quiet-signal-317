<script setup lang="ts">
import { ref } from "vue";

const props = defineProps<{
  gameUrl: string;
  gameTitle?: string;
  formattedTime?: string;
  isPaused?: boolean;
}>();

const emit = defineEmits<{
  (e: "toggle-pause"): void;
  (e: "close"): void;
}>();

const iframeError = ref(false);

function openExternal() {
  window.open(props.gameUrl, "_blank", "noopener,noreferrer");
}
</script>

<template>
  <div class="metro-game-overlay" data-testid="game-overlay">
    <div class="metro-game-container">
      <header class="metro-game-header">
        <div class="game-info">
          <span class="metro-badge-pill">🎮 В ИГРЕ</span>
          <h2 class="game-title">{{ gameTitle || 'Яндекс Игра' }}</h2>
          <span v-if="formattedTime" class="metro-timer-pill">⏱️ {{ formattedTime }}</span>
        </div>

        <div class="game-actions">
          <button type="button" class="metro-action-btn pause" @click="emit('toggle-pause')">
            {{ isPaused ? '▶ ВОЗОБНОВИТЬ' : '⏸ ПАУЗА' }}
          </button>
          <button type="button" class="metro-action-btn external" @click="openExternal">
            ↗️ В новой вкладке
          </button>
          <button type="button" class="metro-action-btn close" data-testid="game-overlay-close" @click="emit('close')">
            ✖ ВЫЙТИ ИЗ ИГРЫ
          </button>
        </div>
      </header>

      <div class="game-iframe-wrapper">
        <iframe
          v-if="!iframeError"
          :src="gameUrl"
          class="game-iframe"
          allow="autoplay; fullscreen; keyboard; microphone; geolocation"
          sandbox="allow-forms allow-modals allow-orientation-lock allow-pointer-lock allow-popups allow-same-origin allow-scripts"
          @error="iframeError = true"
        ></iframe>

        <div v-else class="iframe-fallback">
          <p>Браузер ограничивает встраивание данной игры в оверлей.</p>
          <button type="button" class="metro-action-btn external" @click="openExternal">
            Открыть игру в новой вкладке ↗
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.metro-game-overlay {
  position: fixed;
  inset: 0;
  z-index: 1000;
  background: rgba(18, 18, 18, 0.95);
  backdrop-filter: blur(12px);
  display: flex;
  flex-direction: column;
}

.metro-game-container {
  display: flex;
  flex-direction: column;
  width: 100vw;
  height: 100vh;
}

.metro-game-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 24px;
  background: #fffdf5;
  border-bottom: 3.5px solid var(--ink-black);
  box-shadow: 0 6px 0 rgba(0, 0, 0, 0.25);
  z-index: 10;
}

.game-info {
  display: flex;
  align-items: center;
  gap: 12px;
}

.metro-badge-pill {
  font-size: 11px;
  font-weight: 900;
  padding: 5px 12px;
  border-radius: var(--r-pill);
  background: #3df24f;
  color: var(--ink-black);
  border: 2px solid var(--ink-black);
  letter-spacing: 0.05em;
}

.game-title {
  font-size: 18px;
  font-weight: 900;
  color: var(--ink-black);
  margin: 0;
}

.metro-timer-pill {
  font-size: 13px;
  font-weight: 900;
  color: var(--ink-black);
  background: #00e5ff;
  padding: 4px 12px;
  border-radius: var(--r-pill);
  border: 2px solid var(--ink-black);
}

.game-actions {
  display: flex;
  gap: 10px;
}

.metro-action-btn {
  border: 2.5px solid var(--ink-black);
  border-radius: 14px;
  padding: 8px 14px;
  font-weight: 900;
  font-size: 12px;
  cursor: pointer;
  box-shadow: 0 4px 0 var(--ink-black);
  transition: transform 0.2s;
}

.metro-action-btn:hover {
  transform: translateY(-2px);
}

.metro-action-btn.pause {
  background: #ffe853;
  color: var(--ink-black);
}

.metro-action-btn.external {
  background: #fff;
  color: var(--ink-black);
}

.metro-action-btn.close {
  background: #ff2a3c;
  color: #fff;
  text-shadow: 0 1px 0 rgba(0, 0, 0, 0.4);
}

.game-iframe-wrapper {
  flex: 1;
  width: 100%;
  position: relative;
  background: #000;
}

.game-iframe {
  width: 100%;
  height: 100%;
  border: none;
}

.iframe-fallback {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: #fff;
  gap: 16px;
  font-size: 16px;
  font-weight: 800;
}
</style>
