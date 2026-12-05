import { For, Show, createEffect } from "solid-js";
import { ArrowLeft } from "@lucide/solid";
import type { Settings } from "../api/types";
import { Header, Problem } from "../components/common";
import { LegalLinks } from "../components/legal";
import {
  legalPages,
  legalUpdatedAt,
  type LegalPageKind,
} from "../content/legal-pages";
import { useLocale } from "../i18n";
import { request } from "../lib/client";
import { useData } from "../lib/state";

export function LegalPage(props: { kind: LegalPageKind }) {
  const { t, lang, path } = useLocale();
  const settings = useData(() => request<Settings>("/settings"));
  const page = () => legalPages[lang()][props.kind];
  createEffect(
    () => ({
      title: page().title,
      name: settings.value()?.name || t("brand"),
      description: page().description,
    }),
    ({ title, name, description }) => {
      const previousTitle = document.title;
      document.title = `${title} · ${name}`;
      const meta = document.createElement("meta");
      meta.name = "description";
      meta.content = description;
      document.head.append(meta);
      return () => {
        document.title = previousTitle;
        meta.remove();
      };
    },
  );
  return (
    <>
      <Header brand={settings.value()?.name} />
      <main class="shell public-main">
        <a class="back-link" href={path("/")}>
          <ArrowLeft size={15} aria-hidden="true" />
          {t("home")}
        </a>
        <article class="panel legal-page">
          <header class="legal-heading">
            <h1>{page().title}</h1>
            <p>{page().description}</p>
            <div class="legal-updated">
              {t("legalUpdated")}{" "}
              <time datetime={legalUpdatedAt}>{legalUpdatedAt}</time>
            </div>
          </header>
          <LegalLinks />
          <div class="legal-operator">
            <Show when={settings.value()?.operator}>
              <p>
                <strong>{t("legalOperator")}</strong>{" "}
                {settings.value()?.operator}
              </p>
            </Show>
            <Show when={settings.value()?.contact}>
              <p>
                <strong>{t("legalContact")}</strong>{" "}
                <span>{settings.value()?.contact}</span>
              </p>
            </Show>
            <Show
              when={
                !settings.loading() &&
                !settings.value()?.contact &&
                !settings.error()
              }
            >
              <p>{t("legalContactFallback")}</p>
            </Show>
            <Problem error={settings.error()} retry={settings.reload} />
          </div>
          <details class="legal-toc">
            <summary>{t("legalContents")}</summary>
            <ol>
              <For each={page().sections}>
                {(section) => (
                  <li>
                    <a href={"#" + section.id}>{section.heading}</a>
                  </li>
                )}
              </For>
            </ol>
          </details>
          <For each={page().sections}>
            {(section, index) => (
              <section class="legal-section" id={section.id}>
                <h2>
                  {index() + 1}. {section.heading}
                </h2>
                <For each={section.paragraphs}>
                  {(paragraph) => <p>{paragraph}</p>}
                </For>
                <Show when={section.table}>
                  {(table) => (
                    <div
                      class="legal-table"
                      tabindex="0"
                      role="region"
                      aria-label={section.heading}
                    >
                      <table>
                        <caption>{section.heading}</caption>
                        <thead>
                          <tr>
                            <For each={table().headings}>
                              {(heading) => <th scope="col">{heading}</th>}
                            </For>
                          </tr>
                        </thead>
                        <tbody>
                          <For each={table().rows}>
                            {(row) => (
                              <tr>
                                <For each={row}>
                                  {(cell, column) =>
                                    column() === 0 ? (
                                      <th scope="row">
                                        <code>{cell}</code>
                                      </th>
                                    ) : (
                                      <td>{cell}</td>
                                    )
                                  }
                                </For>
                              </tr>
                            )}
                          </For>
                        </tbody>
                      </table>
                    </div>
                  )}
                </Show>
                <Show when={section.links}>
                  <ul class="legal-references">
                    <For each={section.links}>
                      {(link) => (
                        <li>
                          <a
                            href={link.href}
                            target="_blank"
                            rel="noopener noreferrer"
                          >
                            {link.label}
                          </a>
                        </li>
                      )}
                    </For>
                  </ul>
                </Show>
              </section>
            )}
          </For>
        </article>
      </main>
    </>
  );
}
