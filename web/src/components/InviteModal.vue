<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { api, ApiError } from "../api/client";
import type { User } from "../api/types";
import { useAuth } from "../composables/useAuth";
import GAlert from "./gravity/GAlert.vue";
import GBox from "./gravity/GBox.vue";
import GAvatar from "./gravity/GAvatar.vue";
import GButton from "./gravity/GButton.vue";
import GCard from "./gravity/GCard.vue";
import GFlex from "./gravity/GFlex.vue";
import GLabel from "./gravity/GLabel.vue";
import GModal from "./gravity/GModal.vue";
import GSkeleton from "./gravity/GSkeleton.vue";
import GText from "./gravity/GText.vue";
import GTextInput from "./gravity/GTextInput.vue";

const props = defineProps<{
  roomCode: string;
}>();

const emit = defineEmits<{
  (e: "invited", username: string): void;
  (e: "close"): void;
}>();

const { currentUser } = useAuth();
const username = ref("");
const usersList = ref<User[]>([]);
const error = ref<string | null>(null);
const loading = ref(false);
const usersLoading = ref(true);

const controlProps = computed(() => ({
  autoComplete: "off",
  maxLength: 64,
}));

onMounted(async () => {
  try {
    const res = await api.listUsers(props.roomCode);
    if (res?.users) {
      usersList.value = res.users.filter(
        (u) =>
          !currentUser.value?.login ||
          u.username.toLowerCase() !== currentUser.value.login.toLowerCase()
      );
    }
  } catch {
    // Список пользователей необязателен: можно ввести логин вручную.
  } finally {
    usersLoading.value = false;
  }
});

function initials(name: string): string {
  const parts = name.split(/\s+/).filter(Boolean).slice(0, 2);
  const value = parts.map((part) => part[0]?.toUpperCase() ?? "").join("");
  return value || "?";
}

function onUserClick(user: User) {
  if (user.status === "in_other_room") return;
  void sendInvite(user.username);
}

async function sendInvite(targetUsername: string) {
  const val = targetUsername.trim();
  if (!val) return;
  error.value = null;
  loading.value = true;
  try {
    await api.inviteUser(props.roomCode, val);
    emit("invited", val);
    emit("close");
  } catch (err) {
    if (err instanceof ApiError) {
      error.value = err.message;
    } else {
      error.value = "Не удалось отправить приглашение";
    }
  } finally {
    loading.value = false;
  }
}
</script>

<template>
  <GModal
    :open="true"
    caption="Пригласить игрока"
    max-width="s"
    aria-label="Пригласить игрока"
    @close="emit('close')"
  >
    <GText as="p" variant="body-1" color="secondary">
      Выберите зарегистрированного игрока или введите логин.
    </GText>

    <GFlex
      v-if="usersLoading"
      direction="column"
      gap="spacing-1"
      style="max-height: 240px; overflow-y: auto; padding-inline-end: var(--g-spacing-1);"
    >
      <GFlex
        v-for="n in 3"
        :key="n"
        alignItems="center"
        gap="spacing-2"
        padding="spacing-2"
        style="min-width: 0;"
      >
        <GSkeleton variant="circle" width="28" height="28" />
        <GFlex direction="column" gap="spacing-half" style="flex: 1; min-width: 0;">
          <GSkeleton variant="text" width="120" />
          <GSkeleton variant="text" width="80" />
        </GFlex>
      </GFlex>
    </GFlex>

    <GFlex
      v-else-if="usersList.length > 0"
      direction="column"
      gap="spacing-1"
      style="max-height: 240px; overflow-y: auto; padding-inline-end: var(--g-spacing-1);"
    >
      <GBox
        v-for="u in usersList"
        :key="u.id"
        :style="{
          '--g-card-background-color': 'var(--app-surface)',
          '--g-card-border-color': 'var(--app-border)',
          '--g-card-border-radius': 'var(--g-border-radius-l)',
          opacity: u.status === 'in_other_room' ? 0.7 : 1,
        }"
        style="min-width: 0;"
      >
        <GCard
          type="action"
          size="m"
          :disabled="u.status === 'in_other_room'"
          @click="onUserClick(u)"
        >
          <GFlex
            alignItems="center"
            gap="spacing-2"
            paddingBlock="spacing-2"
            paddingInline="spacing-3"
            textAlign="start"
            style="min-width: 0;"
          >
            <GAvatar :text="initials(u.name)" size="s" theme="normal" view="filled" />
            <GFlex direction="column" gap="spacing-half" style="flex: 1; min-width: 0;">
              <GText variant="subheader-2" ellipsis>{{ u.name }}</GText>
              <GText variant="body-1" color="secondary">@{{ u.username }}</GText>
            </GFlex>
            <GLabel v-if="u.status === 'in_other_room'" theme="warning" size="xs">
              В другой комнате
            </GLabel>
            <GFlex v-else alignItems="center" gap="spacing-1" style="flex-shrink: 0;">
              <GText variant="body-1" color="secondary">Пригласить</GText>
            </GFlex>
          </GFlex>
        </GCard>
      </GBox>
    </GFlex>

    <GFlex
      id="invite-form"
      as="form"
      direction="column"
      gap="spacing-3"
      @submit.prevent="sendInvite(username)"
    >
      <GFlex as="label" direction="column" gap="spacing-1">
        <GText as="span" variant="body-1" color="secondary">Логин</GText>
        <GTextInput
          v-model="username"
          size="l"
          type="text"
          placeholder="@username"
          :control-props="controlProps"
          :disabled="loading"
        />
      </GFlex>

      <GAlert v-if="error" theme="danger" view="filled" corners="rounded" :message="error" />
    </GFlex>

    <template #footer>
      <GButton view="normal" size="l" type="button" @click="emit('close')">Отмена</GButton>
      <GButton
        view="action"
        size="l"
        type="submit"
        form="invite-form"
        :loading="loading"
        :disabled="loading || !username.trim()"
      >
        Отправить приглашение
      </GButton>
    </template>
  </GModal>
</template>

<style scoped>
</style>
