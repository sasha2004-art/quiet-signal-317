import { expect, test } from "@playwright/test";

test("тёмная тема переключается и сохраняется после перезагрузки", async ({ page }) => {
  await page.goto("/");
  const body = page.locator("body");
  await expect(page.getByTestId("theme-toggle")).toBeVisible();
  await expect(body).not.toHaveClass(/g-root_theme_dark/);

  await page.getByTestId("theme-toggle").click();
  await expect(body).toHaveClass(/g-root_theme_dark/);

  await page.reload();
  await expect(page.getByTestId("name-input")).toBeVisible();
  await expect(body).toHaveClass(/g-root_theme_dark/);

  await page.getByTestId("theme-toggle").click();
  await expect(body).not.toHaveClass(/g-root_theme_dark/);
});
