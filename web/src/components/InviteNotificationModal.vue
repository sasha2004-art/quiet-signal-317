<script setup lang="ts">
import GButton from "./gravity/GButton.vue";
import GModal from "./gravity/GModal.vue";
import GText from "./gravity/GText.vue";

defineProps<{
  fromName: string;
  roomCode: string;
}>();

const emit = defineEmits<{
  (e: "accept", roomCode: string): void;
  (e: "reject"): void;
}>();
</script>

<template>
  <GModal
    :open="true"
    caption="Приглашение в комнату"
    max-width="s"
    aria-label="Приглашение в комнату"
    @close="emit('reject')"
  >
    <GText as="p" variant="body-2">
      {{ `Игрок ${fromName} приглашает вас присоединиться к комнате #${roomCode}.` }}
    </GText>

    <template #footer>
      <GButton view="normal" size="l" type="button" @click="emit('reject')">
        Отклонить
      </GButton>
      <GButton view="action" size="l" type="button" @click="emit('accept', roomCode)">
        Принять и войти
      </GButton>
    </template>
  </GModal>
</template>
