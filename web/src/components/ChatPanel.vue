<script setup lang="ts">
import { ref, watch, nextTick } from "vue";
import type { ChatMessage } from "../api/types";

const props = defineProps<{
  messages: ChatMessage[];
  currentPid: string;
}>();

const emit = defineEmits<{
  (e: "send", text: string): void;
}>();

const text = ref("");
const messagesContainer = ref<HTMLDivElement | null>(null);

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

watch(() => props.messages.length, () => {
  scrollToBottom();
}, { immediate: true });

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
  <div class="metro-chat-card">
    <header class="metro-chat-header">
      <div class="header-title">
        <span class="chat-icon">💬</span>
        <h3>ЧАТ ЛОББИ</h3>
      </div>
      <span class="chat-count-pill">{{ messages.length }}</span>
    </header>

    <div ref="messagesContainer" class="messages-list">
      <div v-if="messages.length === 0" class="empty-chat">
        Сообщений нет. Напишите первое!
      </div>
      <div
        v-for="msg in messages"
        :key="msg.id"
        class="chat-bubble"
        :class="{ 'self-msg': msg.pid === currentPid }"
      >
        <div class="msg-meta">
          <span class="sender-name">{{ msg.senderName }}</span>
          <span class="msg-time">{{ formatTime(msg.ts) }}</span>
        </div>
        <div class="msg-text">{{ msg.text }}</div>
      </div>
    </div>

    <form class="chat-input-form" @submit.prevent="handleSend">
      <input
        v-model="text"
        type="text"
        placeholder="Сообщение…"
        class="metro-input"
        maxlength="300"
      />
      <button type="submit" class="metro-send-btn" :disabled="!text.trim()">
        ➔
      </button>
    </form>
  </div>
</template>

<style scoped>
.metro-chat-card {
  display: flex;
  flex-direction: column;
  height: 100%;
  width: 100%;
  background: rgba(255, 253, 247, 0.98);
  backdrop-filter: blur(10px);
  border: 4px solid var(--ink-black);
  border-radius: 26px;
  box-shadow: 0 10px 0 var(--ink-black), inset 0 3px 0 #fff;
  overflow: hidden;
}

.metro-chat-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
  background: linear-gradient(180deg, #ffe853 0%, #ffb800 100%);
  color: var(--ink-black);
  border-bottom: 3.5px solid var(--ink-black);
}

.header-title {
  display: flex;
  align-items: center;
  gap: 8px;
}

.header-title h3 {
  font-size: 14px;
  font-weight: 900;
  letter-spacing: 0.05em;
  margin: 0;
  color: var(--ink-black);
}

.chat-count-pill {
  background: var(--ink-black);
  color: #fff;
  font-size: 11px;
  font-weight: 900;
  padding: 2px 10px;
  border-radius: var(--r-pill);
  border: 2px solid #fff;
}

.messages-list {
  flex: 1;
  overflow-y: auto;
  padding: 12px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  background: #f7f3e9;
}

.empty-chat {
  color: #777;
  font-size: 12px;
  font-weight: 700;
  text-align: center;
  margin: auto;
}

.chat-bubble {
  display: flex;
  flex-direction: column;
  align-self: flex-start;
  max-width: 88%;
  background: #ffffff;
  border: 2.5px solid var(--ink-black);
  border-radius: 14px;
  padding: 8px 12px;
  box-shadow: 0 3.5px 0 var(--ink-black);
}

.chat-bubble.self-msg {
  align-self: flex-end;
  background: #d0f8ff;
  border-color: var(--ink-black);
}

.msg-meta {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  font-size: 11px;
  margin-bottom: 2px;
}

.sender-name {
  font-weight: 900;
  color: #0081cb;
  text-transform: uppercase;
}

.self-msg .sender-name {
  color: #2e7d32;
}

.msg-time {
  color: #777;
  font-weight: 700;
  font-size: 10px;
}

.msg-text {
  font-size: 13px;
  font-weight: 700;
  color: var(--ink-black);
  word-break: break-word;
}

.chat-input-form {
  display: flex;
  gap: 8px;
  padding: 12px;
  background: #fffdf5;
  border-top: 3.5px solid var(--ink-black);
}

.metro-input {
  flex: 1;
  background: #fff;
  border: 2.5px solid var(--ink-black);
  border-radius: 14px;
  padding: 8px 12px;
  color: var(--ink-black);
  font-size: 13px;
  font-weight: 800;
  outline: none;
}

.metro-input:focus {
  box-shadow: 0 3px 0 var(--ink-black);
}

.metro-send-btn {
  background: linear-gradient(180deg, #3df24f 0%, #16bf27 100%);
  color: #fff;
  text-shadow: 0 1px 0 rgba(0, 0, 0, 0.4);
  border: 2.5px solid var(--ink-black);
  border-radius: 14px;
  padding: 6px 16px;
  font-weight: 900;
  font-size: 15px;
  cursor: pointer;
  box-shadow: 0 3.5px 0 var(--ink-black);
  transition: transform 0.2s;
}

.metro-send-btn:hover:not(:disabled) {
  transform: translateY(-2px);
}

.metro-send-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
</style>
