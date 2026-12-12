<script setup lang="ts">
const appName = "Во что играем?";
</script>

<template>
  <main class="home">
    <p class="eyebrow">Яндекс Игры · комната</p>
    <h1>{{ appName }}</h1>
    <p class="lead">
      Соберите комнату и запустите одну игру вдвоём. Если связь оборвётся — состояние
      восстановится само.
    </p>

    <div class="panel">
      <label class="field">
        <span>Ваше имя</span>
        <input type="text" placeholder="Аня" maxlength="24" disabled />
      </label>
      <button class="cta" type="button" disabled>Создать комнату</button>
      <p class="hint">Скелет готов. Лобби и SSE — следующие задачи Phase 1–3.</p>
    </div>
  </main>
</template>

<style scoped>
.home {
  max-width: 720px;
  margin: 0 auto;
  padding: 96px 32px 64px;
}

.eyebrow {
  margin: 0 0 var(--s-2);
  color: var(--muted);
  font-size: 12px;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

h1 {
  margin: 0 0 var(--s-4);
  font-size: 40px;
  line-height: 1.1;
}

.lead {
  margin: 0 0 var(--s-6);
  max-width: 52ch;
  color: var(--muted);
}

.panel {
  display: grid;
  gap: var(--s-4);
  padding: var(--s-5);
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--r-lg);
}

.field {
  display: grid;
  gap: var(--s-2);
  font-size: 14px;
  color: var(--muted);
}

.field input {
  height: 44px;
  padding: 0 12px;
  background: var(--bg);
  border: 1px solid var(--border);
  border-radius: var(--r-md);
  color: var(--text);
}

.cta {
  height: 44px;
  border: 0;
  border-radius: var(--r-md);
  background: var(--accent);
  color: var(--accent-ink);
  font-weight: 600;
}

.cta:disabled {
  opacity: 0.5;
}

.hint {
  margin: 0;
  color: var(--faint);
  font-size: 12px;
}
</style>
