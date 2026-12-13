<script setup lang="ts">
import { computed, ref, watch, onMounted } from "vue";
import GAlert from "../components/gravity/GAlert.vue";
import GBox from "../components/gravity/GBox.vue";
import GCol from "../components/gravity/GCol.vue";
import GDivider from "../components/gravity/GDivider.vue";
import GFlex from "../components/gravity/GFlex.vue";
import GRow from "../components/gravity/GRow.vue";
import GUser from "../components/gravity/GUser.vue";
import GButton from "../components/gravity/GButton.vue";
import GCard from "../components/gravity/GCard.vue";
import GCheckbox from "../components/gravity/GCheckbox.vue";
import GIcon from "../components/gravity/GIcon.vue";
import GText from "../components/gravity/GText.vue";
import GTextInput from "../components/gravity/GTextInput.vue";
import ThemeToggle from "../components/ThemeToggle.vue";
import GameArtwork from "../components/GameArtwork.vue";
import type { Game, MyRoom } from "../api/types";
import { api, newCommandId } from "../api/client";
import { useAuth } from "../composables/useAuth";

const props = defineProps<{
  initialName: string;
  initialCode: string;
  loading: boolean;
  error: string | null;
  authError?: string | null;
}>();

const emit = defineEmits<{
  create: [name: string, isPersistent: boolean];
  join: [code: string, name: string];
}>();

const { currentUser, authEnabled, checkAuth, logout } = useAuth();

const name = ref(props.initialName);
const code = ref(props.initialCode);
const isPersistent = ref(false);
const localError = ref("");
const myRooms = ref<MyRoom[]>([]);
const games = ref<Game[]>([]);
const partyBusyId = ref<string | null>(null);
const partyCode = ref("");
const partyGameTitle = ref("");
const partyCopied = ref(false);

const partyLink = computed(() => {
  if (!partyCode.value) return "";
  const url = new URL(window.location.href);
  url.search = "";
  url.searchParams.set("room", partyCode.value);
  return url.toString();
});

onMounted(() => {
  void checkAuth().then((account) => {
    if (account?.displayName && !name.value.trim()) {
      name.value = account.displayName;
    }
  });
  void api
    .myRooms()
    .then((res) => {
      myRooms.value = res?.rooms ?? [];
    })
    .catch(() => {
      myRooms.value = [];
    });
  void api
    .catalog()
    .then((res) => {
      games.value = res?.games ?? [];
    })
    .catch(() => {
      games.value = [];
    });
});

watch(
  currentUser,
  (account) => {
    if (account?.displayName && !name.value.trim()) {
      name.value = account.displayName;
    }
  },
  { immediate: true }
);

watch(
  () => props.initialCode,
  (value) => {
    code.value = value;
  }
);

watch(
  () => props.initialName,
  (value) => {
    if (!name.value.trim()) name.value = value;
  }
);

const loginUrl = computed(() => {
  const returnTo = window.location.pathname + window.location.search;
  return `/api/auth/yandex?returnTo=${encodeURIComponent(returnTo)}`;
});

const accountInitials = computed(() => {
  const displayName = currentUser.value?.displayName ?? "";
  const parts = displayName.split(/\s+/).filter(Boolean).slice(0, 2);
  const initials = parts.map((part) => part[0]?.toUpperCase() ?? "").join("");
  return initials || "Я";
});

const nameControlProps = computed(() => ({
  "data-testid": "name-input",
  maxLength: 24,
  autoComplete: "nickname",
}));

const codeControlProps = computed(() => ({
  "data-testid": "code-input",
  autoComplete: "off",
}));

function extractRoomCode(raw: string): string {
  const trimmed = raw.trim();
  const match = trimmed.match(/[?&]room=([A-Za-z0-9_-]+)/i);
  const extracted = match && match[1] ? match[1] : trimmed;
  return extracted.replace(/[^A-Za-z0-9]/g, "").toUpperCase().slice(0, 12);
}

function validateName(): string | null {
  const clean = name.value.trim();
  if (clean.length < 1 || clean.length > 24) {
    localError.value = "Имя должно быть от 1 до 24 символов";
    return null;
  }
  localError.value = "";
  return clean;
}

