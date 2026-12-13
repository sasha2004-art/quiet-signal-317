<script setup lang="ts">
import { computed, ref, watch } from "vue";
import GButton from "./gravity/GButton.vue";
import GDivider from "./gravity/GDivider.vue";
import GFlex from "./gravity/GFlex.vue";
import GIcon from "./gravity/GIcon.vue";
import GLabel from "./gravity/GLabel.vue";
import GOverlay from "./gravity/GOverlay.vue";
import GText from "./gravity/GText.vue";

const props = defineProps<{
  gameUrl: string;
  gameTitle?: string;
  formattedTime?: string;
  isPaused?: boolean;
  embeddable?: boolean;
}>();

const emit = defineEmits<{
  (e: "toggle-pause"): void;
  (e: "close"): void;
}>();

const iframeError = ref(props.embeddable === false);
const blocked = computed(() => iframeError.value || props.embeddable === false);

watch(
  () => props.embeddable,
  (value) => {
    if (value === false) iframeError.value = true;
  }
);

const modalStyle = {
  "--g-modal-margin": "0px",
  "--g-modal-width": "100%",
  "--g-modal-max-width": "100%",
  "--g-modal-height": "100dvh",
  "--g-modal-min-height": "100dvh",
  "--g-modal-max-height": "100dvh",
  "--g-modal-border-radius": "0px",
};

function openExternal() {
  window.open(props.gameUrl, "_blank", "noopener,noreferrer");
}

function onOpenChange(open: boolean) {
  if (!open) emit("close");
}
</script>

<template>
  <GOverlay
    :open="true"
    :onOpenChange="onOpenChange"
    :style="modalStyle"
    disable-outside-click
    disable-escape-key-down
    aria-label="Игровой оверлей"
  >
    <GFlex
      direction="column"
      height="100dvh"
      data-testid="game-overlay"
      style="background: var(--app-surface);"
    >
      <GFlex
        alignItems="center"
        justifyContent="space-between"
        gap="spacing-3"
        wrap="wrap"
        paddingBlock="spacing-2"
        paddingInline="spacing-4"
        style="background: var(--app-surface); flex-shrink: 0;"
      >
        <GFlex alignItems="center" gap="spacing-2" style="min-width: 0;">
          <GLabel theme="success" size="s">В игре</GLabel>
          <GText as="h2" variant="subheader-2">{{ gameTitle || "Яндекс Игра" }}</GText>
          <GText
            v-if="formattedTime"
            variant="code-inline-2"
            color="secondary"
            data-testid="overlay-timer"
          >
            {{ formattedTime }}
          </GText>
          <span class="game-overlay__hint">
            <GText variant="caption-2" color="hint">
              Если игра не встроилась, откройте её в новой вкладке.
            </GText>
          </span>
        </GFlex>

        <GFlex alignItems="center" gap="spacing-2" wrap="wrap">
          <GButton view="outlined" size="m" @click="emit('toggle-pause')">
            <GIcon :name="isPaused ? 'play' : 'pause'" :size="16" class="has-label" />
            {{ isPaused ? "Продолжить" : "Пауза" }}
          </GButton>

          <GButton view="outlined" size="m" @click="openExternal">
            <GIcon name="arrow-up-right-from-square" :size="16" class="has-label" />
            В новой вкладке
          </GButton>

          <GButton
            view="outlined-danger"
            size="m"
            data-testid="game-overlay-close"
            @click="emit('close')"
          >
            <GIcon name="xmark" :size="16" class="has-label" />
            Выйти из игры
          </GButton>
        </GFlex>
      </GFlex>

      <GDivider />

      <div class="game-overlay__frame">
        <iframe
          v-if="!blocked"
          :src="gameUrl"
          :title="gameTitle || 'Яндекс Игра'"
          class="game-overlay__iframe"
          allow="autoplay; fullscreen; keyboard; microphone; geolocation"
          sandbox="allow-forms allow-modals allow-orientation-lock allow-pointer-lock allow-popups allow-same-origin allow-scripts"
          @error="iframeError = true"
        ></iframe>

        <GFlex
          v-else
          data-testid="game-embed-fallback"
          direction="column"
          alignItems="center"
          justifyContent="center"
          gap="spacing-3"
          padding="spacing-6"
          height="100%"
          textAlign="center"
        >
          <GText as="p" variant="body-2" color="secondary">
            Яндекс Игры не разрешают встраивать эту игру в оверлей.
          </GText>
          <GText as="p" variant="body-1" color="hint">
            Откройте её в новой вкладке — комната, чат и таймер останутся здесь.
          </GText>
          <GButton view="action" size="l" @click="openExternal">
            Открыть игру в новой вкладке
          </GButton>
        </GFlex>
      </div>
    </GFlex>
  </GOverlay>
</template>

<style scoped>
.game-overlay__hint {
  max-width: 360px;
  min-width: 0;
}

.game-overlay__frame {
  flex: 1;
  min-height: 0;
  position: relative;
  background: var(--g-color-base-background);
}

.game-overlay__iframe {
  width: 100%;
  height: 100%;
  border: none;
  display: block;
}

@media (max-width: 640px) {
  .game-overlay__hint {
    display: none;
  }
}
</style>
