import { ref } from "vue";
import { api } from "../api/client";
import type { User } from "../api/types";

const currentUser = ref<User | null>(null);
const authLoading = ref(false);
let initialized = false;

export function useAuth() {
  async function checkAuth() {
    if (initialized) return;
    authLoading.value = true;
    try {
      const user = await api.getMe();
      currentUser.value = user;
    } catch {
      currentUser.value = null;
    } finally {
      authLoading.value = false;
      initialized = true;
    }
  }

  async function login(username: string, pass: string) {
    const user = await api.login(username, pass);
    currentUser.value = user;
    return user;
  }

  async function register(username: string, pass: string, name: string) {
    const user = await api.register(username, pass, name);
    currentUser.value = user;
    return user;
  }

  async function logout() {
    await api.logout();
    currentUser.value = null;
  }

  return {
    currentUser,
    authLoading,
    checkAuth,
    login,
    register,
    logout,
  };
}
