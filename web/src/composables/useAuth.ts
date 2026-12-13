import { ref } from "vue";
import { api } from "../api/client";
import type { Account } from "../api/types";

const currentUser = ref<Account | null>(null);
const authEnabled = ref(false);
const authLoading = ref(false);

export function useAuth() {
  async function checkAuth(): Promise<Account | null> {
    authLoading.value = true;
    try {
      const me = await api.me();
      authEnabled.value = me.enabled;
      currentUser.value = me.authenticated ? me.account ?? null : null;
    } catch {
      currentUser.value = null;
    } finally {
      authLoading.value = false;
    }
    return currentUser.value;
  }

  async function logout() {
    try {
      await api.logout();
    } catch {
      // Сессия могла истечь — локально всё равно показываем гостя.
    }
    currentUser.value = null;
  }

  return {
    currentUser,
    authEnabled,
    authLoading,
    checkAuth,
    logout,
  };
}
