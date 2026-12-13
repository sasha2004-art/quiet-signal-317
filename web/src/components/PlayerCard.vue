<script setup lang="ts">
import { computed, ref, watch } from "vue";
import type { Participant } from "../api/types";
import { formatGameTime } from "../composables/useGameTimer";
import GAvatar from "./gravity/GAvatar.vue";
import GBox from "./gravity/GBox.vue";
import GButton from "./gravity/GButton.vue";
import GFlex from "./gravity/GFlex.vue";
import GIcon from "./gravity/GIcon.vue";
import GLabel from "./gravity/GLabel.vue";
import GText from "./gravity/GText.vue";

const props = defineProps<{
  participant: Participant;
  roomCode: string;
  isSelf: boolean;
  isHost: boolean;
  canModerate?: boolean;
}>();

const emit = defineEmits<{
  (e: "moderate"): void;
}>();

const statusLabel = computed(() => {
  if (props.participant.status === "lost") return "Нет связи";
  if (props.participant.inGame) return "В игре";
  return props.participant.ready ? "Готов" : "В сети";
});

const statusTheme = computed(() => {
  if (props.participant.status === "lost") return "danger" as const;
  if (props.participant.inGame) return "info" as const;
  return props.participant.ready ? ("success" as const) : ("normal" as const);
});

const initials = computed(() => {
  const parts = props.participant.name.split(/\s+/).filter(Boolean).slice(0, 2);
  const value = parts.map((part) => part[0]?.toUpperCase() ?? "").join("");
  return value || "?";
});

const gameTimerFormatted = computed(() => {
  if (props.participant.inGame && props.participant.gameTime && props.participant.gameTime > 0) {
    return formatGameTime(props.participant.gameTime);
  }
  return null;
});

const photoFailed = ref(false);

watch(
  () => props.participant.avatarUrl,
  () => {
    photoFailed.value = false;
  }
);
</script>

<template>
  <GFlex
    alignItems="center"
    gap="spacing-2"
    paddingBlock="spacing-1"
    :data-testid="`participant-${participant.pid}`"
    :aria-label="`${participant.name}: ${statusLabel}`"
    style="min-width: 0;"
  >
    <GBox
      :width="42"
      :height="42"
      borderRadius="50%"
      overflow="hidden"
      style="flex-shrink: 0;"
    >
      <img
        v-if="participant.avatarUrl && !photoFailed"
        class="player-card__photo"
        :src="participant.avatarUrl"
        :alt="participant.name"
        @error="photoFailed = true"
      />
      <GAvatar v-else :text="initials" size="l" theme="normal" view="filled" />
    </GBox>

    <GFlex direction="column" gap="spacing-half" style="min-width: 0;">
      <GFlex alignItems="center" gap="spacing-1" style="min-width: 0;">
        <GBox maxInlineSize="132px" overflow="hidden" style="min-width: 0;">
          <GText variant="subheader-2" ellipsis>{{ participant.name }}</GText>
        </GBox>

        <GLabel v-if="isSelf" theme="normal" size="2xs">вы</GLabel>
        <span v-if="isHost" data-testid="host-badge">
          <GLabel theme="warning" size="2xs">Хост</GLabel>
        </span>
      </GFlex>

      <GFlex alignItems="center" gap="spacing-1" wrap="wrap">
        <GLabel :theme="statusTheme" size="xs">{{ statusLabel }}</GLabel>
        <GFlex v-if="gameTimerFormatted" alignItems="center" gap="spacing-half">
          <GIcon name="clock" :size="14" />
          <GText variant="caption-2" color="secondary">{{ gameTimerFormatted }}</GText>
        </GFlex>
      </GFlex>
    </GFlex>

    <GButton
      v-if="canModerate"
      view="flat"
      size="s"
      data-testid="player-actions"
      :title="`Действия: ${participant.name}`"
      :aria-label="`Действия: ${participant.name}`"
      @click="emit('moderate')"
    >
      <GIcon name="bars" :size="14" />
    </GButton>
  </GFlex>
</template>

<style scoped>
.player-card__photo {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
</style>
