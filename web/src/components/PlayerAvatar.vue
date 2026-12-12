<script setup lang="ts">
import type { AvatarConfig } from "../utils/avatar";

defineProps<{
  avatar: AvatarConfig;
}>();
</script>

<template>
  <svg class="player-avatar-svg" viewBox="0 0 100 100" fill="none" aria-hidden="true">
    <!-- Тело и плечи -->
    <path d="M20 100 C20 72, 80 72, 80 100 Z" :fill="avatar.shirt" stroke="#0e1015" stroke-width="2.5" />

    <!-- Шея -->
    <rect x="43" y="63" width="14" height="13" rx="4" :fill="avatar.skin" stroke="#0e1015" stroke-width="2" />

    <!-- Аксессуар на шею -->
    <g v-if="avatar.neck === 'bowtie'">
      <polygon points="38,71 50,76 38,81" :fill="avatar.accent" stroke="#0e1015" stroke-width="1.8" stroke-linejoin="round" />
      <polygon points="62,71 50,76 62,81" :fill="avatar.accent" stroke="#0e1015" stroke-width="1.8" stroke-linejoin="round" />
      <circle cx="50" cy="76" r="3" fill="#ffffff" stroke="#0e1015" stroke-width="1.6" />
    </g>
    <g v-else-if="avatar.neck === 'scarf'">
      <path d="M31 68 Q50 74 69 68 L71 77 Q50 83 29 77 Z" :fill="avatar.accent" stroke="#0e1015" stroke-width="2" stroke-linejoin="round" />
    </g>
    <g v-else-if="avatar.neck === 'chain'">
      <path d="M36 72 Q50 90 64 72" fill="none" stroke="#ffcc00" stroke-width="2.6" stroke-linecap="round" />
    </g>

    <!-- Голова -->
    <circle cx="50" cy="46" r="22" :fill="avatar.skin" stroke="#0e1015" stroke-width="2.5" />

    <!-- Глаза -->
    <g v-if="avatar.face === 'wink'">
      <circle cx="41.5" cy="46" r="3" fill="#0e1015" />
      <path d="M54 46 Q58.5 42 63 46" fill="none" stroke="#0e1015" stroke-width="2.4" stroke-linecap="round" />
    </g>
    <g v-else>
      <circle cx="41.5" cy="46" r="3" fill="#0e1015" />
      <circle cx="58.5" cy="46" r="3" fill="#0e1015" />
    </g>

    <!-- Рот -->
    <path
      v-if="avatar.face === 'grin'"
      d="M42.5 54 Q50 62 57.5 54 Z"
      fill="#fff"
      stroke="#0e1015"
      stroke-width="2"
      stroke-linejoin="round"
    />
    <path
      v-else-if="avatar.face === 'cool'"
      d="M44 56 Q51 57 57 53.5"
      fill="none"
      stroke="#0e1015"
      stroke-width="2.4"
      stroke-linecap="round"
    />
    <path
      v-else
      d="M43.5 55 Q50 60 56.5 55"
      fill="none"
      stroke="#0e1015"
      stroke-width="2.4"
      stroke-linecap="round"
    />

    <!-- Очки / визор -->
    <g v-if="avatar.eyewear === 'shades'">
      <rect x="30" y="40" width="17" height="11" rx="3.5" fill="#111318" />
      <rect x="53" y="40" width="17" height="11" rx="3.5" fill="#111318" />
      <line x1="47" y1="44" x2="53" y2="44" stroke="#111318" stroke-width="2.4" />
    </g>
    <g v-else-if="avatar.eyewear === 'round'">
      <circle cx="40.5" cy="46" r="7.5" fill="rgba(56, 189, 248, 0.2)" stroke="#111318" stroke-width="2.2" />
      <circle cx="59.5" cy="46" r="7.5" fill="rgba(56, 189, 248, 0.2)" stroke="#111318" stroke-width="2.2" />
      <line x1="48" y1="46" x2="52" y2="46" stroke="#111318" stroke-width="2.2" />
    </g>
    <g v-else-if="avatar.eyewear === 'visor'">
      <path d="M28 40 Q50 36 72 40 L70 49 Q50 52 30 49 Z" :fill="avatar.accent" stroke="#0e1015" stroke-width="2" stroke-linejoin="round" />
    </g>

    <!-- Головной убор -->
    <g v-if="avatar.hat === 'headphones'">
      <path d="M24 45 C24 15, 76 15, 76 45" fill="none" stroke="#111318" stroke-width="5" stroke-linecap="round" />
      <rect x="19" y="37" width="9" height="18" rx="4.5" :fill="avatar.accent" stroke="#0e1015" stroke-width="2" />
      <rect x="72" y="37" width="9" height="18" rx="4.5" :fill="avatar.accent" stroke="#0e1015" stroke-width="2" />
    </g>
    <g v-else-if="avatar.hat === 'cap'">
      <path d="M27 36 C29 17, 71 17, 73 36 Z" :fill="avatar.accent" stroke="#0e1015" stroke-width="2.2" />
      <path d="M26 35 Q55 30 82 37 Q68 42 26 37 Z" fill="#111318" />
    </g>
    <g v-else-if="avatar.hat === 'beanie'">
      <path d="M27 36 C29 16, 71 16, 73 36 Z" :fill="avatar.accent" stroke="#0e1015" stroke-width="2.2" />
      <rect x="25" y="30" width="50" height="8" rx="4" fill="#ffffff" stroke="#0e1015" stroke-width="2" />
    </g>
    <g v-else-if="avatar.hat === 'crown'">
      <polygon points="31,29 35,12 43,21 50,9 57,21 65,12 69,29" fill="#ffcc00" stroke="#0e1015" stroke-width="2.2" stroke-linejoin="round" />
    </g>
    <g v-else-if="avatar.hat === 'antenna'">
      <path d="M50 24 Q54 13 62 12" fill="none" stroke="#111318" stroke-width="2.4" stroke-linecap="round" />
      <circle cx="63" cy="12" r="4.5" :fill="avatar.accent" stroke="#0e1015" stroke-width="2" />
    </g>
    <g v-else-if="avatar.hat === 'mohawk'">
      <polygon points="40,26 44,10 50,20 56,8 60,25" :fill="avatar.accent" stroke="#0e1015" stroke-width="2" stroke-linejoin="round" />
    </g>
  </svg>
</template>

<style scoped>
.player-avatar-svg {
  width: 100%;
  height: 100%;
  display: block;
}
</style>
