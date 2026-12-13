<script setup lang="ts">
import { Provider } from "@gravity-ui/uikit";
import type { Theme } from "@gravity-ui/uikit";
import { applyPureReactInVue } from "veaury";
import { useGravityProps } from "./useGravityProps";

defineOptions({ inheritAttrs: false });

const props = withDefaults(
  defineProps<{
    theme?: Theme;
  }>(),
  {
    theme: "light",
  }
);

const ReactProvider = applyPureReactInVue(Provider);
const providerProps = useGravityProps(() => ({
  theme: props.theme,
  lang: "ru",
  fallbackLang: "en",
}));
</script>

<template>
  <ReactProvider v-bind="providerProps">
    <slot />
  </ReactProvider>
</template>
