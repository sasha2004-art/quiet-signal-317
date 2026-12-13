import { computed, ref } from "vue";
import type { Theme } from "@gravity-ui/uikit";

export type AppTheme = Extract<Theme, "light" | "dark">;

const STORAGE_THEME = "theme";

function systemTheme(): AppTheme {
  return window.matchMedia?.("(prefers-color-scheme: dark)").matches ? "dark" : "light";
}

function storedTheme(): AppTheme | null {
  const value = window.localStorage.getItem(STORAGE_THEME);
  return value === "light" || value === "dark" ? value : null;
}

const theme = ref<AppTheme>(storedTheme() ?? systemTheme());

function applyTheme(value: AppTheme) {
  const { body } = document;
  body.classList.add("g-root");
  body.classList.toggle("g-root_theme_dark", value === "dark");
  body.classList.toggle("g-root_theme_light", value === "light");
  document.documentElement.style.colorScheme = value;
}

/** Вызывается до монтирования Vue, чтобы не мигал светлый фон. */
export function initTheme() {
  applyTheme(theme.value);
}

export function useTheme() {
  const isDark = computed(() => theme.value === "dark");

  function toggleTheme() {
    theme.value = isDark.value ? "light" : "dark";
    window.localStorage.setItem(STORAGE_THEME, theme.value);
    applyTheme(theme.value);
  }

  return { theme, isDark, toggleTheme };
}
