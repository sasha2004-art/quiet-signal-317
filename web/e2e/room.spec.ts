import { expect, test, type Browser, type BrowserContext, type Page } from "@playwright/test";

async function newPage(browser: Browser): Promise<{ context: BrowserContext; page: Page }> {
  const context = await browser.newContext();
  const page = await context.newPage();
  return { context, page };
}

async function createRoom(page: Page): Promise<string> {
  await page.goto("/");
  await page.getByTestId("name-input").fill("Аня");
  await page.getByTestId("create-room-btn").click();
  const badge = await page.getByTestId("room-code").innerText();
  const code = badge.replace("ROOM #", "").trim();
  expect(code).toMatch(/^[A-Z0-9]{8}$/);
  return code;
}

async function joinRoom(page: Page, code: string, name: string) {
  await page.goto(`/?room=${code}`);
  await page.getByTestId("name-input").fill(name);
  await page.getByTestId("join-room-btn").click();
  await expect(page.getByTestId("room-code")).toContainText(code);
}

test("create → join → game → ready → launch, F5 сохраняет состояние", async ({ browser }) => {
  const host = await newPage(browser);
  const guest = await newPage(browser);
  try {
    const code = await createRoom(host.page);
    await joinRoom(guest.page, code, "Боря");

    await expect(host.page.locator('[data-testid^="participant-"]')).toHaveCount(2);
    await expect(guest.page.locator('[data-testid^="participant-"]')).toHaveCount(2);
    await expect(host.page.getByTestId("host-badge")).toHaveCount(1);

    await host.page.getByTestId("game-card-dark-lands").click();
    await expect(host.page.getByTestId("game-card-dark-lands")).toHaveAttribute("data-pos", "0");

    await host.page.getByTestId("ready-btn").click();
    await guest.page.getByTestId("ready-btn").click();
    await expect(host.page.getByTestId("launch-btn")).toBeEnabled();

    const popupPromise = host.page.waitForEvent("popup", { timeout: 5000 }).catch(() => null);
    await host.page.getByTestId("launch-btn").click();
    const popup = await popupPromise;
    await popup?.close();

    await expect(host.page.getByTestId("game-overlay")).toBeVisible();
    await expect(host.page.getByTestId("game-embed-fallback")).toBeVisible();
    await host.page.getByTestId("game-overlay-close").click();
    await expect(host.page.getByTestId("game-overlay")).toHaveCount(0);

    await expect(host.page.getByTestId("launched-banner")).toBeVisible();
    await expect(guest.page.getByTestId("launched-banner")).toBeVisible();

    // «Продолжить» без оверлея должен вернуть в игру и запустить таймер.
    await host.page
      .getByTestId("launched-banner")
      .getByRole("button", { name: "Продолжить" })
      .click();
    await expect(host.page.getByTestId("game-overlay")).toBeVisible();
    const overlayTimer = host.page.getByTestId("overlay-timer");
    const timerBefore = await overlayTimer.innerText();
    await expect(overlayTimer).not.toHaveText(timerBefore, { timeout: 5000 });

    await guest.page.reload();
    await expect(guest.page.getByTestId("room-code")).toContainText(code);
    await expect(guest.page.getByTestId("launched-banner")).toBeVisible();
    await expect(guest.page.locator('[data-testid^="participant-"]')).toHaveCount(2);
  } finally {
    await host.context.close();
    await guest.context.close();
  }
});

test("смена игры после запуска сбрасывает launch", async ({ browser }) => {
  const host = await newPage(browser);
  const guest = await newPage(browser);
  try {
    const code = await createRoom(host.page);
    await joinRoom(guest.page, code, "Боря");
    await host.page.getByTestId("game-card-dark-lands").click();
    await expect(host.page.getByTestId("game-card-dark-lands")).toHaveAttribute("data-pos", "0");
    await host.page.getByTestId("ready-btn").click();
    await guest.page.getByTestId("ready-btn").click();
    await expect(host.page.getByTestId("launch-btn")).toBeEnabled();
    const popupPromise = host.page.waitForEvent("popup", { timeout: 5000 }).catch(() => null);
    await host.page.getByTestId("launch-btn").click();
    const popup = await popupPromise;
    await popup?.close();

    await expect(host.page.getByTestId("game-overlay")).toBeVisible();
    await expect(host.page.getByTestId("game-embed-fallback")).toBeVisible();
    await host.page.getByTestId("game-overlay-close").click();
    await expect(host.page.getByTestId("game-overlay")).toHaveCount(0);

    await expect(guest.page.getByTestId("launched-banner")).toBeVisible();

    await host.page.getByTestId("game-card-battle-arena").click();
    await expect(host.page.getByTestId("game-card-battle-arena")).toHaveAttribute("data-pos", "0");
    await expect(host.page.getByTestId("launched-banner")).toHaveCount(0);
    await expect(guest.page.getByTestId("launched-banner")).toHaveCount(0);
    await expect(host.page.getByTestId("launch-btn")).toBeDisabled();
  } finally {
    await host.context.close();
    await guest.context.close();
  }
});

