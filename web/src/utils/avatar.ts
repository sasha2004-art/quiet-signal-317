export type HatKind = "headphones" | "cap" | "beanie" | "crown" | "antenna" | "mohawk" | "none";
export type EyewearKind = "shades" | "round" | "visor" | "none";
export type NeckKind = "bowtie" | "scarf" | "chain" | "none";
export type FaceKind = "smile" | "grin" | "wink" | "cool";

export interface AvatarConfig {
  skin: string;
  shirt: string;
  accent: string;
  hat: HatKind;
  eyewear: EyewearKind;
  neck: NeckKind;
  face: FaceKind;
}

const SKINS: readonly [string, ...string[]] = [
  "#fff3d6",
  "#ffe0b8",
  "#f7c79b",
  "#e6ab7c",
  "#ffffff",
  "#d9f7ff",
];

const SHIRTS: readonly [string, ...string[]] = [
  "#ff2a5f",
  "#00c2ff",
  "#19d62b",
  "#ff8c00",
  "#8e44ff",
  "#ffde00",
  "#141414",
];

const ACCENTS: readonly [string, ...string[]] = [
  "#ff2a85",
  "#00e5ff",
  "#a6ff00",
  "#ffdd00",
  "#ff5e00",
  "#ffffff",
];

const HATS: readonly [HatKind, ...HatKind[]] = [
  "headphones",
  "cap",
  "beanie",
  "crown",
  "antenna",
  "mohawk",
  "none",
];

const EYEWEAR: readonly [EyewearKind, ...EyewearKind[]] = ["shades", "round", "visor", "none"];
const NECKS: readonly [NeckKind, ...NeckKind[]] = ["bowtie", "scarf", "chain", "none"];
const FACES: readonly [FaceKind, ...FaceKind[]] = ["smile", "grin", "wink", "cool"];

function pickRandom<T>(items: readonly [T, ...T[]]): T {
  const idx = Math.floor(Math.random() * items.length);
  return items[idx] ?? items[0];
}

function hashSeed(seed: string): number {
  let h = 2166136261;
  for (let i = 0; i < seed.length; i += 1) {
    h ^= seed.charCodeAt(i);
    h = Math.imul(h, 16777619);
  }
  return h >>> 0;
}

function pickSeeded<T>(items: readonly [T, ...T[]], seed: number, shift: number): T {
  const idx = ((seed >>> shift) + shift * 7) % items.length;
  return items[idx] ?? items[0];
}

export function createSeededAvatar(seed: string, forceCrown = false): AvatarConfig {
  const h = hashSeed(seed);
  return {
    skin: pickSeeded(SKINS, h, 0),
    shirt: pickSeeded(SHIRTS, h, 3),
    accent: pickSeeded(ACCENTS, h, 6),
    hat: forceCrown ? "crown" : pickSeeded(HATS, h, 9),
    eyewear: pickSeeded(EYEWEAR, h, 12),
    neck: pickSeeded(NECKS, h, 15),
    face: pickSeeded(FACES, h, 18),
  };
}

export function createRandomAvatar(forceCrown = false): AvatarConfig {
  return {
    skin: pickRandom(SKINS),
    shirt: pickRandom(SHIRTS),
    accent: pickRandom(ACCENTS),
    hat: forceCrown ? "crown" : pickRandom(HATS),
    eyewear: pickRandom(EYEWEAR),
    neck: pickRandom(NECKS),
    face: pickRandom(FACES),
  };
}
