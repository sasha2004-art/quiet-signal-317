// Записывает тестовое видео «ошибки и восстановление» (без озвучки).
// Пока НЕ запускается автоматически: сначала обнови UI, затем:
//   make test-video   (из корня; нужен ffmpeg и свободный :8080)
// Селекторы ниже — единственное, что обычно надо поправить после редизайна.
import { chromium } from "@playwright/test";
import { spawn } from "node:child_process";
import { mkdir, rm, writeFile } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

const here = path.dirname(fileURLToPath(import.meta.url));
const repo = path.resolve(here, "../..");
const bin = process.env.ROOM_BIN || path.join(repo, "bin/room");
const dbPath = process.env.DB_PATH || "/tmp/opencode/demo-errors.db";
const port = process.env.PORT || "8080";
const baseURL = `http://127.0.0.1:${port}`;
const videoDir = process.env.VIDEO_DIR || "/tmp/opencode/demo-errors";
const outFile = path.join(repo, "docs", "test-errors.mp4");

// --- селекторы (поменяй после обновления UI) --------------------------------
const sel = {
  name: "name-input",
  create: "create-room-btn",
  join: "join-room-btn",
  roomCode: "room-code",
  participant: '[data-testid^="participant-"]',
  ready: "ready-btn",
  launch: "launch-btn",
  logBtn: "log-btn",
  overlayClose: "game-overlay-close",
  removeLost: { role: "button", name: "Освободить" },
};
// ---------------------------------------------------------------------------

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
      MAX_PARTICIPANTS: "2",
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

async function newRecordedPage(browser) {
  const storageState = {
    cookies: [],
    origins: [
      { origin: baseURL, localStorage: [{ name: "theme", value: "dark" }] },
    ],
  };
  const ctx = await browser.newContext({
    viewport: { width: 1280, height: 720 },
    colorScheme: "dark",
    storageState,
    recordVideo: { dir: videoDir, size: { width: 1280, height: 720 } },
  });
  await ctx.addInitScript(() => window.localStorage.setItem("theme", "dark"));
  const page = await ctx.newPage();
  return { ctx, page, video: page.video() };
}

async function createRoom(page, name) {
  await page.goto(baseURL);
  await page.getByTestId(sel.name).fill(name);
  await page.getByTestId(sel.create).click();
  await hold(1500);
  return (await page.getByTestId(sel.roomCode).innerText()).replace("ROOM #", "").trim();
}

async function joinRoom(page, code, name) {
  await page.goto(`${baseURL}/?room=${code}`);
  await page.getByTestId(sel.name).fill(name);
  await page.getByTestId(sel.join).click();
  await hold(1500);
}

async function segment404(browser) {
  const { ctx, page, video } = await newRecordedPage(browser);
  await page.goto(`${baseURL}/?room=ZZZZZZZZ`);
  await ensureDark(page);
  await page.getByTestId(sel.name).fill("Аня");
  await caption(page, "Ошибка 1: комнаты с таким кодом нет");
  await page.getByTestId(sel.join).click();
  await hold(3000);
  await caption(page, "Понятное сообщение вместо белого экрана");
  await hold(2500);
  await ctx.close();
  return video.path();
}

async function segmentRoomFull(browser) {
  const { ctx, page, video } = await newRecordedPage(browser);
  // Хост и гость занимают оба места; третий — записываемый.
  const hostCtx = await browser.newContext();
  const guestCtx = await browser.newContext();
  const host = await hostCtx.newPage();
  const guest = await guestCtx.newPage();
  const code = await createRoom(host, "Аня");
  await joinRoom(guest, code, "Боря");
  await guestCtx.close();

  await page.goto(`${baseURL}/?room=${code}`);
  await ensureDark(page);
  await page.getByTestId(sel.name).fill("Третий");
  await caption(page, "Ошибка 2: в комнате уже нет свободных мест");
  await page.getByTestId(sel.join).click();
  await hold(3000);
  await caption(page, "Лимит комнаты срабатывает на сервере");
  await hold(2500);
  await hostCtx.close();
  await ctx.close();
  return video.path();
}

async function segmentRecovery(browser) {
  const { ctx, page, video } = await newRecordedPage(browser);
  const guestCtx = await browser.newContext();
  const guest = await guestCtx.newPage();

  const code = await createRoom(page, "Аня");
  await ensureDark(page);
  await joinRoom(guest, code, "Боря");
  await hold(1000);
  await caption(page, "Сценарий 3: обрыв связи, F5, lost-место и рестарт сервера");
  await hold(2500);

  // 1. Offline гостя → lost у хоста → восстановление
  await guestCtx.setOffline(true);
  await hold(2000);
  await caption(page, "Гость потерял сеть — статус «нет связи»");
  await hold(3000);
  await guestCtx.setOffline(false);
  await hold(5000);
  await caption(page, "Сеть вернулась — статус снова «в сети»");
  await hold(2500);

  // 2. F5 хоста — роль сохраняется
  await caption(page, "F5 хоста: комната и роль сохраняются");
  await page.reload();
  await hold(2500);
  await caption(page, "После F5 хост остался хостом");
  await hold(2500);

  // 3. Гость закрывает вкладку → lost → хост освобождает место
  await guestCtx.close();
  await hold(5500);
  await caption(page, "Гость закрыл вкладку — место можно освободить");
  await hold(2500);
  const lostCard = page.locator(sel.participant).filter({ hasText: "Боря" });
  await lostCard.getByRole(sel.removeLost.role, { name: sel.removeLost.name }).click();
  await hold(2500);
  await caption(page, "Место освобождено, комната снова доступна");
  await hold(2500);

  // 4. Рестарт сервера → комната восстанавливается из SQLite
  await caption(page, "Перезапускаем сервер…");
  await hold(1500);
  await stopServer();
  await hold(2500);
  startServer();
  await waitHealth();
  await hold(4500);
  await caption(page, "Комната, игра и чат восстановлены из SQLite");
  await hold(3000);

  await ctx.close();
  return video.path();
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
  const parts = [];
  try {
    parts.push(await segment404(browser));
    parts.push(await segmentRoomFull(browser));
    parts.push(await segmentRecovery(browser));
  } finally {
    await browser.close();
    await stopServer();
  }

  const list = path.join(videoDir, "concat.txt");
  await writeFile(list, parts.map((p) => `file '${p}'`).join("\n"));

  const { spawnSync } = await import("node:child_process");
  const ff = spawnSync(
    "ffmpeg",
    [
      "-y",
      "-f",
      "concat",
      "-safe",
      "0",
      "-i",
      list,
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
  if (ff.status !== 0) throw new Error("ffmpeg failed");
  console.log("errors video:", outFile);
}

main().catch(async (err) => {
  console.error(err);
  await stopServer();
  process.exit(1);
});
