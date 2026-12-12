import type { Game } from "../api/types";

export interface GameVisualTheme {
  cardGradient: string;
  accent: string;
  bgGradient: string;
  ornamentRot: number;
}

const THEMES_BY_ID: Record<string, GameVisualTheme> = {
  "dark-lands": {
    cardGradient: "linear-gradient(155deg, #ff2a3c 0%, #c90432 100%)",
    accent: "#ff2a3c",
    bgGradient: [
      "radial-gradient(circle at 26% 48%, rgba(255, 255, 255, 0.72) 0%, rgba(255, 255, 255, 0) 44%)",
      "radial-gradient(circle at 78% 22%, rgba(255, 0, 76, 0.45) 0%, transparent 52%)",
      "linear-gradient(135deg, #ff8da1 0%, #ff4763 52%, #d90429 100%)",
    ].join(", "),
    ornamentRot: 0,
  },
  "battle-arena": {
    cardGradient: "linear-gradient(155deg, #fff033 0%, #f5b800 100%)",
    accent: "#ffae00",
    bgGradient: [
      "radial-gradient(circle at 22% 52%, rgba(255, 255, 255, 0.76) 0%, rgba(255, 255, 255, 0) 44%)",
      "radial-gradient(circle at 78% 20%, rgba(255, 166, 0, 0.48) 0%, transparent 50%)",
      "linear-gradient(135deg, #fff066 0%, #ffd014 55%, #ff9d00 100%)",
    ].join(", "),
    ornamentRot: 28,
  },
  "knights-princesses": {
    cardGradient: "linear-gradient(155deg, #1ff2ff 0%, #00a6d6 100%)",
    accent: "#00b4d8",
    bgGradient: [
      "radial-gradient(circle at 24% 48%, rgba(255, 255, 255, 0.78) 0%, rgba(255, 255, 255, 0) 45%)",
      "radial-gradient(circle at 80% 24%, rgba(0, 145, 255, 0.42) 0%, transparent 52%)",
      "linear-gradient(135deg, #8df9ff 0%, #1fd6ff 52%, #0088cc 100%)",
    ].join(", "),
    ornamentRot: -26,
  },
};

const FALLBACK_THEMES: readonly [GameVisualTheme, ...GameVisualTheme[]] = [
  {
    cardGradient: "linear-gradient(155deg, #2ee63e 0%, #12a820 100%)",
    accent: "#19c92a",
    bgGradient: [
      "radial-gradient(circle at 24% 50%, rgba(247, 255, 214, 0.76) 0%, rgba(255, 255, 255, 0) 45%)",
      "radial-gradient(circle at 78% 22%, rgba(0, 179, 60, 0.42) 0%, transparent 50%)",
      "linear-gradient(135deg, #b8ff5c 0%, #44e038 54%, #0f9d25 100%)",
    ].join(", "),
    ornamentRot: -52,
  },
  {
    cardGradient: "linear-gradient(155deg, #ff9666 0%, #e06d44 100%)",
    accent: "#ff6b35",
    bgGradient: [
      "radial-gradient(circle at 25% 50%, rgba(255, 250, 224, 0.74) 0%, rgba(255, 255, 255, 0) 45%)",
      "radial-gradient(circle at 76% 20%, rgba(255, 84, 0, 0.42) 0%, transparent 50%)",
      "linear-gradient(135deg, #ffc399 0%, #ff8c52 54%, #d94e28 100%)",
    ].join(", "),
    ornamentRot: 52,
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

export const DEFAULT_GAMES: Game[] = [
  {
    id: "battle-arena",
    title: "Battle Arena: РПГ онлайн",
    description: "Командные бои на арене, прокачка героев и быстрые схватки",
    genres: ["экшен", "RPG"],
    launchUrl: "https://yandex.ru/games/app/battle-arena-rpg-onlain-184531",
  },
  {
    id: "dark-lands",
    title: "Тёмные Земли",
    description: "Мрачное фэнтези с исследованием подземелий и прокачкой героя",
    genres: ["RPG", "приключения"],
    launchUrl: "https://yandex.ru/games/app/tiomnye-zemli-355610",
  },
  {
    id: "knights-princesses",
    title: "Рыцари и Принцессы",
    description: "Лёгкая сказочная аркада для совместного отдыха",
    genres: ["казуальная", "аркада"],
    launchUrl: "https://yandex.ru/games/app/rytsari-i-printsessy-410637",
  },
];
