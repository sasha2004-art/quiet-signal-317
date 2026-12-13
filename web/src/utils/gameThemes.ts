import type { Game } from "../api/types";

export interface GameVisualTheme {
  cardGradient: string;
  accent: string;
  bgGradient: string;
  ornamentRot: number;
}

const THEMES_BY_ID: Record<string, GameVisualTheme> = {
  "dark-lands": {
    cardGradient: "linear-gradient(165deg, #fff0f1 0%, #ffffff 58%)",
    accent: "#e32b3a",
    bgGradient: [
      "radial-gradient(circle at 50% 30%, rgba(255, 53, 51, 0.1) 0%, transparent 52%)",
      "radial-gradient(circle at 84% 14%, rgba(255, 208, 13, 0.12) 0%, transparent 42%)",
      "linear-gradient(180deg, #f4f4f6 0%, #f0f1f4 100%)",
    ].join(", "),
    ornamentRot: 0,
  },
  "battle-arena": {
    cardGradient: "linear-gradient(165deg, #fff8dc 0%, #ffffff 58%)",
    accent: "#edb200",
    bgGradient: [
      "radial-gradient(circle at 50% 30%, rgba(255, 208, 13, 0.18) 0%, transparent 52%)",
      "radial-gradient(circle at 16% 20%, rgba(255, 53, 51, 0.05) 0%, transparent 42%)",
      "linear-gradient(180deg, #f4f4f6 0%, #f0f1f4 100%)",
    ].join(", "),
    ornamentRot: 12,
  },
  "knights-princesses": {
    cardGradient: "linear-gradient(165deg, #eaf6ff 0%, #ffffff 58%)",
    accent: "#0690ff",
    bgGradient: [
      "radial-gradient(circle at 50% 30%, rgba(6, 144, 255, 0.12) 0%, transparent 52%)",
      "radial-gradient(circle at 82% 20%, rgba(107, 88, 255, 0.08) 0%, transparent 44%)",
      "linear-gradient(180deg, #f4f4f6 0%, #f0f1f4 100%)",
    ].join(", "),
    ornamentRot: -12,
  },
};

const FALLBACK_THEMES: readonly [GameVisualTheme, ...GameVisualTheme[]] = [
  {
    cardGradient: "linear-gradient(165deg, #eefcf1 0%, #ffffff 58%)",
    accent: "#14ac42",
    bgGradient: [
      "radial-gradient(circle at 50% 30%, rgba(31, 200, 82, 0.1) 0%, transparent 52%)",
      "linear-gradient(180deg, #f4f4f6 0%, #f0f1f4 100%)",
    ].join(", "),
    ornamentRot: -20,
  },
  {
    cardGradient: "linear-gradient(165deg, #f3f0ff 0%, #ffffff 58%)",
    accent: "#6b58ff",
    bgGradient: [
      "radial-gradient(circle at 50% 30%, rgba(107, 88, 255, 0.1) 0%, transparent 52%)",
      "linear-gradient(180deg, #f4f4f6 0%, #f0f1f4 100%)",
    ].join(", "),
    ornamentRot: 20,
  },
];

export function getGameTheme(gameId: string): GameVisualTheme {
  const known = THEMES_BY_ID[gameId];
  if (known) return known;

  let sum = 0;
  for (let i = 0; i < gameId.length; i += 1) {
    sum += gameId.charCodeAt(i);
  }
  return FALLBACK_THEMES[sum % FALLBACK_THEMES.length] ?? FALLBACK_THEMES[0];
}

export function gameById(games: readonly Game[], id: string | null): Game | undefined {
  if (!id) return undefined;
  return games.find((game) => game.id === id);
}