test("уход хоста передаёт роль гостю", async ({ browser }) => {
  const host = await newPage(browser);
  const guest = await newPage(browser);
  try {
    const code = await createRoom(host.page);
    await joinRoom(guest.page, code, "Боря");
    await expect(host.page.locator('[data-testid^="participant-"]')).toHaveCount(2);

    await host.page.getByRole("button", { name: "Выйти" }).click();
    await expect(guest.page.getByText("Вы стали хостом")).toBeVisible();
    await expect(guest.page.locator('[data-testid^="participant-"]')).toHaveCount(1);

    await guest.page.getByTestId("game-card-dark-lands").click();
    await expect(guest.page.getByTestId("game-card-dark-lands")).toHaveAttribute("data-pos", "0");
  } finally {
    await host.context.close();
    await guest.context.close();
  }
});

test("оффлайн → онлайн восстанавливает SSE", async ({ browser }) => {
  const host = await newPage(browser);
  const guest = await newPage(browser);
  try {
    const code = await createRoom(host.page);
    await joinRoom(guest.page, code, "Боря");
    await expect(host.page.locator('[data-testid^="participant-"]')).toHaveCount(2);

    await guest.context.setOffline(true);
    await expect(guest.page.getByTestId("connection-banner")).toContainText("Соединение потеряно", {
      timeout: 10_000,
    });

    await guest.context.setOffline(false);
    await expect(guest.page.getByTestId("connection-banner")).toContainText("Восстановлено за", {
      timeout: 15_000,
    });
    await expect(guest.page.locator('[data-testid^="participant-"]')).toHaveCount(2);
  } finally {
    await host.context.close();
    await guest.context.close();
  }
});

test("оверлей гостя не закрывается сам, пауза его не размонтирует", async ({ browser }) => {
  const host = await newPage(browser);
  const guest = await newPage(browser);
  try {
    const code = await createRoom(host.page);
    await joinRoom(guest.page, code, "Боря");
    await host.page.getByTestId("game-card-dark-lands").click();
    await host.page.getByTestId("ready-btn").click();
    await guest.page.getByTestId("ready-btn").click();
    await expect(host.page.getByTestId("launch-btn")).toBeEnabled();

    const popupPromise = host.page.waitForEvent("popup", { timeout: 5000 }).catch(() => null);
    await host.page.getByTestId("launch-btn").click();
    const popup = await popupPromise;
    await popup?.close();

    // Баг, который ловим: game_time_updated с inGame=false закрывал оверлей гостя.
    await expect(guest.page.getByTestId("game-overlay")).toBeVisible({ timeout: 10_000 });
    await expect(guest.page.getByTestId("game-embed-fallback")).toBeVisible();
    await guest.page.waitForTimeout(6000);
    await expect(guest.page.getByTestId("game-overlay")).toBeVisible();

    await guest.page.getByTestId("game-overlay").getByRole("button", { name: /Пауза/ }).click();
    await expect(
      guest.page.getByTestId("game-overlay").getByRole("button", { name: /Продолжить/ })
    ).toBeVisible();
    await expect(guest.page.getByTestId("game-overlay")).toBeVisible();
  } finally {
    await host.context.close();
    await guest.context.close();
  }
});

