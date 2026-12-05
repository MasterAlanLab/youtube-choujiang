import { useLocation } from "@solidjs/router";
import { For, Show } from "solid-js";
import { useLocale } from "../i18n";

const legalLinks = [
  ["privacy", "/legal/privacy-policy"],
  ["terms", "/legal/terms"],
  ["cookies", "/legal/cookies"],
] as const;

export function LegalLinks() {
  const { t, path } = useLocale();
  const location = useLocation();
  return (
    <nav class="legal-links" aria-label={t("legalNavigation")}>
      <For each={legalLinks}>
        {([label, href]) => (
          <a
            href={path(href)}
            aria-current={
              location.pathname.replace(/\/$/, "") === path(href)
                ? "page"
                : undefined
            }
          >
            {t(label)}
          </a>
        )}
      </For>
    </nav>
  );
}

export function SiteFooter() {
  const location = useLocation();
  const { path } = useLocale();
  return (
    <Show
      when={
        !location.pathname.startsWith(path("/admin")) ||
        location.pathname.replace(/\/$/, "") === path("/admin/login")
      }
    >
      <footer class="shell site-footer">
        <LegalLinks />
      </footer>
    </Show>
  );
}

export function PolicyNotice(props: { privacy?: string }) {
  const { t, path } = useLocale();
  return (
    <p class="policy-notice">
      {t("policyAgreementStart")}
      <a href={path("/legal/terms")}>{t("terms")}</a>
      {t("policyAgreementMiddle")}
      <a href={props.privacy || path("/legal/privacy-policy")}>
        {t("privacy")}
      </a>
      {t("policyAgreementAnd")}
      <a href={path("/legal/cookies")}>{t("cookies")}</a>
      {t("policyAgreementEnd")}
    </p>
  );
}
