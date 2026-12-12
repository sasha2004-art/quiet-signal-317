<script setup lang="ts">
import type { AvatarConfig } from "../utils/avatar";

defineProps<{
  avatar: AvatarConfig;
}>();
</script>

<template>
  <svg class="player-avatar-svg" viewBox="0 0 100 100" fill="none" aria-hidden="true">
    <!-- Тело и плечи -->
    <path d="M18 100 C18 70, 82 70, 82 100 Z" :fill="avatar.shirt" stroke="#121212" stroke-width="4.2" />
    <path
      d="M27 88 C32 78, 42 75, 50 75"
      stroke="rgba(255,255,255,0.45)"
      stroke-width="4"
      stroke-linecap="round"
    />

    <!-- Шея -->
    <rect x="42" y="62" width="16" height="14" rx="4" :fill="avatar.skin" stroke="#121212" stroke-width="3.2" />

    <!-- Аксессуар на шею -->
    <g v-if="avatar.neck === 'bowtie'">
      <polygon points="37,71 50,77 37,83" :fill="avatar.accent" stroke="#121212" stroke-width="2.6" stroke-linejoin="round" />
      <polygon points="63,71 50,77 63,83" :fill="avatar.accent" stroke="#121212" stroke-width="2.6" stroke-linejoin="round" />
      <circle cx="50" cy="77" r="3.6" fill="#ffffff" stroke="#121212" stroke-width="2.4" />
    </g>
    <g v-else-if="avatar.neck === 'scarf'">
      <path d="M30 68 Q50 75 70 68 L72 78 Q50 85 28 78 Z" :fill="avatar.accent" stroke="#121212" stroke-width="3" stroke-linejoin="round" />
      <path d="M56 76 L66 75 L69 94 L57 94 Z" :fill="avatar.accent" stroke="#121212" stroke-width="3" stroke-linejoin="round" />
    </g>
    <g v-else-if="avatar.neck === 'chain'">
      <path d="M35 72 Q50 92 65 72" fill="none" stroke="#ffd60a" stroke-width="3.6" stroke-linecap="round" />
      <circle cx="50" cy="84" r="5" fill="#ffd60a" stroke="#121212" stroke-width="2.4" />
    </g>

    <!-- Голова и глянцевый блик -->
    <circle cx="50" cy="46" r="23" :fill="avatar.skin" stroke="#121212" stroke-width="4.2" />
    <ellipse cx="40" cy="35" rx="7" ry="3.8" transform="rotate(-28 40 35)" fill="rgba(255,255,255,0.62)" />

    <!-- Глаза -->
    <g v-if="avatar.face === 'wink'">
      <circle cx="41" cy="46" r="3.4" fill="#121212" />
      <circle cx="42.2" cy="44.8" r="1.2" fill="#fff" />
      <path d="M54 46 Q59 41 64 46" fill="none" stroke="#121212" stroke-width="3" stroke-linecap="round" />
    </g>
    <g v-else>
      <circle cx="41" cy="46" r="3.4" fill="#121212" />
      <circle cx="59" cy="46" r="3.4" fill="#121212" />
      <circle cx="42.2" cy="44.8" r="1.2" fill="#fff" />
      <circle cx="60.2" cy="44.8" r="1.2" fill="#fff" />
    </g>

    <!-- Рот -->
    <path
      v-if="avatar.face === 'grin'"
      d="M42 54 Q50 64 58 54 Z"
      fill="#fff"
      stroke="#121212"
      stroke-width="2.6"
      stroke-linejoin="round"
    />
    <path
      v-else-if="avatar.face === 'cool'"
      d="M44 56 Q52 57 58 53"
      fill="none"
      stroke="#121212"
      stroke-width="3"
      stroke-linecap="round"
    />
    <path
      v-else
      d="M43 55 Q50 61 57 55"
      fill="none"
      stroke="#121212"
      stroke-width="3"
      stroke-linecap="round"
    />

    <!-- Очки / визор -->
    <g v-if="avatar.eyewear === 'shades'">
      <rect x="29" y="39" width="18" height="12" rx="4" fill="#121212" stroke="#121212" stroke-width="2" />
      <rect x="53" y="39" width="18" height="12" rx="4" fill="#121212" stroke="#121212" stroke-width="2" />
      <line x1="47" y1="43" x2="53" y2="43" stroke="#121212" stroke-width="3.2" />
      <line x1="33" y1="48" x2="39" y2="41" stroke="#ffffff" stroke-width="2.2" stroke-linecap="round" />
      <line x1="57" y1="48" x2="63" y2="41" stroke="#ffffff" stroke-width="2.2" stroke-linecap="round" />
    </g>
    <g v-else-if="avatar.eyewear === 'round'">
      <circle cx="40" cy="46" r="8.5" fill="rgba(0, 229, 255, 0.28)" stroke="#121212" stroke-width="3" />
      <circle cx="60" cy="46" r="8.5" fill="rgba(0, 229, 255, 0.28)" stroke="#121212" stroke-width="3" />
      <line x1="48.5" y1="46" x2="51.5" y2="46" stroke="#121212" stroke-width="3" />
    </g>
    <g v-else-if="avatar.eyewear === 'visor'">
      <path d="M27 40 Q50 35 73 40 L71 50 Q50 53 29 50 Z" :fill="avatar.accent" stroke="#121212" stroke-width="3" stroke-linejoin="round" />
      <path d="M33 42 L44 48" stroke="#ffffff" stroke-width="2.6" stroke-linecap="round" opacity="0.85" />
      <path d="M41 41 L49 46" stroke="#ffffff" stroke-width="1.8" stroke-linecap="round" opacity="0.7" />
    </g>

    <!-- Головной убор / наушники -->
    <g v-if="avatar.hat === 'headphones'">
      <path d="M23 45 C23 13, 77 13, 77 45" fill="none" stroke="#121212" stroke-width="6.5" stroke-linecap="round" />
      <path d="M23 45 C23 13, 77 13, 77 45" fill="none" :stroke="avatar.accent" stroke-width="2.5" stroke-linecap="round" />
      <rect x="17" y="36" width="11" height="20" rx="5.5" :fill="avatar.accent" stroke="#121212" stroke-width="3.2" />
      <rect x="72" y="36" width="11" height="20" rx="5.5" :fill="avatar.accent" stroke="#121212" stroke-width="3.2" />
    </g>
    <g v-else-if="avatar.hat === 'cap'">
      <path d="M26 36 C28 16, 72 16, 74 36 Z" :fill="avatar.accent" stroke="#121212" stroke-width="3.6" />
      <path d="M25 35 Q56 29 85 37 Q70 43 25 37 Z" fill="#121212" stroke="#121212" stroke-width="2.5" />
      <circle cx="50" cy="18" r="3.5" fill="#121212" />
    </g>
    <g v-else-if="avatar.hat === 'beanie'">
      <circle cx="50" cy="14" r="6" :fill="avatar.accent" stroke="#121212" stroke-width="3" />
      <path d="M26 36 C28 15, 72 15, 74 36 Z" :fill="avatar.accent" stroke="#121212" stroke-width="3.6" />
      <rect x="24" y="29" width="52" height="9" rx="4.5" fill="#ffffff" stroke="#121212" stroke-width="3.2" />
      <line x1="36" y1="30" x2="36" y2="37" stroke="#121212" stroke-width="2" />
      <line x1="50" y1="30" x2="50" y2="37" stroke="#121212" stroke-width="2" />
      <line x1="64" y1="30" x2="64" y2="37" stroke="#121212" stroke-width="2" />
    </g>
    <g v-else-if="avatar.hat === 'crown'">
      <polygon points="30,29 34,11 43,21 50,8 57,21 66,11 70,29" fill="#ffd60a" stroke="#121212" stroke-width="3.2" stroke-linejoin="round" />
      <circle cx="50" cy="22" r="2.6" fill="#ff2a85" />
      <circle cx="38" cy="24" r="2" fill="#00e5ff" />
      <circle cx="62" cy="24" r="2" fill="#00e5ff" />
    </g>
    <g v-else-if="avatar.hat === 'antenna'">
      <path d="M50 23 Q54 12 63 11" fill="none" stroke="#121212" stroke-width="3.4" stroke-linecap="round" />
      <circle cx="64" cy="11" r="5.5" :fill="avatar.accent" stroke="#121212" stroke-width="3" />
      <circle cx="62.5" cy="9.5" r="1.6" fill="#ffffff" />
    </g>
    <g v-else-if="avatar.hat === 'mohawk'">
      <polygon points="39,26 44,9 50,20 56,7 61,25" :fill="avatar.accent" stroke="#121212" stroke-width="3.2" stroke-linejoin="round" />
    </g>
  </svg>
</template>

<style scoped>
.player-avatar-svg {
  position: absolute;
  top: 2px;
  left: 50%;
  transform: translateX(-50%);
  width: 82px;
  height: 82px;
  z-index: 1;
  transition: transform 0.38s var(--spring-bounce);
  filter: drop-shadow(0 2px 0 rgba(18, 18, 18, 0.2));
}

@media (max-width: 960px) {
  .player-avatar-svg {
    width: 64px;
    height: 64px;
  }
}
</style>
