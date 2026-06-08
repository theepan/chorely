
export const DOW = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"] as const;
export const DOW_FULL = [
  "Sunday",
  "Monday",
  "Tuesday",
  "Wednesday",
  "Thursday",
  "Friday",
  "Saturday",
] as const;

/** Curated kid color themes: [color, ink, soft, soft2] (from app.jsx THEMES). */
export const THEMES: Record<string, [string, string, string, string]> = {
  coral: [
    "oklch(0.66 0.16 14)",
    "oklch(0.46 0.15 16)",
    "oklch(0.945 0.035 16)",
    "oklch(0.905 0.055 16)",
  ],
  berry: [
    "oklch(0.62 0.17 350)",
    "oklch(0.44 0.15 350)",
    "oklch(0.945 0.035 350)",
    "oklch(0.905 0.05 350)",
  ],
  sunshine: [
    "oklch(0.74 0.15 65)",
    "oklch(0.52 0.13 65)",
    "oklch(0.95 0.04 75)",
    "oklch(0.91 0.06 70)",
  ],
  teal: [
    "oklch(0.68 0.115 205)",
    "oklch(0.50 0.10 210)",
    "oklch(0.948 0.030 205)",
    "oklch(0.905 0.045 205)",
  ],
  blue: [
    "oklch(0.62 0.14 250)",
    "oklch(0.46 0.13 255)",
    "oklch(0.945 0.03 250)",
    "oklch(0.905 0.045 250)",
  ],
  grass: [
    "oklch(0.68 0.14 150)",
    "oklch(0.48 0.12 150)",
    "oklch(0.945 0.035 150)",
    "oklch(0.905 0.05 150)",
  ],
};

/** Theme vars (--accent etc.) for a child given a theme name. */
export interface ChildTheme {
  color: string;
  ink: string;
  soft: string;
  soft2: string;
}

export function themeFor(name: string): ChildTheme {
  const t = THEMES[name] || THEMES.coral;
  return { color: t[0], ink: t[1], soft: t[2], soft2: t[3] };
}

/** Approximate hex theme colors for the manifest/meta theme-color tags. */
export const THEME_COLOR_HEX: Record<string, string> = {
  sam: "#3aa3b0",
  alex: "#e0607a",
};