function onCodeInput(value: string) {
  code.value = extractRoomCode(value);
}

function handleCreate() {
  const clean = validateName();
  if (!clean) return;
  emit("create", clean, isPersistent.value);
}

function handleJoin() {
  const clean = validateName();
  if (!clean) return;
  const roomCode = extractRoomCode(code.value);
  if (roomCode.length < 4) {
    localError.value = "Введите код комнаты или вставьте ссылку";
    return;
  }
  emit("join", roomCode, clean);
}

function resumeRoom(room: MyRoom) {
  const clean = validateName();
  if (!clean) return;
  emit("join", room.code, clean);
}

async function copyPartyLink() {
  if (!partyLink.value) return;
  try {
    await navigator.clipboard.writeText(partyLink.value);
    partyCopied.value = true;
  } catch {
    partyCopied.value = false;
    localError.value = "Не удалось скопировать — выделите ссылку вручную";
  }
}

/*
 * Пати по игре: создаём постоянную комнату, выбираем игру и показываем
 * готовую ссылку, которую можно сразу отправить друзьям.
 */
async function createParty(game: Game) {
  const clean = validateName();
  if (!clean) return;
  partyBusyId.value = game.id;
  localError.value = "";
  partyCopied.value = false;
  try {
    const snap = await api.createRoom(clean, true);
    await api.changeGame(snap.room.code, game.id, snap.room.version, newCommandId());
    partyCode.value = snap.room.code;
    partyGameTitle.value = game.title;
    await copyPartyLink();
  } catch {
    localError.value = "Не удалось создать пати. Попробуйте ещё раз";
  } finally {
    partyBusyId.value = null;
  }
}

function openParty() {
  const clean = validateName();
  if (!clean || !partyCode.value) return;
  emit("join", partyCode.value, clean);
}
</script>

