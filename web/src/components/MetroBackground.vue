<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from "vue";
import type { Game } from "../api/types";
import { getGameTheme } from "../utils/gameThemes";

const props = defineProps<{
  games: readonly Game[];
  activeIndex: number;
  adminMode?: boolean;
}>();

const pulsing = ref(false);
let pulseTimer: number | undefined;

const activeTheme = computed(() => {
  const current = props.games[props.activeIndex] ?? props.games[0];
  return getGameTheme(current ? current.id : "battle-arena");
});

const centerTransform = computed(() => {
  const scale = pulsing.value ? 1.035 : 1;
  return `translate(-50%, -56%) rotate(${activeTheme.value.ornamentRot}deg) scale(${scale})`;
});

watch(
  () => props.activeIndex,
  () => {
    pulsing.value = true;
    window.clearTimeout(pulseTimer);
    pulseTimer = window.setTimeout(() => {
      pulsing.value = false;
    }, 240);
  }
);

onBeforeUnmount(() => {
  window.clearTimeout(pulseTimer);
});
</script>

<template>
  <div class="bg-root" :class="{ 'is-admin': adminMode }" aria-hidden="true">
    <div class="bg-stage">
      <div
        v-for="(game, idx) in games"
        :key="game.id"
        class="bg-layer"
        :class="{ active: idx === activeIndex }"
        :style="{ background: getGameTheme(game.id).bgGradient }"
      />
    </div>

    <div class="halftone-layer" />
    <div class="admin-aura" />

    <svg class="metro-ornament ornament-top-right" viewBox="0 0 500 400" fill="none">
      <g fill="#121212" stroke="#121212">
        <circle cx="240" cy="40" r="34" fill="none" stroke-width="10" />
        <circle cx="240" cy="40" r="12" />
        <circle cx="320" cy="70" r="52" fill="none" stroke-width="6" stroke-dasharray="10 6" />
        <circle cx="430" cy="145" r="78" fill="none" stroke-width="16" />
        <circle cx="430" cy="145" r="44" fill="none" stroke-width="6" />
        <path
          d="M160 10 C220 90, 310 20, 370 110 C410 170, 320 250, 270 190 C240 155, 290 115, 325 145"
          fill="none"
          stroke-width="7"
          stroke-linecap="round"
        />
        <path
          d="M290 210 C340 290, 440 250, 470 320"
          fill="none"
          stroke-width="4"
          stroke-linecap="round"
        />
        <circle cx="385" cy="245" r="6" />
        <circle cx="405" cy="260" r="9" />
        <circle cx="365" cy="270" r="5" />
        <circle cx="425" cy="240" r="7" />
        <path d="M350 -10 L495 -10 L495 130 C440 120, 380 80, 350 -10 Z" />
      </g>
    </svg>

    <svg
      class="metro-ornament ornament-center-circles"
      :style="{ transform: centerTransform }"
      viewBox="0 0 800 540"
      fill="none"
    >
      <g stroke="#ffffff" fill="none">
        <circle cx="390" cy="285" r="145" stroke-width="24" opacity="0.58" />
        <circle cx="390" cy="285" r="102" stroke-width="8" stroke-dasharray="18 10" opacity="0.78" />
        <circle cx="390" cy="285" r="64" stroke-width="14" opacity="0.55" />
        <circle cx="235" cy="210" r="58" stroke-width="12" opacity="0.65" />
        <circle cx="555" cy="340" r="74" stroke-width="14" opacity="0.55" />
        <circle cx="555" cy="340" r="40" stroke-width="5" opacity="0.82" />
        <circle cx="275" cy="370" r="42" stroke-width="8" opacity="0.62" />
      </g>
    </svg>

    <svg class="metro-ornament ornament-bottom-left" viewBox="0 0 480 420" fill="none">
      <g stroke="#121212" fill="#121212">
        <path d="M-20 420 L-20 260 C40 270, 90 310, 140 360 L190 420 Z" />
        <path
          d="M40 290 C20 210, 120 160, 175 230 C215 280, 145 340, 110 295 C90 270, 125 240, 145 260"
          fill="none"
          stroke-width="8"
          stroke-linecap="round"
        />
        <path
          d="M130 240 C210 190, 290 250, 250 325 C225 370, 165 340, 185 305"
          fill="none"
          stroke-width="5"
          stroke-linecap="round"
        />
        <circle cx="215" cy="195" r="34" fill="none" stroke-width="8" />
        <circle cx="215" cy="195" r="14" fill="none" stroke-width="4" />
        <circle cx="85" cy="185" r="18" fill="none" stroke-width="5" />
      </g>
    </svg>
  </div>
</template>

<style scoped>
.bg-root {
  position: fixed;
  inset: 0;
  pointer-events: none;
  z-index: 0;
  overflow: hidden;
}

.bg-stage {
  position: absolute;
  inset: 0;
}

.bg-layer {
  position: absolute;
  inset: -4%;
  opacity: 0;
  transform: scale(1.07);
  will-change: opacity, transform;
  transition:
    opacity 0.65s cubic-bezier(0.22, 1, 0.36, 1),
    transform 0.85s cubic-bezier(0.22, 1, 0.36, 1);
}

.bg-layer.active {
  opacity: 1;
  transform: scale(1);
}

.halftone-layer {
  position: absolute;
  inset: 0;
  background-image: radial-gradient(rgba(18, 18, 18, 0.12) 1.6px, transparent 1.6px);
  background-size: 14px 14px;
  transform: rotate(-8deg) scale(1.15);
  z-index: 1;
}

.admin-aura {
  position: absolute;
  inset: 0;
  z-index: 3;
  opacity: 0;
  box-shadow:
    inset 0 0 0 5px var(--admin-lime),
    inset 0 0 55px rgba(255, 42, 133, 0.32);
  transition: opacity 0.4s ease;
}

.bg-root.is-admin .admin-aura {
  opacity: 1;
}

.metro-ornament {
  position: absolute;
  z-index: 2;
  transition: transform 0.75s var(--spring-bounce), opacity 0.4s ease;
}

.ornament-top-right {
  top: -30px;
  right: -20px;
  width: 520px;
  height: 420px;
}

.bg-root.is-admin .ornament-top-right {
  transform: scale(1.04) rotate(2deg);
}

.ornament-center-circles {
  top: 50%;
  left: 50%;
  width: 780px;
  height: 540px;
  opacity: 0.68;
}

.ornament-bottom-left {
  bottom: 80px;
  left: -40px;
  width: 480px;
  height: 420px;
  opacity: 0.92;
}
</style>
