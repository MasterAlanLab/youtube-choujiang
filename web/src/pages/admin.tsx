import {
  Bell,
  CalendarDays,
  ClipboardList,
  Gift,
  LayoutDashboard,
  LogOut,
  LogIn,
  Menu,
  Package,
  Plus,
  Settings as Gear,
  Ticket,
  Trophy,
  UserRound,
  X,
} from "@lucide/solid";
import { useLocation, useNavigate, useSearchParams } from "@solidjs/router";
import { type JSX } from "@solidjs/web";
import { For, Show, createEffect, createSignal, onSettled } from "solid-js";
import type {
  AdminEvent,
  Audit,
  Session,
  Settings,
  Stock,
  Win,
} from "../api/types";
import {
  Empty,
  LanguageMenu,
  Problem,
  SelectStatus,
  SiteBrand,
  Skeleton,
  Status,
  ThemeToggle,
} from "../components/common";
import {
  AdminPageHeader,
  AdminPager,
  AdminSearch,
  createAdminPagination,
} from "../components/admin";
import { useLocale } from "../i18n";
import { LegalLinks, PolicyNotice } from "../components/legal";
import { request } from "../lib/client";
import { createAsyncAction, useData } from "../lib/state";
import { when } from "../lib/time";

const overview = ["dashboard", "", LayoutDashboard] as const;
const navigation = [
  [
    "adminOperations",
    [
      ["events", "/events", CalendarDays],
      ["prizes", "/prizes", Gift],
      ["inventory", "/inventory", Package],
    ],
  ],
  [
    "adminRecords",
    [
      ["winners", "/winners", Trophy],
      ["claims", "/claims", Ticket],
      ["notifications", "/notifications", Bell],
    ],
  ],
  [
    "adminSystem",
    [
      ["audit", "/audit", ClipboardList],
      ["settings", "/settings", Gear],
    ],
  ],
] as const;

function AdminNavigation(props: {
  close?: () => void;
  logout: () => void;
  pending: boolean;
  user?: Session;
}) {
  const { t, path } = useLocale();
  const location = useLocation();
  const link = ([label, href, Icon]: readonly [
    string,
    string,
    typeof Gift,
  ]) => {
    const url = () => path("/admin" + href);
    const current = () =>
      location.pathname.replace(/\/$/, "") === url() ||
      (href !== "" && location.pathname.startsWith(url() + "/"));
    return (
      <a
        href={url()}
        class={{ selected: current() }}
        aria-current={current() ? "page" : undefined}
        onClick={props.close}
      >
        <Icon size={17} strokeWidth={1.75} />
        {t(label)}
      </a>
    );
  };
  return (
    <>
      <nav class="admin-navigation" aria-label={t("adminNav")}>
        {link(overview)}
        <For each={navigation}>
          {([group, links]) => (
            <div class="admin-nav-group">
              <h2>{t(group)}</h2>
              <For each={links}>{link}</For>
            </div>
          )}
        </For>
      </nav>
      <div class="sidebar-bottom">
        <Show when={props.user}>
          {(user) => (
            <div class="admin-profile">
              <Show
                when={user().avatar}
                fallback={
                  <span class="admin-profile-avatar">
                    <UserRound size={18} />
                  </span>
                }
              >
                <img
                  class="admin-profile-avatar"
                  src={user().avatar}
                  alt=""
                  referrerpolicy="no-referrer"
                />
              </Show>
              <div class="admin-profile-details">
                <strong>{user().name || user().email}</strong>
                <small>{user().email}</small>
              </div>
            </div>
          )}
        </Show>
        <div class="sidebar-preferences">
          <ThemeToggle showLabel />
          <LanguageMenu />
        </div>
        <button type="button" disabled={props.pending} onClick={props.logout}>
          <LogOut size={16} />
          {t("signOut")}
        </button>
        <LegalLinks />
      </div>
    </>
  );
}