<template>
  <div class="home-shell">
    <header class="home-topbar">
      <GFlex
        alignItems="center"
        justifyContent="space-between"
        gap="spacing-3"
        wrap="wrap"
        :paddingInline="{ xs: 'spacing-4', m: 'spacing-6' }"
        paddingBlock="spacing-2"
        style="width: 100%; max-width: var(--app-content-width); min-height: var(--app-header-height); margin-inline: auto;"
      >
        <GFlex alignItems="center" gap="spacing-1" style="min-width: 0;">
          <span class="brand-mark" aria-hidden="true">Я</span>
          <GText variant="subheader-2">Игры</GText>
          <GText variant="body-1" color="secondary">Комнаты</GText>
        </GFlex>

        <GFlex alignItems="center" gap="spacing-2" style="min-width: 0;">
          <ThemeToggle />

          <GButton
            v-if="authEnabled && !currentUser"
            view="outlined"
            size="l"
            :href="loginUrl"
          >
            <GIcon name="person" :size="16" class="has-label" />
            Войти с Яндекс ID
          </GButton>

          <GFlex
            v-else-if="currentUser"
            alignItems="center"
            gap="spacing-2"
            style="min-width: 0;"
          >
            <span class="account-user">
              <GUser
                :avatar="{ imgUrl: currentUser.avatarUrl, text: accountInitials }"
                :name="currentUser.displayName"
                size="s"
              />
            </span>
            <GButton view="flat" size="m" @click="logout()">Выйти</GButton>
          </GFlex>
        </GFlex>
      </GFlex>
    </header>

    <GBox
      as="main"
      :paddingInline="{ xs: 'spacing-4', m: 'spacing-6' }"
      :paddingBlock="{ xs: 'spacing-8', m: 'spacing-10' }"
      style="width: 100%; max-width: var(--app-content-width); margin-inline: auto;"
    >
      <GFlex direction="column" gap="spacing-8">
        <GFlex direction="column" gap="spacing-2" style="max-width: 65ch;">
          <GText as="h1" variant="display-2">Во что играем?</GText>
          <GText as="p" variant="body-2" color="secondary">
            Создайте комнату, отправьте ссылку другу, выберите игру из каталога и начните сессию
            синхронно. При обрыве связи состояние восстановится автоматически.
          </GText>
        </GFlex>

        <GRow gap="spacing-4">
          <GCol :size="{ xs: 12, m: 6 }">
            <div class="action-card">
              <GCard size="m">
                <GFlex
                  direction="column"
                  gap="spacing-5"
                  :padding="{ xs: 'spacing-4', m: 'spacing-6' }"
                >
                  <GFlex direction="column" gap="spacing-1">
                    <GText as="h2" variant="header-1">Новая комната</GText>
                    <GText as="p" variant="body-1" color="secondary">
                      Вы станете хостом и сможете выбрать игру.
                    </GText>
                  </GFlex>

                  <GFlex
                    as="form"
                    direction="column"
                    gap="spacing-4"
                    @submit.prevent="handleCreate"
                  >
                    <GFlex as="label" direction="column" gap="spacing-1">
                      <GText as="span" variant="body-1" color="secondary">Ваше имя</GText>
                      <GTextInput
                        v-model="name"
                        size="l"
                        type="text"
                        placeholder="Например, Аня"
                        :disabled="loading"
                        :control-props="nameControlProps"
                      />
                    </GFlex>

                    <GCheckbox v-model="isPersistent" size="m" :disabled="loading">
                      Постоянная комната с сохранением прогресса
                    </GCheckbox>

                    <GButton
                      view="action"
                      size="l"
                      width="max"
                      type="submit"
                      :loading="loading"
                      :disabled="loading"
                      data-testid="create-room-btn"
                    >
                      Создать комнату
                    </GButton>
                  </GFlex>
                </GFlex>
              </GCard>
            </div>
          </GCol>

          <GCol :size="{ xs: 12, m: 6 }">
            <div class="action-card">
              <GCard size="m">
                <GFlex
                  direction="column"
                  gap="spacing-5"
                  :padding="{ xs: 'spacing-4', m: 'spacing-6' }"
                >
                  <GFlex direction="column" gap="spacing-1">
                    <GText as="h2" variant="header-1">Подключиться к другу</GText>
                    <GText as="p" variant="body-1" color="secondary">
                      Введите код из приглашения или вставьте ссылку.
                    </GText>
                  </GFlex>

                  <GFlex
                    as="form"
                    direction="column"
                    gap="spacing-4"
                    @submit.prevent="handleJoin"
                  >
                    <GFlex as="label" direction="column" gap="spacing-1">
                      <GText as="span" variant="body-1" color="secondary">
                        Код комнаты или ссылка
                      </GText>
                      <div class="code-input">
                        <GTextInput
                          :model-value="code"
                          size="l"
                          type="text"
                          placeholder="K7M2QX9P"
                          :disabled="loading"
                          :control-props="codeControlProps"
                          @update:model-value="onCodeInput"
                        />
                      </div>
                    </GFlex>

                    <GButton
                      view="outlined"
                      size="l"
                      width="max"
                      type="submit"
                      :loading="loading"
                      :disabled="loading"
                      data-testid="join-room-btn"
                    >
                      Войти в комнату
                    </GButton>

                    <GText variant="caption-2" color="hint">
                      Ссылка работает, если хост уже создал комнату.
                    </GText>
                  </GFlex>
                </GFlex>
              </GCard>
            </div>
          </GCol>
        </GRow>

        <GFlex v-if="games.length" direction="column" gap="spacing-3">
          <GFlex direction="column" gap="spacing-1">
            <GText as="h2" variant="header-1">Играть с пати</GText>
            <GText as="p" variant="body-1" color="secondary">
              Выберите игру — создадим комнату и скопируем ссылку для друзей.
            </GText>
          </GFlex>

          <GCard v-if="partyCode" size="m">
            <GFlex direction="column" gap="spacing-3" padding="spacing-4">
              <GText variant="subheader-2">Пати «{{ partyGameTitle }}» готова</GText>
              <GText variant="body-1" color="secondary">
                {{
                  partyCopied
                    ? "Ссылка скопирована — отправьте её друзьям."
                    : "Скопируйте ссылку и отправьте её друзьям."
                }}
              </GText>
              <a class="party-link" :href="partyLink" data-testid="party-link">{{ partyLink }}</a>
              <GFlex gap="spacing-2" wrap="wrap">
                <GButton view="outlined" size="m" @click="copyPartyLink">
                  {{ partyCopied ? "Скопировано" : "Скопировать ссылку" }}
                </GButton>
                <GButton view="action" size="m" @click="openParty">Войти в комнату</GButton>
              </GFlex>
            </GFlex>
          </GCard>

          <div class="party-grid">
            <GCard v-for="game in games" :key="game.id" size="m">
              <GFlex direction="column" gap="spacing-2" padding="spacing-3">
                <div class="party-cover">
                  <GameArtwork :game="game" />
                </div>
                <GText variant="subheader-2" class="party-title">{{ game.title }}</GText>
                <GButton
                  view="outlined"
                  size="m"
                  width="max"
                  :loading="partyBusyId === game.id"
                  :disabled="partyBusyId !== null"
                  :data-testid="`party-${game.id}`"
                  @click="createParty(game)"
                >
                  Создать пати
                </GButton>
              </GFlex>
            </GCard>
          </div>
        </GFlex>

        <GFlex v-if="myRooms.length" direction="column" gap="spacing-3">
          <GText as="h2" variant="header-1">Ваши комнаты</GText>
          <GRow gap="spacing-3">
            <GCol v-for="room in myRooms" :key="room.code" :size="{ xs: 12, m: 6 }">
              <GCard size="m">
                <GFlex direction="column" gap="spacing-2" padding="spacing-4">
                  <GText variant="subheader-2">
                    {{ room.gameTitle || `Комната ${room.code}` }}
                  </GText>
                  <GText variant="body-1" color="secondary">
                    #{{ room.code }} · {{ room.participants }} из {{ room.maxParticipants }}
                    <template v-if="room.isPersistent"> · постоянная</template>
                  </GText>
                  <GButton
                    view="outlined"
                    size="m"
                    :data-testid="`resume-${room.code}`"
                    @click="resumeRoom(room)"
                  >
                    Вернуться
                  </GButton>
                </GFlex>
              </GCard>
            </GCol>
          </GRow>
        </GFlex>

        <GAlert
          v-if="localError || error || authError"
          theme="danger"
          view="filled"
          corners="rounded"
          :message="localError || error || authError || ''"
          role="alert"
        />

        <div>
          <GDivider />
          <GBox paddingBlockStart="spacing-4">
            <GText variant="body-1" color="secondary">
              Второго участника для проверки открывайте в окне Инкогнито или другом профиле браузера.
            </GText>
          </GBox>
        </div>
      </GFlex>
    </GBox>
  </div>
