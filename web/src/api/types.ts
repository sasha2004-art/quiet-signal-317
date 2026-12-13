export type ParticipantStatus = "connected" | "lost";

export interface Launch {
  launchId: string;
  at: string;
  gameUrl?: string;
}

export interface Account {
  login?: string;
  displayName: string;
  avatarUrl?: string;
}

export interface Me {
  enabled: boolean;
  authenticated: boolean;
  account?: Account;
}

export interface Participant {
  pid: string;
  name: string;
  avatarUrl?: string;
  ready: boolean;
  status: ParticipantStatus;
  joinedAt: string;
  gameTime?: number;
  gameTimes?: Record<string, number>;
  inGame?: boolean;
  username?: string;
  vote?: string;
}

export interface Game {
  id: string;
  title: string;
  description: string;
  genres: string[];
  coverUrl?: string;
  launchUrl: string;
  embeddable: boolean;
}

export interface ChatMessage {
  id: string;
  pid: string;
  senderName: string;
  text: string;
  ts: string;
}

export interface User {
  id: string;
  username: string;
  name: string;
  createdAt: string;
  status?: string;
}

export interface Invite {
  inviteId: string;
  roomCode: string;
  fromPid: string;
  fromName: string;
  toUsername: string;
  createdAt: string;
}

export interface MyRoom {
  code: string;
  gameId?: string;
  gameTitle?: string;
  participants: number;
  maxParticipants: number;
  isPersistent: boolean;
  updatedAt: string;
}

export interface Room {
  code: string;
  version: number;
  hostPid: string;
  gameId: string | null;
  launch: Launch | null;
  createdAt: string;
  participants: Participant[];
  chatMessages: ChatMessage[];
  isPersistent: boolean;
  maxParticipants: number;
  seq: number;
}

export interface Snapshot {
  room: Room;
  you: { pid: string; account?: Account };
  games: Game[];
  seq: number;
}
export type EventType =
  | "snapshot"
  | "room_created"
  | "participant_joined"
  | "participant_left"
  | "status_changed"
  | "ready_changed"
  | "game_changed"
  | "host_changed"
  | "launched"
  | "duplicate_ignored"
  | "command_rejected"
  | "chat_message"
  | "game_time_updated"
  | "game_entered"
  | "game_exited"
  | "user_invited"
  | "catalog_updated"
  | "vote_changed";



export interface RoomEvent {
  seq: number;
  ts: string;
  type: EventType;
  actorPid?: string;
  version: number;
  payload?: unknown;
}

export interface SnapshotEvent extends Snapshot {
  reset: boolean;
}
