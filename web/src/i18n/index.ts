import { useLocation } from "@solidjs/router";
import i18next from "i18next";
import locales, { localeFromPath } from "./locales";
import messages from "./messages";

export type Locale = keyof typeof locales;

const i18n = i18next.createInstance();
void i18n.init({
  initAsync: false,
  lng: "zh-CN",
  fallbackLng: "zh-CN",
  interpolation: { escapeValue: false },
  resources: Object.fromEntries(
    Object.keys(locales).map((lang) => [
      lang,
      {
        translation: Object.fromEntries(
          Object.entries(messages).map(([key, words]) => [
            key,
            words[lang === "en" ? 0 : 1],
          ]),
        ),
      },
    ]),
  ),
});
export function useLocale() {
  const location = useLocation();
  const lang = () => localeFromPath(location.pathname);
  const path = (route: string) => locales[lang()] + route;
  const localePath = (locale: Locale) =>
    locales[locale] +
    (location.pathname.slice(locales[lang()].length) || "/") +
    location.search +
    location.hash;
  const t = (key: string, params?: Record<string, string | number>) =>
    i18n.t(key, { ...params, lng: lang() });
  return { lang, path, localePath, t };
}
