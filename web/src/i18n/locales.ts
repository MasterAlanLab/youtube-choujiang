const locales = {
  en: "/en",
  "zh-CN": "",
} as const;

export type Locale = keyof typeof locales;

export function localeFromPath(pathname: string): Locale {
  return pathname === locales.en || pathname.startsWith(locales.en + "/")
    ? "en"
    : "zh-CN";
}

export default locales;