test("recoveryMs: 3 замера восстановления SSE", async ({ browser }) => {
  const host = await newPage(browser);
  const guest = await newPage(browser);
  const runs: number[] = [];
  try {
    const code = await createRoom(host.page);
    await joinRoom(guest.page, code, "Боря");
    await expect(host.page.locator('[data-testid^="participant-"]')).toHaveCount(2);

    for (let i = 0; i < 3; i++) {
      await guest.context.setOffline(true);
      await expect(guest.page.getByTestId("connection-banner")).toContainText(
        "Соединение потеряно",
        { timeout: 10_000 }
      );
      await guest.page.waitForTimeout(500);
      await guest.context.setOffline(false);

      const banner = guest.page.getByTestId("connection-banner");
      await expect(banner).toContainText("Восстановлено за", { timeout: 15_000 });
      const text = await banner.innerText();
      const match = text.match(/Восстановлено за (\d+) мс/);
      if (match?.[1]) runs.push(Number(match[1]));

      // Ждём, пока баннер исчезнет, прежде чем рвать связь снова.
      await expect(banner).toHaveCount(0, { timeout: 10_000 });
    }
  } finally {
    await host.context.close();
    await guest.context.close();
  }

  console.log(`RECOVERY_MS=${runs.join(",")}`);
  expect(runs).toHaveLength(3);
  expect(Math.max(...runs)).toBeLessThan(5000);
});

test("хост освобождает место потерявшего связь", async ({ browser }) => {
  const host = await newPage(browser);
  const guest = await newPage(browser);
  try {
    const code = await createRoom(host.page);
    await joinRoom(guest.page, code, "Боря");
    await expect(host.page.locator('[data-testid^="participant-"]')).toHaveCount(2);

    await guest.context.close();

    const guestCard = host.page
      .locator('[data-testid^="participant-"]')
      .filter({ hasText: "Боря" });
    const actions = guestCard.getByTestId("player-actions");
    await expect(actions).toBeVisible({ timeout: 15_000 });
    await actions.click();
    await host.page.getByTestId("moderate-kick").click();
    await expect(host.page.locator('[data-testid^="participant-"]')).toHaveCount(1);
  } finally {
    await host.context.close();
    await guest.context.close();
  }
});

test("хост кикает участника в сети", async ({ browser }) => {
  const host = await newPage(browser);
  const guest = await newPage(browser);
  try {
    const code = await createRoom(host.page);
    await joinRoom(guest.page, code, "Боря");
    await expect(host.page.locator('[data-testid^="participant-"]')).toHaveCount(2);

    const guestCard = host.page
      .locator('[data-testid^="participant-"]')
      .filter({ hasText: "Боря" });
    await guestCard.getByTestId("player-actions").click();
    await host.page.getByTestId("moderate-kick").click();

    await expect(host.page.locator('[data-testid^="participant-"]')).toHaveCount(1);
    // Кикнутый клиент получает participant_left и возвращается на главную.
    await expect(guest.page.getByText("Вас удалили из комнаты")).toBeVisible();
    await expect(guest.page.getByTestId("name-input")).toBeVisible();
  } finally {
    await host.context.close();
    await guest.context.close();
  }
});

test("хост передаёт роль другому участнику", async ({ browser }) => {
  const host = await newPage(browser);
  const guest = await newPage(browser);
  try {
    const code = await createRoom(host.page);
    await joinRoom(guest.page, code, "Боря");
    await expect(host.page.getByTestId("host-badge")).toHaveCount(1);

    const guestCard = host.page
      .locator('[data-testid^="participant-"]')
      .filter({ hasText: "Боря" });
    await guestCard.getByTestId("player-actions").click();
    await host.page.getByTestId("moderate-transfer").click();

    await expect(
      host.page
        .locator('[data-testid^="participant-"]')
        .filter({ hasText: "Боря" })
        .getByTestId("host-badge")
    ).toBeVisible();
    await expect(guest.page.getByTestId("host-badge")).toHaveCount(1);

    // Новый хост может вернуть роль обратно.
    const hostCard = guest.page
      .locator('[data-testid^="participant-"]')
      .filter({ hasText: "Аня" });
    await hostCard.getByTestId("player-actions").click();
    await guest.page.getByTestId("moderate-transfer").click();
    await expect(
      guest.page
        .locator('[data-testid^="participant-"]')
        .filter({ hasText: "Аня" })
        .getByTestId("host-badge")
    ).toBeVisible();
  } finally {
    await host.context.close();
    await guest.context.close();
  }
});

