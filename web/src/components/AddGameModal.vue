<script setup lang="ts">
import { computed, ref } from "vue";
import GButton from "./gravity/GButton.vue";
import GFlex from "./gravity/GFlex.vue";
import GModal from "./gravity/GModal.vue";
import GText from "./gravity/GText.vue";
import GTextInput from "./gravity/GTextInput.vue";

const emit = defineEmits<{
  (e: "add", urlOrAppId: string, title?: string): void;
  (e: "close"): void;
}>();

const urlOrAppId = ref("");
const title = ref("");

const linkControlProps = computed(() => ({
  autoComplete: "off",
  inputMode: "url",
}));

const titleControlProps = computed(() => ({
  autoComplete: "off",
  maxLength: 80,
}));

function handleAdd() {
  const val = urlOrAppId.value.trim();
  if (!val) return;
  emit("add", val, title.value.trim() || undefined);
  emit("close");
}
</script>

<template>
  <GModal
    :open="true"
    caption="Добавить игру"
    max-width="s"
    aria-label="Добавить игру"
    @close="emit('close')"
  >
    <GText as="p" variant="body-1" color="secondary">
      Вставьте ссылку или ID игры из Яндекс Игр. Название можно не указывать.
    </GText>

    <GFlex
      id="add-game-form"
      as="form"
      direction="column"
      gap="spacing-4"
      @submit.prevent="handleAdd"
    >
      <GFlex as="label" direction="column" gap="spacing-1">
        <GText as="span" variant="body-1" color="secondary">Ссылка или ID игры</GText>
        <GTextInput
          v-model="urlOrAppId"
          size="l"
          type="text"
          placeholder="https://yandex.ru/games/app/184531"
          :control-props="linkControlProps"
          required
        />
      </GFlex>

      <GFlex as="label" direction="column" gap="spacing-1">
        <GText as="span" variant="body-1" color="secondary">Своё название</GText>
        <GTextInput
          v-model="title"
          size="l"
          type="text"
          placeholder="Определится автоматически"
          :control-props="titleControlProps"
        />
      </GFlex>
    </GFlex>

    <template #footer>
      <GButton view="normal" size="l" type="button" @click="emit('close')">Отмена</GButton>
      <GButton
        view="action"
        size="l"
        type="submit"
        form="add-game-form"
        :disabled="!urlOrAppId.trim()"
      >
        Добавить в каталог
      </GButton>
    </template>
  </GModal>
</template>

<style scoped>
</style>
