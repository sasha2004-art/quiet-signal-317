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
    await host.page.getByTestId("game-overlay-close").click();
    await expect(host.page.getByTestId("game-overlay")).toHaveCount(0);

    await expect(host.page.getByTestId("launched-banner")).toBeVisible();
    await expect(guest.page.getByTestId("launched-banner")).toBeVisible();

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

test("F5 хоста не передаёт роль в grace-периоде", async ({ browser }) => {
  const host = await newPage(browser);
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