export function AdminLayout(props: { children?: JSX.Element }) {
  const { t, path } = useLocale();
  const navigate = useNavigate();
  const session = useData(() => request<Session>("/auth/session"));
  const settings = useData(() => request<Settings>("/settings"));
  const brand = () => settings.value()?.name;
  const action = createAsyncAction();
  const [navOpen, setNavOpen] = createSignal(false);
  let drawer!: HTMLDialogElement;
  const closeNav = () => {
    if (drawer.open) drawer.close();
  };
  createEffect(
    () => session.error()?.status,
    (status) => {
      if (status === 401)
        void navigate(path("/admin/login"), { replace: true });
    },
  );
  onSettled(() => {
    const clear = () => session.reload();
    const narrow = window.matchMedia("(max-width: 850px)");
    const checkWidth = () => {
      if (!narrow.matches) closeNav();
    };
    window.addEventListener("admin-unauthorized", clear);
    narrow.addEventListener("change", checkWidth);
    return () => {
      window.removeEventListener("admin-unauthorized", clear);
      narrow.removeEventListener("change", checkWidth);
    };
  });
  const logout = () =>
    action.run(async () => {
      await request("/auth/logout", "POST", {});
      closeNav();
      void navigate(path("/admin/login"), { replace: true });
    });
  return (
    <div class="admin-shell">
      <header class="admin-mobile-bar">
        <button
          type="button"
          class="icon-button"
          aria-label={t("openNav")}
          aria-controls="admin-mobile-navigation"
          aria-expanded={navOpen() ? "true" : "false"}
          onClick={() => {
            drawer.showModal();
            setNavOpen(true);
          }}
        >
          <Menu size={21} />
        </button>
        <SiteBrand name={brand()} />
      </header>
      <aside class="admin-sidebar">
        <div class="admin-sidebar-brand">
          <SiteBrand name={brand()} />
        </div>
        <AdminNavigation
          logout={() => void logout()}
          pending={action.pending()}
          user={session.value()}
        />
      </aside>
      <dialog
        id="admin-mobile-navigation"
        class="admin-mobile-drawer"
        ref={drawer}
        aria-label={t("adminNav")}
        onClose={() => setNavOpen(false)}
        onClick={(event) => {
          if (event.target === drawer) closeNav();
        }}
      >
        <div class="admin-drawer-content">
          <div class="admin-sidebar-brand">
            <SiteBrand name={brand()} onClick={closeNav} />
            <button
              type="button"
              class="icon-button"
              aria-label={t("close")}
              onClick={closeNav}
            >
              <X size={19} />
            </button>
          </div>
          <AdminNavigation
            close={closeNav}
            logout={() => void logout()}
            pending={action.pending()}
            user={session.value()}
          />
        </div>
      </dialog>
      <main class="admin-main">
        <Problem error={action.error()} />
        <Show when={session.loading() && !session.value()}>
          <Skeleton />
        </Show>
        <Show when={session.error() && session.error()?.status !== 401}>
          <Problem error={session.error()} retry={session.reload} />
        </Show>
        <Show when={session.value() && !session.error()}>
          <Show
            when={session.value()?.admin}
            fallback={
              <div class="panel page-panel">
                <p>{t("adminOnly")}</p>
              </div>
            }
          >
            {props.children}
          </Show>
        </Show>
      </main>
    </div>
  );
}

export function Login() {
  const { t, path } = useLocale();
  const navigate = useNavigate();
  const location = useLocation();
  const settings = useData(() => request<Settings>("/settings"));
  const session = useData(() => request<Session>("/auth/session"));
  const failure = () => new URLSearchParams(location.search).get("oauth");
  createEffect(
    () => session.value()?.admin,
    (admin) => {
      if (admin) void navigate(path("/admin"), { replace: true });
    },
  );
  return (
    <main class="shell login-main admin-login">
      <div class="login-heading">
        <SiteBrand name={settings.value()?.name} />
        <LanguageMenu />
      </div>
      <section class="panel page-panel">
        <h1>{t("adminLogin")}</h1>
        <p class="admin-sign-in-help">{t("adminGoogleHelp")}</p>
        <PolicyNotice privacy={settings.value()?.privacy} />
        <Problem error={settings.error()} retry={settings.reload} />
        <Show when={failure()}>
          {(key) => (
            <p class="notice error" role="alert">
              {t(key())}
            </p>
          )}
        </Show>
        <Show
          when={settings.value()?.oauth}
          fallback={
            <Show when={!settings.loading() && !settings.error()}>
              <p class="notice">{t("googleConfig")}</p>
            </Show>
          }
        >
          <a
            class="button-primary google-sign-in"
            href={
              "/api/v1/auth/google?return=" + encodeURIComponent(path("/admin"))
            }
            target="_self"
          >
            <LogIn size={18} />
            {t("googleSignIn")}
          </a>
        </Show>
      </section>
    </main>
  );
}

