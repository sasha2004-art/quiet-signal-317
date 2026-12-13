import type { Game, Invite, Me, MyRoom, Snapshot, User } from "./types";

export interface ApiErrorBody {
  code: string;
  message: string;
  snapshot?: Snapshot;
}

export class ApiError extends Error {
  readonly code: string;
  readonly status: number;
  readonly snapshot?: Snapshot;

  constructor(status: number, body: ApiErrorBody) {
    super(body.message || "request failed");
    this.name = "ApiError";
    this.status = status;
    this.code = body.code;
    this.snapshot = body.snapshot;
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    credentials: "same-origin",
    headers: init?.body ? { "Content-Type": "application/json" } : undefined,
    ...init,
  });
  if (res.status === 204) {
    return undefined as T;
  }
  const raw = await res.text();
  let data: unknown = null;
  if (raw) {
    try {
      data = JSON.parse(raw);
    } catch {
      data = null;
    }
  }
  if (!res.ok) {
    const body = (data as { error?: ApiErrorBody } | null)?.error ?? {
      code: "internal",
      message: `HTTP ${res.status}`,
    };
    throw new ApiError(res.status, body);
  }
  return data as T;
}

function post<T>(path: string, body?: unknown): Promise<T> {
  return request<T>(path, { method: "POST", body: body ? JSON.stringify(body) : undefined });
}

export function newCommandId(): string {
  if (typeof crypto !== "undefined" && "randomUUID" in crypto) {
    return crypto.randomUUID();
  }
  return `cmd-${Date.now()}-${Math.random().toString(36).slice(2, 10)}`;
}

export const api = {
  // Auth (Яндекс ID)
  me() {
    return request<Me>("/api/me");
  },
  logout() {
    return post<void>("/api/auth/logout", {});
  },

  // Users & invites
  listUsers(roomCode?: string) {
    return request<{ users: User[] }>(`/api/users${roomCode ? `?roomCode=${encodeURIComponent(roomCode)}` : ""}`);
  },
  getPendingInvites() {
    return request<{ invites: Invite[] }>("/api/invites/pending");
  },
  myRooms() {
    return request<{ rooms: MyRoom[] }>("/api/rooms/mine");
  },
  dismissInvite(id: string) {
    return post<void>(`/api/invites/${encodeURIComponent(id)}/dismiss`, {});
  },

  // Catalog
  addGame(urlOrAppId: string, title?: string, roomCode?: string) {
    return post<Game>("/api/catalog/add", { urlOrAppId, title, roomCode });
  },

  // Rooms & Commands
  createRoom(name: string, isPersistent = false) {
    return post<Snapshot>("/api/rooms", { name, isPersistent });
  },
  joinRoom(code: string, name: string) {
    return post<Snapshot>(`/api/rooms/${encodeURIComponent(code)}/join`, { name });
  },
  getRoom(code: string) {
    return request<Snapshot>(`/api/rooms/${encodeURIComponent(code)}`);
  },
  changeGame(code: string, gameId: string, expectedVersion: number, commandId: string) {
    return post<{ seq: number; version: number }>(`/api/rooms/${encodeURIComponent(code)}/game`, {
      gameId,
      expectedVersion,
      commandId,
    });
  },
  vote(code: string, gameId: string, commandId: string) {
    return post<{ seq: number; version: number }>(`/api/rooms/${encodeURIComponent(code)}/vote`, {
      gameId,
      commandId,
    });
  },
  setReady(code: string, ready: boolean, commandId: string) {
    return post<{ seq: number; version: number }>(`/api/rooms/${encodeURIComponent(code)}/ready`, {
      ready,
      commandId,
    });
  },
  launch(code: string, expectedVersion: number, commandId: string) {
    return post<{ seq: number; version: number; launchId: string; gameUrl: string }>(
      `/api/rooms/${encodeURIComponent(code)}/launch`,
      { expectedVersion, commandId }
    );
  },
  sendChat(code: string, text: string) {
    return post<{ seq: number; version: number }>(`/api/rooms/${encodeURIComponent(code)}/chat`, {
      text,
    });
  },
  setInGame(code: string, inGame: boolean) {
    return post<{ seq: number; version: number }>(`/api/rooms/${encodeURIComponent(code)}/in-game`, {
      inGame,
    });
  },
  updateGameTime(code: string, addSeconds: number) {
    return post<{ seq: number; version: number }>(`/api/rooms/${encodeURIComponent(code)}/game-time`, {
      addSeconds,
    });
  },
  inviteUser(code: string, toUsername: string) {
    return post<{ seq: number; version: number }>(`/api/rooms/${encodeURIComponent(code)}/invite`, {
      toUsername,
    });
  },
  kickParticipant(code: string, pid: string) {
    return post<void>(`/api/rooms/${encodeURIComponent(code)}/kick`, { pid });
  },
  transferHost(code: string, pid: string) {
    return post<void>(`/api/rooms/${encodeURIComponent(code)}/transfer-host`, { pid });
  },
  leave(code: string) {
    return post<void>(`/api/rooms/${encodeURIComponent(code)}/leave`, { commandId: newCommandId() });
  },
};
