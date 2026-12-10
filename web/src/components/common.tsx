import type { JSX } from "@solidjs/web";
import { For, Show, onSettled } from "solid-js";
import { Check, Globe, Moon, Sun } from "@lucide/solid";
import { useLocale, type Locale } from "../i18n";
import type { ApiError } from "../lib/client";

const languageNames: Record<Locale, string> = {
  "zh-CN": "简体中文",
  en: "English",
};

export function LanguageMenu() {
  const { lang, localePath, t } = useLocale();
  let menu!: HTMLDetailsElement;
  let trigger!: HTMLElement;

  onSettled(() => {
    const dismiss = (event: PointerEvent) => {
      if (
        menu.open &&
        event.target instanceof Node &&
        !menu.contains(event.target)
      ) {
        menu.open = false;
      }
    };
    document.addEventListener("pointerdown", dismiss);
    return () => document.removeEventListener("pointerdown", dismiss);
  });

  return (
    <details
      class="locale-menu"
      ref={menu}
      onKeyDown={(event) => {
        if (event.key === "Escape" && menu.open) {
          menu.open = false;
          trigger.focus();
        }
      }}
      onFocusOut={(event) => {
        if (
          event.relatedTarget instanceof Node &&
          !menu.contains(event.relatedTarget)
        ) {
          menu.open = false;
        }
      }}
    >
      <summary
        class="icon-button"
        ref={trigger}
        aria-label={t("language")}
        title={t("language")}
      >
        <Globe size={17} aria-hidden="true" />
      </summary>
      <ul class="locale-options" aria-label={t("language")}>
        <For each={Object.keys(languageNames) as Locale[]}>
          {(locale) => (
            <li>
              <a
                href={localePath(locale)}
                lang={locale}
                aria-current={locale === lang() ? "true" : undefined}
                onClick={() => {
                  menu.open = false;
                  trigger.focus();
                }}
              >
                {languageNames[locale]}
                <Show when={locale === lang()}>
                  <Check size={15} aria-hidden="true" />
                </Show>
              </a>
            </li>
          )}
        </For>
      </ul>
    </details>
  );
}

export function SiteBrand(props: { name?: string; onClick?: () => void }) {
  const { t, path } = useLocale();
  return (
    <a href={path("/")} class="brand" onClick={props.onClick}>
      <img
        class="brand-icon"
        src="/assets/brand/logo.png"
        srcset="/assets/brand/logo@2x.png 2x"
        width="34"
        height="44"
        alt=""
      />
      <span class="brand-name">{props.name || t("brand")}</span>
    </a>
  );
}

export function ThemeToggle(props: { showLabel?: boolean }) {
  const { t } = useLocale();
  const toggle = () => {
    const next =
      document.documentElement.dataset.theme === "dark" ? "light" : "dark";
    document.documentElement.dataset.theme = next;
    try {
      localStorage.setItem("giveaway-theme", next);
    } catch {
      /* Theme still applies for this page. */
    }
  };
  return (
    <button
      class={["theme-toggle", { "icon-button": !props.showLabel }]}
      type="button"
      title={props.showLabel ? undefined : t("theme")}
      aria-label={props.showLabel ? undefined : t("theme")}
      onClick={toggle}
    >
      <span class="theme-to-dark">
        <Moon size={17} aria-hidden="true" />
        <Show when={props.showLabel}>{t("useDarkTheme")}</Show>
      </span>
      <span class="theme-to-light">
        <Sun size={17} aria-hidden="true" />
        <Show when={props.showLabel}>{t("useLightTheme")}</Show>
      </span>
    </button>
  );
}

export function Header(props: { brand?: string }) {
  const { t, path } = useLocale();
  return (
    <header class="site-header">
      <div class="shell header-content">
        <SiteBrand name={props.brand} />
        <nav aria-label={t("all")}>
          <a href={path("/giveaways")}>{t("all")}</a>
          <a href={path("/winners")}>{t("claimNav")}</a>
          <LanguageMenu />
          <ThemeToggle />
        </nav>
      </div>
    </header>
  );
}

export function Status(props: { value: string }) {
  const { t } = useLocale();
  return (
    <span class="badge" data-status={props.value}>
      <span aria-hidden="true" />
      {t(props.value)}
    </span>
  );
}

export function Problem(props: { error?: ApiError; retry?: () => void }) {
  const { t } = useLocale();
  return (
    <Show when={props.error}>
      {(failure) => (
        <div class="notice error" role="alert">
          <span>{failure().message || t(failure().code)}</span>
          <Show when={props.retry}>
            <button class="button-secondary button-small" onClick={props.retry}>
              {t("retry")}
            </button>
          </Show>
        </div>
      )}
    </Show>
  );
}

export function Skeleton() {
  const { t } = useLocale();
  return (
    <div role="status" aria-label={t("loading")} class="panel skeleton">
      <span />
      <span />
      <span />
    </div>
  );
}

export function Empty(props: { children?: JSX.Element }) {
  const { t } = useLocale();
  return <div class="notice empty">{props.children || t("empty")}</div>;
}

export function Field(props: {
  label: string;
  children: JSX.Element;
  wide?: boolean;
}) {
  return (
    <label class={["field-wrap", { wide: props.wide }]}>
      <span>{props.label}</span>
      {props.children}
    </label>
  );
}

export function SelectStatus(props: {
  values: string[];
  value: string;
  onChange: (value: string) => void;
}) {
  const { t } = useLocale();
  return (
    <select
      aria-label={t("status")}
      class="field filter"
      value={props.value}
      onChange={(e) => props.onChange(e.currentTarget.value)}
    >
      <option value="">{t("allStatuses")}</option>
      <For each={props.values}>
        {(value) => <option value={value}>{t(value)}</option>}
      </For>
    </select>
  );
}

export function Confirm(props: {
  text: string;
  confirm: () => void;
  cancel: () => void;
}) {
  const { t } = useLocale();
  return (
    <dialog
      class="confirm panel"
      ref={(element) =>
        queueMicrotask(() => {
          if (element.isConnected && !element.open) element.showModal();
        })
      }
      onCancel={(event) => {
        event.preventDefault();
        props.cancel();
      }}
    >
      <h2>{props.text}</h2>
      <div class="button-row">
        <button class="button-secondary" onClick={props.cancel}>
          {t("cancel")}
        </button>
        <button class="button-primary" onClick={props.confirm}>
          {t("confirm")}
        </button>
      </div>
    </dialog>
  );
}