function EventsTable(props: { items?: AdminEvent[]; readOnly?: boolean }) {
  const { t, path, lang } = useLocale();
  const actionPath = (item: AdminEvent) =>
    path("/admin/events/" + item.id) +
    (item.status === "ended" ? "?tab=draw" : "");
  return (
    <div class="table-scroller">
      <table class="data-table">
        <thead>
          <tr>
            <th>{t("eventName")}</th>
            <th>{t("status")}</th>
            <th>{t("ends")}</th>
            <Show when={!props.readOnly}>
              <th class="admin-column-actions">{t("actions")}</th>
            </Show>
          </tr>
        </thead>
        <tbody>
          <For
            each={props.items}
            fallback={
              <tr>
                <td colspan={props.readOnly ? 3 : 4}>
                  <Empty />
                </td>
              </tr>
            }
          >
            {(item) => (
              <tr>
                <td>
                  <Show
                    when={!props.readOnly}
                    fallback={<strong>{item.title}</strong>}
                  >
                    <a
                      class="admin-item-title"
                      href={path("/admin/events/" + item.id)}
                    >
                      {item.title}
                    </a>
                  </Show>
                  <small class="table-note">/{item.slug}</small>
                </td>
                <td>
                  <Status value={item.status} />
                </td>
                <td class="admin-nowrap">
                  {when(item.end, item.zone, lang())}
                </td>
                <Show when={!props.readOnly}>
                  <td class="admin-column-actions">
                    <a class="admin-row-action" href={actionPath(item)}>
                      {t(item.status === "ended" ? "draw" : "details")}
                    </a>
                  </td>
                </Show>
              </tr>
            )}
          </For>
        </tbody>
      </table>
    </div>
  );
}

export function Dashboard() {
  const { t, lang } = useLocale();
  const events = useData(() => request<AdminEvent[]>("/admin/giveaways"));
  const stock = useData(() => request<Stock[]>("/admin/inventory"));
  const wins = useData(() => request<Win[]>("/admin/winners"));
  const metrics = () => [
    { label: "total", value: events.value()?.length },
    {
      label: "active",
      value: events.value()?.filter((event) => event.status === "active")
        .length,
    },
    {
      label: "stockAvailable",
      value: stock.value()?.filter((row) => row.status === "available").length,
    },
    {
      label: "pendingPrizes",
      value: wins.value()?.filter((row) => row.status === "unclaimed").length,
    },
  ];
  const anchor = new Date();
  anchor.setUTCHours(0, 0, 0, 0);
  const days = () =>
    Array.from({ length: 7 }, (_, index) => {
      const time = anchor.getTime() / 1000 - (6 - index) * 86400;
      const count =
        wins
          .value()
          ?.filter((w) => w.claimedAt >= time && w.claimedAt < time + 86400)
          .length ?? 0;
      const day = new Intl.DateTimeFormat(lang(), {
        timeZone: "UTC",
        month: "numeric",
        day: "numeric",
      }).format(time * 1000);
      return { count, day };
    });
  const peak = () => Math.max(0, ...days().map((day) => day.count));
  const errors = () =>
    events.value()?.filter((event) => event.syncState === "failed") ?? [];
  return (
    <>
      <AdminPageHeader title={t("dashboard")} />
      <Problem
        error={events.error() || stock.error() || wins.error()}
        retry={() => {
          events.reload();
          stock.reload();
          wins.reload();
        }}
      />
      <dl class="admin-summary">
        <For each={metrics()}>
          {(item) => (
            <div>
              <dt>{t(item.label)}</dt>
              <dd>{item.value ?? "—"}</dd>
            </div>
          )}
        </For>
      </dl>
      <div class="admin-dashboard">
        <section class="admin-surface">
          <div class="admin-section-heading">
            <h2>{t("events")}</h2>
          </div>
          <Show
            when={events.loading() && !events.value()}
            fallback={
              <EventsTable items={events.value()?.slice(0, 6)} readOnly />
            }
          >
            <Skeleton />
          </Show>
        </section>
        <aside class="admin-dashboard-side">
          <section class="admin-surface">
            <div class="admin-section-heading">
              <h2>{t("claimChart")}</h2>
            </div>
            <Show
              when={!wins.loading() && !wins.error()}
              fallback={
                <Show when={wins.loading()}>
                  <Skeleton />
                </Show>
              }
            >
              <Show
                when={peak()}
                fallback={
                  <p class="admin-section-empty">{t("noClaimsThisWeek")}</p>
                }
              >
                <div class="claim-chart" role="list">
                  <For each={days()}>
                    {(bar) => (
                      <div
                        class="chart-day"
                        role="listitem"
                        aria-label={bar.day + " · " + bar.count}
                      >
                        <div class="chart-bar-area">
                          <span>{bar.count}</span>
                          <div
                            class="chart-bar"
                            style={{
                              height:
                                Math.max(2, (bar.count / peak()) * 84) + "px",
                            }}
                          />
                        </div>
                        <small>{bar.day}</small>
                      </div>
                    )}
                  </For>
                </div>
              </Show>
            </Show>
          </section>
          <Show when={errors().length}>
            <section class="admin-surface">
              <div class="admin-section-heading">
                <h2>{t("syncIssues")}</h2>
              </div>
              <ul class="admin-issue-list">
                <For each={errors()}>
                  {(item) => (
                    <li>
                      <strong>{item.title}</strong>
                      <small class="table-note">
                        {t(item.syncError || "failed")}
                      </small>
                    </li>
                  )}
                </For>
              </ul>
            </section>
          </Show>
        </aside>
      </div>
    </>
  );
}

