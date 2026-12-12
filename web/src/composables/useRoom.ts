import { computed, onBeforeUnmount, ref } from "vue";
import { api, ApiError, newCommandId } from "../api/client";
import type {
  EventType,
  Game,
  Participant,
  Room,
  RoomEvent,
  Snapshot,
  SnapshotEvent,
} from "../api/types";

export type ConnectionState = "connected" | "reconnecting" | "lost";

export interface LogEntry {
  seq: number;
  ts: string;
  type: EventType;
  summary: string;
  tone: "normal" | "warn" | "ok";
}

const EVENT_TYPES: EventType[] = [
  "snapshot",
  "room_created",
  "participant_joined",
  "participant_left",
  "status_changed",
  "ready_changed",
  "game_changed",
  "host_changed",
  "launched",
  "duplicate_ignored",
  "command_rejected",
];

interface JoinedPayload {
  participant: Participant;
}
interface PIDPayload {
  pid: string;
}
interface StatusPayload {
  pid: string;
  status: Participant["status"];
}
interface ReadyPayload {
  pid: string;
  ready: boolean;
}
interface GamePayload {
  gameId: string;
}
interface HostPayload {
  hostPid: string;
}
interface LaunchPayload {
  launchId: string;
  gameUrl?: string;
  at?: string;
}

