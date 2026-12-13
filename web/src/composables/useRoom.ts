import { computed, onBeforeUnmount, ref } from "vue";
import { api, ApiError, newCommandId } from "../api/client";
import type {
  ChatMessage,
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
  "chat_message",
  "game_time_updated",
  "game_entered",
  "game_exited",
  "user_invited",
  "catalog_updated",
  "vote_changed",
];

interface JoinedPayload {
  participant: Participant;
}
interface PIDPayload {
  pid: string;
  reason?: string;
  by?: string;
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
interface VotePayload {
  pid: string;
  name: string;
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
interface ChatPayload extends ChatMessage {}
interface GameTimePayload {
  pid: string;
  gameId: string;
  gameTime: number;
  gameTimes?: Record<string, number>;
  inGame: boolean;
}
interface GameStatePayload {
  pid: string;
  name: string;
  inGame: boolean;
  gameTime: number;
}
interface InvitePayload {
  inviteId: string;
  roomCode: string;
  fromPid: string;
  fromName: string;
  toUsername: string;
}

export function useRoom(initial: Snapshot) {
  const room = ref<Room>(initial.room);
  const you = ref(initial.you);
  const games = ref<Game[]>(initial.games);
  const seq = ref(initial.seq);

  const chatMessages = ref<ChatMessage[]>(initial.room.chatMessages ?? []);
  const autoGameUrl = ref<string | null>(initial.room.launch?.gameUrl ?? null);

  const connection = ref<ConnectionState>("connected");
  const recoveryMs = ref<number | null>(null);
  const error = ref<string | null>(null);
  const busy = ref(false);
  const kicked = ref(false);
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
  let onlineAt: number | null = null;
  let pendingRecovery = false;
  let recoveryTimer: number | undefined;

  const self = computed(() => room.value.participants.find((p) => p.pid === you.value.pid));
  const isHost = computed(() => room.value.hostPid === you.value.pid);
  const activeGame = computed(() => games.value.find((g) => g.id === room.value.gameId));
  const voteCounts = computed<Record<string, number>>(() => {
    const counts: Record<string, number> = {};
    for (const p of room.value.participants) {
      if (p.vote) counts[p.vote] = (counts[p.vote] ?? 0) + 1;
    }
    return counts;
  });
  const myVote = computed(() => self.value?.vote ?? null);
  const readyCount = computed(
    () => room.value.participants.filter((p) => p.status === "connected" && p.ready).length
  );
  const connectedParticipants = computed(() =>
    room.value.participants.filter((p) => p.status === "connected")
  );
  // Неготовность игроков без связи не учитываем: запуск возможен без них.
  // Второй участник должен быть в комнате, но может быть offline.
  const allReady = computed(
    () =>
      room.value.participants.length >= 2 &&
      connectedParticipants.value.length >= 1 &&
      connectedParticipants.value.every((p) => p.ready)
  );
  const canLaunch = computed(
    () => isHost.value && !!room.value.gameId && allReady.value && !busy.value
  );

  const launchReason = computed(() => {
    if (room.value.participants.length < 2) return "Ждём второго игрока";
    if (!room.value.gameId) return "Выберите игру";
    if (!isHost.value) return "Запускает хост";
    if (!allReady.value) {
      const first = connectedParticipants.value.find((p) => !p.ready);
      if (first) return `Ждём ${first.name}`;
      return "Не все готовы";
    }
    if (busy.value) return "Отправляем…";
    if (room.value.participants.some((p) => p.status === "lost")) {
      return "Можно запустить без игрока без связи";
    }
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
      room.value.participants[idx] = { ...room.value.participants[idx], ...participant };
    } else {
      room.value.participants.push(participant);
      room.value.participants.sort((a, b) => a.joinedAt.localeCompare(b.joinedAt));
    }
  }

  function markRecovered() {
    if (!pendingRecovery) return;
    // Время восстановления считаем от возврата сети, а не от начала обрыва:
    // так метрика показывает, за сколько сервер и SSE догнали состояние.
    const startedAt = onlineAt ?? offlineAt;
    if (startedAt === null) return;
    recoveryMs.value = Math.max(0, Math.round(performance.now() - startedAt));
    pendingRecovery = false;
    offlineAt = null;
    onlineAt = null;
    window.clearTimeout(recoveryTimer);
    recoveryTimer = window.setTimeout(() => {
      recoveryMs.value = null;
    }, 5000);
  }

  function applySnapshot(snapshot: Snapshot) {
    if (snapshot.seq < seq.value) {
      // SSE уже принёс более новые события: не откатываем состояние,
      // но берём версию для ретрая команды.
      room.value.version = Math.max(room.value.version, snapshot.room.version);
      return;
    }
    room.value = snapshot.room;
    you.value = snapshot.you;
    games.value = snapshot.games;
    seq.value = snapshot.seq;
    chatMessages.value = snapshot.room.chatMessages ?? [];
    if (snapshot.room.launch?.gameUrl) {
      autoGameUrl.value = snapshot.room.launch.gameUrl;
    }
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
        if (left.pid === you.value.pid && left.reason === "removed_by_host") {
          // Кикнули нас: SSE сейчас закроют, поэтому сразу возвращаемся на главную,
          // иначе EventSource будет бесконечно реконнектиться без членства.
          kicked.value = true;
          closeSource();
        }
        room.value.participants = room.value.participants.filter((p) => p.pid !== left.pid);
        pushLog(
          ev.type,
          left.reason === "removed_by_host"
            ? `${leftName}: место освобождено хостом`
            : `${leftName} вышел`,
          "warn"
        );
        break;
      }
      case "status_changed": {
        const status = payload as unknown as StatusPayload;
        const p = room.value.participants.find((item) => item.pid === status.pid);
        if (p) {
          p.status = status.status;
          if (status.status === "lost") {
            p.ready = false;
          }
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
        autoGameUrl.value = null;
        room.value.participants.forEach((p) => {
          p.ready = false;
          p.inGame = false;
          p.gameTime = p.gameTimes?.[game.gameId] ?? 0;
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
        const url = launch.gameUrl ?? activeGame.value?.launchUrl ?? "";
        room.value.launch = {
          launchId: launch.launchId,
          at: launch.at ?? new Date().toISOString(),
          gameUrl: url,
        };
        autoGameUrl.value = url;
        room.value.participants.forEach((p) => {
          if (p.status === "connected") {
            p.inGame = true;
          }
        });
        pushLog(ev.type, "Игра запущена! Открываем оверлей...", "ok");
        break;
      }
      case "chat_message": {
        const chat = payload as unknown as ChatPayload;
        if (chat && chat.text) {
          chatMessages.value.push(chat);
          pushLog(ev.type, `${chat.senderName}: ${chat.text}`, "normal");
        }
        break;
      }
      case "game_entered": {
        const st = payload as unknown as GameStatePayload;
        const p = room.value.participants.find((item) => item.pid === st.pid);
        if (p) p.inGame = true;
        pushLog(ev.type, `${participantName(st.pid)} вошел в игру`, "ok");
        break;
      }
      case "game_exited": {
        const st = payload as unknown as GameStatePayload;
        const p = room.value.participants.find((item) => item.pid === st.pid);
        if (p) p.inGame = false;
        pushLog(ev.type, `${participantName(st.pid)} вышел из игры`, "warn");
        break;
      }
      case "game_time_updated": {
        const gt = payload as unknown as GameTimePayload;
        const p = room.value.participants.find((item) => item.pid === gt.pid);
        if (p) {
          p.gameTime = gt.gameTime;
          if (gt.gameTimes) p.gameTimes = gt.gameTimes;
          p.inGame = gt.inGame;
        }
        break;
      }
      case "user_invited": {
        const inv = payload as unknown as InvitePayload;
        pushLog(ev.type, `${inv.fromName} пригласил ${inv.toUsername} в лобби`, "ok");
        break;
      }
      case "vote_changed": {
        const vote = payload as unknown as VotePayload;
        const index = room.value.participants.findIndex((item) => item.pid === vote.pid);
        const current = room.value.participants[index];
        if (current) {
          // Заменяем объект, а не мутируем поле: так computed с голосами
          // гарантированно пересчитывается у всех клиентов.
          room.value.participants[index] = { ...current, vote: vote.gameId };
        }
        const title = games.value.find((g) => g.id === vote.gameId)?.title ?? "игру";
        pushLog(ev.type, `${vote.name} голосует за ${title}`, "ok");
        break;
      }
      case "catalog_updated": {
        const catPayload = payload as unknown as { games: Game[] };
        if (catPayload?.games) {
          games.value = catPayload.games;
          pushLog(ev.type, "Каталог игр обновлен!", "ok");
        }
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
    onlineAt = null;
    closeSource();
    connection.value = "lost";
  }

  function onOnline() {
    onlineAt = performance.now();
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
      try {
        return await fn();
      } catch (err) {
        // stale_version не мутирует состояние: применяем свежий снапшот
        // и один раз повторяем команду с новой версией.
        if (err instanceof ApiError && err.code === "stale_version" && err.snapshot) {
          applySnapshot(err.snapshot);
          return await fn();
        }
        throw err;
      }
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

  async function vote(gameId: string) {
    if (!gameId || gameId === self.value?.vote) return;
    await withBusy(() => api.vote(room.value.code, gameId, newCommandId()));
  }

  async function launch(): Promise<string | undefined> {
    if (!isHost.value) return undefined;
    const result = await withBusy(() =>
      api.launch(room.value.code, room.value.version, newCommandId())
    );
    if (result?.gameUrl) {
      autoGameUrl.value = result.gameUrl;
    }
    return result?.gameUrl;
  }

  async function sendChat(text: string) {
    if (!text.trim()) return;
    await withBusy(() => api.sendChat(room.value.code, text));
  }

  async function setInGame(inGame: boolean) {
    await withBusy(() => api.setInGame(room.value.code, inGame));
  }

  async function inviteUser(toUsername: string) {
    if (!toUsername.trim()) return;
    await withBusy(() => api.inviteUser(room.value.code, toUsername));
  }

  async function kickParticipant(pid: string) {
    if (!isHost.value || !pid) return;
    await withBusy(() => api.kickParticipant(room.value.code, pid));
  }

  async function transferHost(pid: string) {
    if (!isHost.value || !pid || pid === you.value.pid) return;
    await withBusy(() => api.transferHost(room.value.code, pid));
  }

  async function addGame(urlOrAppId: string, title?: string) {
    const newG = await withBusy(() => api.addGame(urlOrAppId, title, room.value.code));
    if (newG) {
      if (!games.value.some((g) => g.id === newG.id)) {
        games.value.push(newG);
      }
      if (isHost.value) {
        await selectGame(newG.id);
      }
    }
    return newG;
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
    kicked,
    log,
    chatMessages,
    autoGameUrl,
    toggleReady,
    selectGame,
    vote,
    voteCounts,
    myVote,
    launch,
    sendChat,
    setInGame,
    inviteUser,
    kickParticipant,
    transferHost,
    addGame,
    leave,
    reconnect,
  };
}
