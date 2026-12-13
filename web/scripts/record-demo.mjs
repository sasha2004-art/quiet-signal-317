// Записывает fallback-видео демо: два окна рядом, подписи, offline и рестарт сервера.
// Запуск: из web/ → node scripts/record-demo.mjs
// Требует собранный ../bin/room и свободный порт 8080.
import { chromium } from "@playwright/test";
import { spawn } from "node:child_process";
import { mkdir, rm } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

const here = path.dirname(fileURLToPath(import.meta.url));
const repo = path.resolve(here, "../..");
const bin = process.env.ROOM_BIN || path.join(repo, "bin/room");
const dbPath = process.env.DB_PATH || "/tmp/opencode/demo-video.db";
const port = process.env.PORT || "8080";
const baseURL = `http://127.0.0.1:${port}`;
const videoDir = process.env.VIDEO_DIR || "/tmp/opencode/demo-video";
const outFile = path.join(repo, "docs", "demo-fallback.mp4");

let server = null;

function startServer() {
  server = spawn(bin, [], {
    env: {
      ...process.env,
      ADDR: `127.0.0.1:${port}`,
      ALLOWED_ORIGINS: `http://127.0.0.1:${port},http://localhost:${port}`,
      DB_PATH: dbPath,
      CATALOG_SOURCE: "static",
      AUTH_ENABLED: "false",
      LOG_LEVEL: "warn",
    },
    stdio: "ignore",
  });
}

async function waitHealth(timeoutMs = 15000) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    try {
      const res = await fetch(`${baseURL}/api/healthz`);
      if (res.ok) return;
    } catch {
      // сервер ещё поднимается
    }
    await new Promise((r) => setTimeout(r, 150));
  }
  throw new Error("server did not start");
}

async function stopServer() {
  if (!server) return;
  const proc = server;
  server = null;
  await new Promise((resolve) => {
    proc.once("exit", resolve);
    proc.kill("SIGTERM");
    setTimeout(() => {
      proc.kill("SIGKILL");
      resolve();
    }, 5000);
  });
}

async function caption(page, text) {
  await page.evaluate((value) => {
    let el = document.getElementById("demo-caption");
    if (!el) {
      el = document.createElement("div");
      el.id = "demo-caption";
      document.body.appendChild(el);
      Object.assign(el.style, {
        position: "fixed",
        left: "50%",
        bottom: "26px",
        transform: "translateX(-50%)",
        zIndex: "2147483647",
        background: "rgba(8, 12, 24, 0.93)",
        color: "#fff",
        padding: "14px 22px",
        borderRadius: "14px",
        font: "600 22px/1.3 system-ui, -apple-system, sans-serif",
        boxShadow: "0 10px 30px rgba(0,0,0,0.35)",
        maxWidth: "90vw",
        textAlign: "center",
        pointerEvents: "none",
      });
    }
    el.textContent = value;
  }, text);
}

async function hold(ms) {
  await new Promise((r) => setTimeout(r, ms));
}

async function ensureDark(page) {
  await page.waitForTimeout(800);
  await page
    .locator('[data-testid="name-input"], [data-testid="room-code"]')
    .first()
    .waitFor({ state: "visible", timeout: 5000 })
    .catch(() => {});
  const isDark = await page.evaluate(() =>
    document.body.classList.contains("g-root_theme_dark")
  );
  if (isDark) return;
  const toggle = page.getByTestId("theme-toggle");
  await toggle.waitFor({ state: "visible", timeout: 5000 }).catch(() => {});
  if (await toggle.isVisible().catch(() => false)) {
    await toggle.click();
    await page.waitForTimeout(300);
  }
}