export function useRoom(initial: Snapshot) {
  const room = ref<Room>(initial.room);
  const you = ref(initial.you);
  const games = ref<Game[]>(initial.games);
  const seq = ref(initial.seq);

  const connection = ref<ConnectionState>("connected");
  const recoveryMs = ref<number | null>(null);
  const error = ref<string | null>(null);
  const busy = ref(false);
  const log = ref<LogEntry[]>([
    {
      seq: initial.seq,
      ts: new Date().toISOString(),
      type: "snapshot",
      summary: `Комната ${initial.room.code}`,
      tone: "normal",
    },
  ]);

  let source: EventSource | null = null;
  let offlineAt: number | null = null;
  let pendingRecovery = false;
  let recoveryTimer: number | undefined;

  const self = computed(() => room.value.participants.find((p) => p.pid === you.value.pid));
  const isHost = computed(() => room.value.hostPid === you.value.pid);
  const activeGame = computed(() => games.value.find((g) => g.id === room.value.gameId));
  const readyCount = computed(
    () => room.value.participants.filter((p) => p.status === "connected" && p.ready).length
  );
  const allReady = computed(
    () =>
      room.value.participants.length >= 2 &&
      room.value.participants.every((p) => p.status === "connected" && p.ready)
  );
  const canLaunch = computed(() => isHost.value && allReady.value && !busy.value);

  const launchReason = computed(() => {
    if (room.value.participants.length < 2) return "Ждём второго игрока";
    if (!room.value.gameId) return "Выберите игру";
    if (!isHost.value) return "Запускает хост";
    if (!allReady.value) {
      const waiting = room.value.participants.filter((p) => p.status !== "connected" || !p.ready);
      const first = waiting[0];
      if (first) return `Ждём ${first.name}`;
      return "Не все готовы";
    }
    if (busy.value) return "Отправляем…";
    return "Все готовы";
  });

  function participantName(pid: string): string {
    return room.value.participants.find((p) => p.pid === pid)?.name ?? "участник";
  }

  function pushLog(type: EventType, summary: string, tone: LogEntry["tone"] = "normal") {
    log.value.unshift({
      seq: seq.value,
      ts: new Date().toISOString(),
      type,
      summary,
      tone,
    });
    if (log.value.length > 200) log.value.pop();
  }

  function upsertParticipant(participant: Participant) {
    const idx = room.value.participants.findIndex((p) => p.pid === participant.pid);
    if (idx >= 0) {
      room.value.participants[idx] = participant;
    } else {
      room.value.participants.push(participant);
      room.value.participants.sort((a, b) => a.joinedAt.localeCompare(b.joinedAt));
    }
  }

  function markRecovered() {
    if (!pendingRecovery || offlineAt === null) return;
    recoveryMs.value = Math.max(0, Math.round(performance.now() - offlineAt));
    pendingRecovery = false;
    offlineAt = null;
    window.clearTimeout(recoveryTimer);
    recoveryTimer = window.setTimeout(() => {
      recoveryMs.value = null;
    }, 3000);
  }

  function applySnapshot(snapshot: Snapshot) {
    room.value = snapshot.room;
    you.value = snapshot.you;
    games.value = snapshot.games;
    seq.value = snapshot.seq;
    markRecovered();
  }

  function applyEvent(ev: RoomEvent) {
    if (ev.seq <= seq.value) return;
    markRecovered();
    seq.value = ev.seq;
    const payload = ev.payload as Record<string, unknown> | undefined;

    switch (ev.type) {
      case "participant_joined": {
        const joined = payload as unknown as JoinedPayload;
        if (joined?.participant) {
          upsertParticipant(joined.participant);
          pushLog(ev.type, `${joined.participant.name} подключился`, "ok");
        }
        break;
      }
      case "participant_left": {
        const left = payload as unknown as PIDPayload;
        const leftName = participantName(left.pid);
        room.value.participants = room.value.participants.filter((p) => p.pid !== left.pid);
        pushLog(ev.type, `${leftName} вышел`, "warn");
        break;
      }
      case "status_changed": {
        const status = payload as unknown as StatusPayload;
        const p = room.value.participants.find((item) => item.pid === status.pid);
        if (p) {
          p.status = status.status;
          if (status.status === "lost") p.ready = false;
        }
        pushLog(
          ev.type,
          `${participantName(status.pid)}: ${status.status === "lost" ? "связь потеряна" : "снова в сети"}`,
          status.status === "lost" ? "warn" : "ok"
        );
        break;
      }
      case "ready_changed": {
        const ready = payload as unknown as ReadyPayload;
        const p = room.value.participants.find((item) => item.pid === ready.pid);
        if (p) p.ready = ready.ready;
        pushLog(ev.type, `${participantName(ready.pid)}: ${ready.ready ? "готов" : "не готов"}`, "normal");
        break;
      }
      case "game_changed": {
        const game = payload as unknown as GamePayload;
        room.value.gameId = game.gameId;
        room.value.launch = null;
        room.value.participants.forEach((p) => {
          p.ready = false;
        });
        const title = games.value.find((g) => g.id === game.gameId)?.title ?? game.gameId;
        pushLog(ev.type, `Игра изменена: ${title}`, "normal");
        break;
      }
      case "host_changed": {
        const host = payload as unknown as HostPayload;
        room.value.hostPid = host.hostPid;
        pushLog(ev.type, `Новый хост: ${participantName(host.hostPid)}`, "normal");
        break;
      }
      case "launched": {
        const launch = payload as unknown as LaunchPayload;
        room.value.launch = {
          launchId: launch.launchId,
          at: launch.at ?? new Date().toISOString(),
          gameUrl: launch.gameUrl,
        };
        pushLog(ev.type, "Игра запущена", "ok");
        break;
      }
      case "duplicate_ignored":
        pushLog(ev.type, "Повторная команда проигнорирована", "warn");
        break;
      case "command_rejected":
        pushLog(ev.type, "Команда отклонена сервером", "warn");
        break;
      default:
        break;
    }

    room.value.version = ev.version;
    room.value.seq = ev.seq;
    seq.value = ev.seq;
  }

  function handleMessage(type: EventType, message: MessageEvent<string>) {
    let data: unknown;
    try {
      data = JSON.parse(message.data);
    } catch {
      return;
    }
    if (type === "snapshot") {
      const snapshot = data as SnapshotEvent;
      applySnapshot({ room: snapshot.room, you: snapshot.you, games: snapshot.games, seq: snapshot.seq });
      pushLog("snapshot", `Комната ${snapshot.room.code} синхронизирована`, "ok");
      return;
    }
    applyEvent(data as RoomEvent);
  }

  function closeSource() {
    if (source) {
      source.close();
      source = null;
    }
  }

  function onOffline() {
    if (offlineAt === null) offlineAt = performance.now();
    closeSource();
    connection.value = "lost";
  }

  function onOnline() {
    connection.value = "reconnecting";
    connect(seq.value);
  }

  function connect(after: number) {
    closeSource();
    const url = `/api/rooms/${encodeURIComponent(room.value.code)}/events${
      after > 0 ? `?lastEventId=${after}` : ""
    }`;
    const es = new EventSource(url, { withCredentials: true });
    source = es;

    es.addEventListener("open", () => {
      if (connection.value !== "connected") {
        pendingRecovery = true;
        connection.value = "connected";
        markRecovered();
      }
    });
    es.addEventListener("error", () => {
      if (offlineAt === null) offlineAt = performance.now();
      connection.value = typeof navigator !== "undefined" && !navigator.onLine ? "lost" : "reconnecting";
    });

    for (const type of EVENT_TYPES) {
      es.addEventListener(type, (event) => handleMessage(type, event as MessageEvent<string>));
    }
  }

  async function withBusy<T>(fn: () => Promise<T>): Promise<T | undefined> {
    busy.value = true;
    error.value = null;
    try {
      return await fn();
    } catch (err) {
      if (err instanceof ApiError) {
        error.value = err.message;
        if (err.snapshot) applySnapshot(err.snapshot);
      } else {
        error.value = "Сервер недоступен";
      }
      return undefined;
    } finally {
      busy.value = false;
    }
  }

  async function toggleReady() {
    const me = self.value;
    if (!me) return;
    await withBusy(() => api.setReady(room.value.code, !me.ready, newCommandId()));
  }

  async function selectGame(gameId: string) {
    if (!isHost.value || gameId === room.value.gameId) return;
    await withBusy(() =>
      api.changeGame(room.value.code, gameId, room.value.version, newCommandId())
    );
  }

  async function launch(): Promise<string | undefined> {
    if (!isHost.value) return undefined;
    const result = await withBusy(() =>
      api.launch(room.value.code, room.value.version, newCommandId())
    );
    return result?.gameUrl;
  }

  async function leave() {
    await withBusy(() => api.leave(room.value.code));
    closeSource();
  }

  function reconnect() {
    closeSource();
    connection.value = "reconnecting";
    connect(seq.value);
  }

  window.addEventListener("offline", onOffline);
  window.addEventListener("online", onOnline);
  connect(initial.seq);

  onBeforeUnmount(() => {
    closeSource();
    window.clearTimeout(recoveryTimer);
    window.removeEventListener("offline", onOffline);
    window.removeEventListener("online", onOnline);
  });

  return {
    room,
    you,
    games,
    self,
    isHost,
    activeGame,
    readyCount,
    allReady,
    canLaunch,
    launchReason,
    connection,
    recoveryMs,
    error,
    busy,
    log,
    toggleReady,
    selectGame,
    launch,
    leave,
    reconnect,
  };
}