</template>

<style scoped>
.home-shell {
  position: relative;
  min-height: 100dvh;
  display: flex;
  flex-direction: column;
  background: var(--app-surface-muted);
}

.home-topbar {
  position: relative;
  z-index: 2;
  border-block-end: 1px solid var(--app-border);
  background: var(--app-surface);
}

.brand-mark {
  width: 28px;
  height: 28px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--brand-yandex-red);
  font-family: var(--g-font-family-sans);
  font-size: 28px;
  font-weight: 700;
  line-height: 1;
  letter-spacing: -0.06em;
  flex-shrink: 0;
  user-select: none;
}

.account-user {
  display: inline-block;
  max-width: 180px;
  min-width: 0;
  overflow: hidden;
  vertical-align: middle;
}

.action-card {
  min-width: 0;
  height: 100%;
  --g-card-background-color: var(--app-surface);
  --g-card-border-color: var(--app-border);
  --g-card-border-width: 1px;
  --g-card-border-radius: var(--g-border-radius-l);
}

.action-card :deep(.g-card) {
  height: 100%;
}

.code-input :deep(input) {
  font-family: var(--g-font-family-monospace);
  letter-spacing: 0.02em;
}

.party-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
  gap: var(--g-spacing-3);
}

.party-cover {
  width: 100%;
  aspect-ratio: 1 / 1;
  overflow: hidden;
  border-radius: var(--g-border-radius-m);
  background: var(--g-color-base-generic);
}

.party-title {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.party-link {
  display: inline-block;
  max-width: 100%;
  overflow-wrap: anywhere;
  font-family: var(--g-font-family-monospace);
  color: var(--g-color-text-link);
}

.party-link:hover {
  color: var(--g-color-text-link-hover);
}

@media (max-width: 640px) {
  .account-user :deep(.g-user__info) {
    display: none;
  }
}
</style>
