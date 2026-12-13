<script setup lang="ts">
import GButton from "./gravity/GButton.vue";
import GIcon from "./gravity/GIcon.vue";
import { useTheme } from "../composables/useTheme";

const { isDark, toggleTheme } = useTheme();
</script>

<template>
  <GButton
    view="flat"
    size="l"
    pin="circle-circle"
    :title="isDark ? 'Включить светлую тему' : 'Включить тёмную тему'"
    :aria-label="isDark ? 'Включить светлую тему' : 'Включить тёмную тему'"
    data-testid="theme-toggle"
    @click="toggleTheme"
  >
    <GIcon :name="isDark ? 'sun' : 'moon'" :size="18" />
  </GButton>
</template>
