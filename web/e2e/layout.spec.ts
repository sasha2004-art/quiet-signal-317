import { expect, test, type Page } from "@playwright/test";

const SHORT_VIEWPORT = { width: 1231, height: 480 };

async function createRoom(page: Page): Promise<void> {
  await page.goto("/");
  await page.getByTestId("name-input").fill("Аня");
  await page.getByTestId("create-room-btn").click();
  await expect(page.getByTestId("room-code")).toBeVisible();
}

/*
 * Регресс: на низком окне липкий док наезжал на сцену и баннер запуска,
 * из-за чего нижняя часть комнаты оказывалась под футером.
 */
test("низкое окно: док не перекрывает сцену", async ({ page }) => {
  await page.setViewportSize(SHORT_VIEWPORT);
  await createRoom(page);

  // Возвращаемся в начало страницы: именно там раньше док наезжал на сцену.
  await page.evaluate(() => window.scrollTo(0, 0));

  const overlap = await page.evaluate(() => {
    const stage = document.querySelector(".stage")?.getBoundingClientRect();
    const dock = document.querySelector(".dock")?.getBoundingClientRect();
    if (!stage || !dock) return -1;
    return Math.max(0, Math.min(stage.bottom, dock.bottom) - Math.max(stage.top, dock.top));
  });
  expect(overlap).toBe(0);

  // Кнопки дока доступны: док целиком влезает в окно после прокрутки.
  await page.getByTestId("launch-btn").scrollIntoViewIfNeeded();
  const dock = await page.locator(".dock").boundingBox();
  expect(dock).not.toBeNull();
  expect(Math.round(dock!.y + dock!.height)).toBeLessThanOrEqual(SHORT_VIEWPORT.height);
});

test("высокое окно: док остаётся внизу без прокрутки", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 900 });
  await createRoom(page);

  const layout = await page.evaluate(() => {
    const dock = document.querySelector(".dock")?.getBoundingClientRect();
    return {
      scrollHeight: document.documentElement.scrollHeight,
      innerHeight: window.innerHeight,
      dockBottom: dock ? Math.round(dock.bottom) : -1,
    };
  });
  expect(layout.scrollHeight).toBeLessThanOrEqual(layout.innerHeight);
  expect(layout.dockBottom).toBeLessThanOrEqual(layout.innerHeight);
  expect(layout.dockBottom).toBeGreaterThan(layout.innerHeight - 40);
});