async function main() {
  await rm(videoDir, { recursive: true, force: true });
  await mkdir(videoDir, { recursive: true });
  await rm(dbPath, { force: true });
  await rm(`${dbPath}-shm`, { force: true });
  await rm(`${dbPath}-wal`, { force: true });

  startServer();
  await waitHealth();

  const browser = await chromium.launch();
  const storageState = {
    cookies: [],
    origins: [
      { origin: baseURL, localStorage: [{ name: "theme", value: "dark" }] },
    ],
  };
  const options = {
    viewport: { width: 1280, height: 720 },
    colorScheme: "dark",
    storageState,
    recordVideo: { dir: videoDir, size: { width: 1280, height: 720 } },
  };
  const hostCtx = await browser.newContext(options);
  const guestCtx = await browser.newContext(options);
  const darkTheme = () => window.localStorage.setItem("theme", "dark");
  await hostCtx.addInitScript(darkTheme);
  await guestCtx.addInitScript(darkTheme);
  const host = await hostCtx.newPage();
  const guest = await guestCtx.newPage();
  host.on("popup", (p) => p.close().catch(() => {}));
  guest.on("popup", (p) => p.close().catch(() => {}));

  const hostVideo = host.video();
  const guestVideo = guest.video();
  const errors = [];
  host.on("pageerror", (e) => errors.push(`host: ${e.message}`));
  guest.on("pageerror", (e) => errors.push(`guest: ${e.message}`));

  try {
    await host.goto(baseURL);
    await guest.goto(baseURL);
    await ensureDark(host);
    await ensureDark(guest);
    await Promise.all([
      caption(host, "1. Создаём комнату: имя и одна кнопка"),
      caption(guest, "1. Второй игрок откроет ссылку в другом окне"),
    ]);
    await hold(3000);
    await host.getByTestId("name-input").fill("Аня");
    await host.getByTestId("create-room-btn").click();
    await hold(3500);
    await Promise.all([
      caption(host, "2. Отправляем другу ссылку с кодом комнаты"),
      caption(guest, "2. Ссылка ведёт в ту же комнату"),
    ]);
    await hold(3500);
    const code = (await host.getByTestId("room-code").innerText())
      .replace("ROOM #", "")
      .trim();

    await guest.goto(`${baseURL}/?room=${code}`);
    await Promise.all([
      caption(host, "3. Друг открыл ссылку и входит в комнату"),
      caption(guest, "3. Вводим имя и входим по ссылке"),
    ]);
    await hold(2000);
    await guest.getByTestId("name-input").fill("Боря");
    await guest.getByTestId("join-room-btn").click();
    await hold(3500);
    await Promise.all([
      caption(host, "4. В комнате двое: состав и статусы видны обоим"),
      caption(guest, "4. Я в той же комнате, вижу Аню и её статус"),
    ]);
    await hold(3500);

    await host.getByTestId("game-card-dark-lands").click();
    await hold(2500);
    await Promise.all([
      caption(host, "5. Хост выбирает сессионную игру из каталога Яндекс Игр"),
      caption(guest, "5. Выбор игры у хоста, гость видит карточку"),
    ]);
    await hold(4000);
    await guest.getByTestId("ready-btn").click();
    await host.getByTestId("ready-btn").click();
    await hold(2500);
    await Promise.all([
      caption(host, "6. Оба готовы — хост запускает игру"),
      caption(guest, "6. Готовность подтверждена, ждём хоста"),
    ]);
    await hold(3000);

    await host.getByTestId("launch-btn").click();
    await guest.getByTestId("game-overlay").waitFor({ state: "visible", timeout: 15000 });
    await host.getByTestId("game-embed-fallback").waitFor({ state: "visible", timeout: 15000 });
    await hold(2500);
    await Promise.all([
      caption(host, "7. Яндекс не разрешает iframe — игра откроется в новой вкладке"),
      caption(guest, "7. Та же игра и тот же запуск у обоих"),
    ]);
    await hold(4000);

    const popupPromise = host.waitForEvent("popup", { timeout: 10000 }).catch(() => null);
    await host
      .getByTestId("game-embed-fallback")
      .getByRole("button", { name: /Открыть игру/ })
      .click();
    const popup = await popupPromise;
    await popup?.close();
    await hold(1500);

    const hostOverlay = host.getByTestId("game-overlay");
    await hostOverlay.getByRole("button", { name: /Пауза/ }).click();
    await hold(2500);
    await Promise.all([
      caption(host, "8. Пауза останавливает таймер, не закрывая игру"),
      caption(guest, "8. Таймер общий, пауза не выкидывает из оверлея"),
    ]);
    await hold(3000);
    await hostOverlay.getByRole("button", { name: /Продолжить/ }).click();
    await hold(1500);

    await host.getByTestId("game-overlay-close").click();
    await guest.getByTestId("game-overlay-close").click();
    await hold(2000);

    await guestCtx.setOffline(true);
    await hold(2500);
    await Promise.all([
      caption(host, "9. У гостя пропала сеть"),
      caption(guest, "9. «Соединение потеряно» — комната живёт на сервере"),
    ]);
    await hold(2500);
    await guestCtx.setOffline(false);
    await guest.getByTestId("connection-banner").getByText(/Восстановлено за/).waitFor({
      state: "visible",
      timeout: 15000,
    });
    await hold(1000);
    await Promise.all([
      caption(host, "10. Сеть вернулась — состояние восстановлено"),
      caption(guest, "10. SSE догнал пропущенные события"),
    ]);
    await hold(3500);

    await Promise.all([
      caption(host, "11. Перезапускаем сервер…"),
      caption(guest, "11. Сервер перезапускается…"),
    ]);
    await hold(1500);
    await stopServer();
    await hold(2500);
    startServer();
    await waitHealth();
    await hold(4000);
    await Promise.all([
      caption(host, "12. Комната, игра и участники восстановлены из SQLite"),
      caption(guest, "12. Сессия пережила рестарт, статус вернулся"),
    ]);
    await hold(4000);
    await Promise.all([
      caption(host, "13. Сессия не теряется: Go + SQLite + SSE"),
      caption(guest, "13. Тот же код комнаты и та же игра"),
    ]);
    await hold(4000);
  } finally {
    await hostCtx.close();
    await guestCtx.close();
    await browser.close();
    await stopServer();
  }

  const hostPath = await hostVideo.path();
  const guestPath = await guestVideo.path();
  console.log("host video:", hostPath);
  console.log("guest video:", guestPath);
  if (errors.length > 0) {
    console.error("page errors:", errors);
  }

  // side-by-side: слева хост, справа гость
  const { spawnSync } = await import("node:child_process");
  const ff = spawnSync(
    "ffmpeg",
    [
      "-y",
      "-i",
      hostPath,
      "-i",
      guestPath,
      "-filter_complex",
      "[0:v]scale=960:540,pad=960:1080:0:270:color=0x0b1020[a];[1:v]scale=960:540,pad=960:1080:0:270:color=0x0b1020[b];[a][b]hstack=inputs=2[v]",
      "-map",
      "[v]",
      "-an",
      "-c:v",
      "libx264",
      "-pix_fmt",
      "yuv420p",
      "-crf",
      "27",
      "-preset",
      "veryfast",
      "-movflags",
      "+faststart",
      outFile,
    ],
    { stdio: "inherit" }
  );
  if (ff.status !== 0) {
    throw new Error("ffmpeg failed");
  }
  console.log("demo video:", outFile);
}

main().catch(async (err) => {
  console.error(err);
  await stopServer();
  process.exit(1);
});