test("игра из каталога открывается в новой вкладке", async ({ browser }) => {
  const host = await newPage(browser);
  const guest = await newPage(browser);
  try {
    const code = await createRoom(host.page);
    await joinRoom(guest.page, code, "Боря");
    await host.page.getByTestId("game-card-dark-lands").click();
    await host.page.getByTestId("ready-btn").click();
    await guest.page.getByTestId("ready-btn").click();
    await expect(host.page.getByTestId("launch-btn")).toBeEnabled();
    await host.page.getByTestId("launch-btn").click();

    const fallback = host.page.getByTestId("game-embed-fallback");
    await expect(fallback).toBeVisible({ timeout: 15_000 });
    const popupPromise = host.page.waitForEvent("popup", { timeout: 15_000 });
    await fallback.getByRole("button", { name: /Открыть игру/ }).click();
    const popup = await popupPromise;
    await popup.waitForURL(/yandex\.ru\/games\/app\//, { timeout: 20_000 });
    await popup.close();
  } finally {
    await host.context.close();
    await guest.context.close();
  }
});

test("гость голосует, голос виден хосту и переживает листание карточек", async ({ browser }) => {
  const host = await newPage(browser);
  const guest = await newPage(browser);
  try {
    const code = await createRoom(host.page);
    await joinRoom(guest.page, code, "Боря");
    await host.page.getByTestId("game-card-dark-lands").click();
    await expect(host.page.getByTestId("game-card-dark-lands")).toHaveAttribute("data-pos", "0");

    const voteButton = guest.page.getByTestId("vote-dark-lands");
    await expect(voteButton).toBeVisible({ timeout: 10_000 });
    await voteButton.click();
    await expect(voteButton).toContainText("Мой голос");
    await expect(host.page.getByTestId("votes-dark-lands")).toContainText("1 голос");

    // Хост листает колоду: смена активной игры не должна стирать голос.
    await host.page.getByTestId("game-card-battle-arena").click();
    await expect(host.page.getByTestId("game-card-battle-arena")).toHaveAttribute("data-pos", "0");
    await expect(host.page.getByTestId("votes-dark-lands")).toContainText("1 голос");
    await expect(guest.page.getByTestId("votes-dark-lands")).toContainText("1 голос");
    await expect(guest.page.getByTestId("vote-battle-arena")).toBeVisible();
  } finally {
    await host.context.close();
    await guest.context.close();
  }
});

test("игрок без связи не блокирует запуск и возвращается в игру", async ({ browser }) => {
  const host = await newPage(browser);
  const quiet = await newPage(browser);
  const player = await newPage(browser);
  try {
    const code = await createRoom(host.page);
    await joinRoom(quiet.page, code, "Боря");
    await joinRoom(player.page, code, "Вера");
    await expect(host.page.locator('[data-testid^="participant-"]')).toHaveCount(3);

    await host.page.getByTestId("game-card-dark-lands").click();
    await expect(host.page.getByTestId("game-card-dark-lands")).toHaveAttribute("data-pos", "0");

    for (const page of [host.page, quiet.page, player.page]) {
      await page.getByTestId("ready-btn").click();
    }
    await expect(host.page.getByTestId("launch-btn")).toBeEnabled();

    // Боря пропал из сети: его неготовность больше не блокирует запуск.
    await quiet.context.setOffline(true);
    const quietCard = host.page
      .locator('[data-testid^="participant-"]')
      .filter({ hasText: "Боря" });
    await expect(quietCard).toHaveAttribute("aria-label", /Нет связи/, { timeout: 15_000 });
    await expect(host.page.getByTestId("launch-btn")).toBeEnabled();

    const popupPromise = host.page.waitForEvent("popup", { timeout: 5000 }).catch(() => null);
    await host.page.getByTestId("launch-btn").click();
    const popup = await popupPromise;
    await popup?.close();
    await expect(host.page.getByTestId("game-overlay")).toBeVisible();
    await expect(player.page.getByTestId("game-overlay")).toBeVisible();

    // Обрыв связи во время игры: оверлей и таймер замирают, затем продолжаются.
    const playerTimer = player.page.getByTestId("overlay-timer");
    await expect(playerTimer).toBeVisible();
    await player.context.setOffline(true);
    await expect(player.page.getByTestId("connection-banner")).toContainText(
      "Соединение потеряно",
      { timeout: 10_000 }
    );
    const frozen = await playerTimer.innerText();
    await player.page.waitForTimeout(3000);
    await expect(playerTimer).toHaveText(frozen);
    await expect(player.page.getByTestId("game-overlay")).toBeVisible();

    await player.context.setOffline(false);
    await expect(player.page.getByTestId("game-overlay")).toBeVisible();
    await expect(playerTimer).not.toHaveText(frozen, { timeout: 10_000 });

    // Боря вернулся: его сразу закидывает в оверлей и таймер идёт.
    await quiet.context.setOffline(false);
    await expect(quiet.page.getByTestId("game-overlay")).toBeVisible({ timeout: 15_000 });
    const quietTimer = quiet.page.getByTestId("overlay-timer");
    const quietBefore = await quietTimer.innerText();
    await expect(quietTimer).not.toHaveText(quietBefore, { timeout: 10_000 });
  } finally {
    await host.context.close();
    await quiet.context.close();
    await player.context.close();
  }
});

test("двое в комнате: хост запускает игру без игрока без связи", async ({ browser }) => {
  const host = await newPage(browser);
  const guest = await newPage(browser);
  try {
    const code = await createRoom(host.page);
    await joinRoom(guest.page, code, "Боря");
    await expect(host.page.locator('[data-testid^="participant-"]')).toHaveCount(2);

    await host.page.getByTestId("game-card-dark-lands").click();
    await expect(host.page.getByTestId("game-card-dark-lands")).toHaveAttribute("data-pos", "0");
    await host.page.getByTestId("ready-btn").click();
    await guest.page.getByTestId("ready-btn").click();

    // Второй игрок пропал: хост остался единственным в сети.
    await guest.context.setOffline(true);
    const guestCard = host.page
      .locator('[data-testid^="participant-"]')
      .filter({ hasText: "Боря" });
    await expect(guestCard).toHaveAttribute("aria-label", /Нет связи/, { timeout: 15_000 });
    await expect(host.page.getByTestId("launch-btn")).toBeEnabled();

    const popupPromise = host.page.waitForEvent("popup", { timeout: 5000 }).catch(() => null);
    await host.page.getByTestId("launch-btn").click();
    const popup = await popupPromise;
    await popup?.close();
    await expect(host.page.getByTestId("game-overlay")).toBeVisible();

    // Вернувшийся игрок сразу попадает в оверлей вместе с остальными.
    await guest.context.setOffline(false);
    await expect(guest.page.getByTestId("game-overlay")).toBeVisible({ timeout: 15_000 });
  } finally {
    await host.context.close();
    await guest.context.close();
  }
});

test("404 комнаты показывает понятную ошибку", async ({ browser }) => {
  const host = await newPage(browser);
  try {
    // 404: открываем ссылку на несуществующую комнату
    await host.page.goto("/?room=ZZZZZZZZ");
    await host.page.getByTestId("name-input").fill("Аня");
    await host.page.getByTestId("join-room-btn").click();
    await expect(host.page.getByText(/Комнаты нет/)).toBeVisible({ timeout: 10_000 });
  } finally {
    await host.context.close();
  }
});

test("F5 хоста не передаёт роль в grace-периоде", async ({ browser }) => {  const host = await newPage(browser);
  const guest = await newPage(browser);
  try {
    const code = await createRoom(host.page);
    await joinRoom(guest.page, code, "Боря");
    await expect(host.page.getByTestId("host-badge")).toHaveCount(1);

    await host.page.reload();
    await expect(host.page.getByTestId("room-code")).toContainText(code);
    await expect(host.page.getByTestId("host-badge")).toHaveCount(1);
    // Со стороны гостя хостом остаётся Аня, а не Боря.
    const guestCard = guest.page
      .locator('[data-testid^="participant-"]')
      .filter({ hasText: "Боря" });
    await expect(guestCard.getByTestId("host-badge")).toHaveCount(0);
    const hostCard = guest.page
      .locator('[data-testid^="participant-"]')
      .filter({ hasText: "Аня" });
    await expect(hostCard.getByTestId("host-badge")).toHaveCount(1);
    await expect(host.page.locator('[data-testid^="participant-"]')).toHaveCount(2);
  } finally {
    await host.context.close();
    await guest.context.close();
  }
});