export function AdminEvents() {
  const { t, path } = useLocale();
  const data = useData(() => request<AdminEvent[]>("/admin/giveaways"));
  const [params, setParams] = useSearchParams<{ status?: string }>();
  const [query, setQuery] = createSignal("");
  const states = [
    "draft",
    "scheduled",
    "active",
    "ended",
    "drawn",
    "published",
    "completed",
    "cancelled",
  ];
  const state = () =>
    states.includes(params.status ?? "") ? (params.status ?? "") : "";
  const pagination = createAdminPagination(() =>
    data
      .value()
      ?.filter(
        (item) =>
          (!state() || state() === item.status) &&
          [item.title, item.slug].some((value) =>
            value.toLowerCase().includes(query().trim().toLowerCase()),
          ),
      ),
  );
  return (
    <>
      <AdminPageHeader title={t("events")}>
        <a class="button-primary" href={path("/admin/events/new")}>
          <Plus size={17} />
          {t("createEvent")}
        </a>
      </AdminPageHeader>
      <section class="admin-surface">
        <div class="admin-toolbar">
          <AdminSearch
            value={query()}
            onInput={(value) => {
              pagination.reset();
              setQuery(value);
            }}
          />
          <SelectStatus
            value={state()}
            values={states}
            onChange={(value) => {
              pagination.reset();
              setParams({ status: value || undefined }, { scroll: false });
            }}
          />
        </div>
        <Problem error={data.error()} retry={data.reload} />
        <Show
          when={data.value()}
          fallback={
            <Show when={data.loading()}>
              <Skeleton />
            </Show>
          }
        >
          <EventsTable items={pagination.items()} />
          <AdminPager
            page={pagination.page()}
            pages={pagination.pages()}
            total={pagination.total()}
            onPage={pagination.move}
          />
        </Show>
      </section>
    </>
  );
}

export function ActivityLog() {
  const { t, lang } = useLocale();
  const data = useData(() => request<Audit[]>("/admin/audit"));
  return (
    <>
      <AdminPageHeader title={t("audit")} />
      <section class="admin-surface">
        <Problem error={data.error()} retry={data.reload} />
        <Show
          when={data.value()}
          fallback={
            <Show when={data.loading()}>
              <Skeleton />
            </Show>
          }
        >
          <div class="table-scroller">
            <table class="data-table">
              <thead>
                <tr>
                  <th>{t("date")}</th>
                  <th>{t("actions")}</th>
                  <th>{t("actor")}</th>
                  <th>{t("record")}</th>
                </tr>
              </thead>
              <tbody>
                <For
                  each={data.value()}
                  fallback={
                    <tr>
                      <td colspan={4}>
                        <Empty />
                      </td>
                    </tr>
                  }
                >
                  {(row) => (
                    <tr>
                      <td>{when(row.at, "UTC", lang())}</td>
                      <td>{row.action}</td>
                      <td>
                        <code>{row.actor}</code>
                      </td>
                      <td>
                        <code>{row.subject}</code>
                      </td>
                    </tr>
                  )}
                </For>
              </tbody>
            </table>
          </div>
        </Show>
      </section>
    </>
  );
}

export function AdminSettings() {
  const { t } = useLocale();
  const data = useData(() => request<Settings>("/settings"));
  return (
    <>
      <AdminPageHeader title={t("settings")} />
      <section class="admin-surface admin-settings">
        <Problem error={data.error()} retry={data.reload} />
        <Show
          when={data.value()}
          fallback={
            <Show when={data.loading()}>
              <Skeleton />
            </Show>
          }
        >
          {(setting) => (
            <dl class="settings-list">
              <dt>{t("brand")}</dt>
              <dd>{setting().name}</dd>
              <dt>{t("organizer")}</dt>
              <dd>{setting().operator || "—"}</dd>
              <dt>{t("contact")}</dt>
              <dd>{setting().contact || "—"}</dd>
              <dt>{t("youtubeAPI")}</dt>
              <dd>
                {t(setting().youtube ? "configured" : "notConfigured")}
                <small class="table-note">
                  <code>.env · YOUTUBE_API_KEY</code>
                </small>
              </dd>
              <dt>{t("youtubeOAuth")}</dt>
              <dd>
                {t(setting().oauth ? "configured" : "notConfigured")}
                <small class="table-note">
                  <code>.env · GOOGLE_CLIENT_ID / GOOGLE_CLIENT_SECRET</code>
                </small>
              </dd>
            </dl>
          )}
        </Show>
      </section>
    </>
  );
}
