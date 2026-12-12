export type ParticipantStatus = "connected" | "lost";

export interface Launch {
  launchId: string;
  at: string;
  gameUrl?: string;
}

export interface Participant {
  pid: string;
  name: string;
  ready: boolean;
  status: ParticipantStatus;
  joinedAt: string;
}

export interface Game {
  id: string;
  title: string;
  description: string;
  genres: string[];
  coverUrl?: string;
  launchUrl: string;
}

export interface Room {
  code: string;
  version: number;
  hostPid: string;
  gameId: string | null;
  launch: Launch | null;
  createdAt: string;
  participants: Participant[];
  seq: number;
}

export interface Snapshot {
  room: Room;
  you: { pid: string };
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
  | "command_rejected";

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
