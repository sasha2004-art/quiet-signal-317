<script setup lang="ts">
import { computed, ref, watch, nextTick } from "vue";
import type { ChatMessage } from "../api/types";
import GBox from "./gravity/GBox.vue";
import GButton from "./gravity/GButton.vue";
import GCard from "./gravity/GCard.vue";
import GDivider from "./gravity/GDivider.vue";
import GFlex from "./gravity/GFlex.vue";
import GIcon from "./gravity/GIcon.vue";
import GLabel from "./gravity/GLabel.vue";
import GText from "./gravity/GText.vue";
import GTextInput from "./gravity/GTextInput.vue";

const props = defineProps<{
  messages: ChatMessage[];
  currentPid: string;
}>();

const emit = defineEmits<{
  (e: "send", text: string): void;
}>();

const text = ref("");
const messagesContainer = ref<HTMLDivElement | null>(null);

const controlProps = computed(() => ({
  maxLength: 300,
  autoComplete: "off",
}));

function handleSend() {
  const val = text.value.trim();
  if (!val) return;
  emit("send", val);
  text.value = "";
}

function scrollToBottom() {
  nextTick(() => {
    if (messagesContainer.value) {
      messagesContainer.value.scrollTop = messagesContainer.value.scrollHeight;
    }
  });
}

watch(
  () => props.messages.length,
  () => {
    scrollToBottom();
  },
  { immediate: true }
);

function messageStyle(msg: ChatMessage) {
  const isSelf = msg.pid === props.currentPid;
  return {
    maxWidth: "88%",
    alignSelf: isSelf ? "flex-end" : "flex-start",
    "--g-card-background-color": isSelf
      ? "var(--g-color-base-selection)"
      : "var(--app-surface)",
    "--g-card-border-color": isSelf ? "var(--g-color-line-brand)" : "var(--app-border)",
    "--g-card-border-radius": "var(--g-border-radius-l)",
  };
}

function formatTime(tsStr: string): string {
  try {
    const d = new Date(tsStr);
    return d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
  } catch {
    return "";
  }
}
</script>

<template>
  <GFlex
    direction="column"
    height="100%"
    style="min-height: 0; background: var(--app-surface);"
  >
    <GFlex
      alignItems="center"
      justifyContent="space-between"
      paddingBlock="spacing-4"
      paddingInline="spacing-5"
    >
      <GFlex alignItems="center" gap="spacing-2">
        <GText as="h2" variant="subheader-2">Чат лобби</GText>
        <GLabel theme="normal" size="xs">{{ messages.length }}</GLabel>
      </GFlex>
    </GFlex>

    <GDivider />

    <div ref="messagesContainer" class="chat-panel__messages">
      <GBox
        v-if="messages.length === 0"
        textAlign="center"
        style="margin: auto; max-width: 30ch;"
      >
        <GText variant="body-1" color="hint">Сообщений нет. Напишите первое!</GText>
      </GBox>

      <GCard
        v-for="msg in messages"
        :key="msg.id"
        view="outlined"
        size="m"
        :style="messageStyle(msg)"
      >
        <GFlex
          direction="column"
          gap="spacing-half"
          paddingBlock="spacing-2"
          paddingInline="spacing-3"
        >
          <GFlex alignItems="baseline" justifyContent="space-between" gap="spacing-2">
            <GText variant="caption-2" color="secondary">{{ msg.senderName }}</GText>
            <GText variant="caption-2" color="hint">{{ formatTime(msg.ts) }}</GText>
          </GFlex>
          <GBox style="word-break: break-word;">
            <GText variant="body-1">{{ msg.text }}</GText>
          </GBox>
        </GFlex>
      </GCard>
    </div>

    <GDivider />

    <GFlex
      as="form"
      alignItems="center"
      gap="spacing-2"
      paddingBlock="spacing-3"
      paddingInline="spacing-4"
      style="background: var(--app-surface); flex-shrink: 0;"
      @submit.prevent="handleSend"
    >
      <GBox :flexGrow="1" style="min-width: 0;">
        <GTextInput
          v-model="text"
          size="l"
          type="text"
          placeholder="Сообщение…"
          :control-props="controlProps"
        />
      </GBox>
      <GButton
        view="action"
        size="l"
        type="submit"
        :disabled="!text.trim()"
        aria-label="Отправить сообщение"
      >
        <GIcon name="paper-plane" :size="16" />
      </GButton>
    </GFlex>
  </GFlex>
</template>

<style scoped>
.chat-panel__messages {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: var(--g-spacing-4) var(--g-spacing-5);
  display: flex;
  flex-direction: column;
  gap: var(--g-spacing-2);
  background: var(--app-surface-muted);
}

@media (max-width: 640px) {
  .chat-panel__messages {
    padding-inline: var(--g-spacing-4);
  }
}
</style>
