import { createApp } from "vue";
import { createRoot } from "react-dom/client";
import { setVeauryOptions } from "veaury";
import "@gravity-ui/uikit/styles/fonts.css";
import "@gravity-ui/uikit/styles/styles.css";
import "./styles/tokens.css";
import "./styles/base.css";
import App from "./App.vue";
import { initTheme } from "./composables/useTheme";

initTheme();

setVeauryOptions({
  react: {
    createRoot,
  },
});

createApp(App).mount("#app");
