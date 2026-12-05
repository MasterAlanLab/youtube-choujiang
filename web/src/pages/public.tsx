import {
  ArrowDownRight,
  ArrowLeft,
  ArrowRight,
  ArrowUpRight,
  CalendarClock,
  Clock3,
  Gift,
  Play,
  Share2,
  Ticket,
  Trophy,
  UserRound,
} from "@lucide/solid";
import { useParams } from "@solidjs/router";
import { For, Show, createSignal, onSettled } from "solid-js";
import type { Event, Settings, Win, Content } from "../api/types";
import {
  Empty,
  Field,
  Header,
  Problem,
  SelectStatus,
  Skeleton,
  Status,
} from "../components/common";
import { useLocale } from "../i18n";
import { WinnerComment } from "../components/winner-comment";
import { PolicyNotice } from "../components/legal";
import { request } from "../lib/client";
import { createAsyncAction, useData } from "../lib/state";
import { duration, when } from "../lib/time";

const stateFilters = [
  "active",
  "scheduled",
  "ended",
  "drawn",
  "published",
  "completed",
  "cancelled",
];
const timeLabels = ["day", "hour", "minute", "second"];

function GiveawayArt() {
  return (
    <span class="gift-art" aria-hidden="true">
      <i class="gift-bow left" />
      <i class="gift-bow right" />
      <i class="gift-box" />
      <i class="gift-lid" />
      <i class="gift-ribbon" />
    </span>
  );
}

function DemoEvent(props: { results?: boolean }) {
  const { t } = useLocale();
  const now = Math.floor(Date.now() / 1000);
  const result = (): Event => ({
    slug: "demo",
    title: t("demoTitle"),
    organizer: "",
    cover: "",
    summary: "",
    description: "",
    rules: "",
    video: "",
    videoTitle: "",
    videoImage: "",
    zone: "Asia/Shanghai",
    start: now - 3600,
    end: now + 12256,
    drawAt: 0,
    claimBy: 0,
    now,
    status: props.results ? "published" : "active",
    slots: 3,
    awards: [
      {
        prizeId: "",
        name: "",
        quantity: 3,
        prizeName: t("demoPrize"),
        image: "",
        summary: "",
        description: "",
        valueLabel: "",
      },
    ],
    winners: props.results
      ? [
          {
            name: "Al****86",
            award: "",
            prize: t("demoPrize"),
            drawnAt: now,
            status: "unclaimed",
            comment: "666",
            commentPublishedAt: now - 1800,
          },
          {
            name: "Lu****er",
            award: "",
            prize: t("demoPrize"),
            drawnAt: now,
            status: "claimed",
            comment: t("demoComment"),
            commentPublishedAt: now - 1500,
          },
          {
            name: "陈**同学",
            award: "",
            prize: t("demoPrize"),
            drawnAt: now,
            status: "unclaimed",
            comment: t("demoComment"),
            commentPublishedAt: now - 1200,
          },
        ]
      : [],
  });
  return <EventCard event={result()} demo />;
}

function EventCard(props: {
  event: Event;
  demo?: boolean;
  reload?: () => void;
}) {
  const { lang, path, t } = useLocale();
  const [elapsed, setElapsed] = createSignal(0);
  const [notice, setNotice] = createSignal("");
  const e = () => props.event;
  const isPublished = () => ["published", "completed"].includes(e().status);
  const remaining = () =>
    (e().status === "scheduled" ? e().start : e().end) - e().now - elapsed();
  const status = () => {
    if (remaining() > 0) return e().status;
    if (e().status === "scheduled")
      return e().now + elapsed() < e().end ? "active" : "ended";
    return e().status === "active" ? "ended" : e().status;
  };
  const now = () => e().now + elapsed();
  onSettled(() => {
    const began = performance.now();
    const timer = window.setInterval(() => {
      setElapsed(Math.floor((performance.now() - began) / 1000));
      if (
        (e().status === "scheduled" && now() >= e().start) ||
        (e().status === "active" && now() >= e().end) ||
        (e().status === "published" && e().claimBy > 0 && now() >= e().claimBy)
      )
        props.reload?.();
    }, 1000);
    return () => window.clearInterval(timer);
  });
  const share = async () => {
    try {
      await navigator.clipboard.writeText(window.location.href);
      setNotice(t("copied"));
    } catch {
      setNotice(t("copyError"));
    }
  };
  return (
    <article class="panel event-card">
      <Show
        when={props.demo}
        fallback={
          <div class="event-toolbar">
            <button class="quiet-button" onClick={() => void share()}>
              <Share2 size={15} />
              {t("share")}
            </button>
          </div>
        }
      >
        <div class="event-toolbar">
          <span class="demo-label">{t("demo")}</span>
          <Show when={isPublished()}>
            <a class="quiet-button" href={path("/demo")}>
              <ArrowLeft size={14} />
              {t("demoActive")}
            </a>
          </Show>
        </div>
      </Show>
      <Show
        when={!isPublished()}
        fallback={
          <div class="results-card">
            <div class="row spread">
              <h1>{e().title}</h1>
              <Status value={e().status} />
            </div>
            <div class="result-metrics">
              <div>
                <span>{t("winnerCount")}</span>
                <strong>
                  {t("people", { count: e().winners?.length ?? 0 })}
                </strong>
              </div>
              <div>
                <span>{t("claimed")}</span>
                <strong>
                  {e().winners?.filter((w) =>
                    ["claimed", "fulfilled", "processing"].includes(w.status),
                  ).length ?? 0}{" "}
                  / {e().winners?.length ?? 0}
                </strong>
              </div>
            </div>
            <section class="result-list">
              <h2>{t("winners")}</h2>
              <For each={e().winners} fallback={<Empty />}>
                {(winner) => (
                  <div class="winner-row">
                    <span class="avatar">
                      <UserRound size={17} />
                    </span>
                    <div class="winner-name">
                      <strong>{winner.name}</strong>
                      <span>
                        {winner.award && winner.award !== winner.prize
                          ? winner.award + " · "
                          : ""}
                        {winner.prize}
                      </span>
                      <WinnerComment
                        comment={winner.comment}
                        publishedAt={winner.commentPublishedAt}
                        zone={e().zone}
                      />
                    </div>
                    <Status value={winner.status} />
                  </div>
                )}
              </For>
            </section>
            <Show when={!props.demo && e().status === "published"}>
              <a
                class="button-red block-button result-claim"
                href={path("/my/prizes")}
              >
                <Play size={20} />
                {t("verify")}
              </a>
            </Show>
            <Show when={e().status === "completed"}>
              <p class="date-line">{t("completedHelp")}</p>
            </Show>
          </div>
        }
      >
        <div class="event-hero">
          <Status value={status()} />
          <div class="hero-heading">
            <div>
              <h1>{e().title}</h1>
              <Show when={e().organizer}>
                <p>{e().organizer}</p>
              </Show>
            </div>
            <Show when={e().cover || e().videoImage} fallback={<GiveawayArt />}>
              <img
                class="hero-cover"
                src={e().cover || e().videoImage}
                alt=""
              />
            </Show>
          </div>
          <Show
            when={
              ["active", "scheduled"].includes(e().status) && remaining() > 0
            }
          >
            <div class="countdown-title">
              <Clock3 size={14} />
              {t(e().status === "scheduled" ? "startsIn" : "closesIn")}
            </div>
            <div class="countdown">
              <For each={timeLabels}>
                {(label, i) => (
                  <div class="time-cell">
                    <strong>{duration(remaining())[i()]}</strong>
                    <span>{t(label)}</span>
                  </div>
                )}
              </For>
            </div>
          </Show>
        </div>
        <section class="event-section prize-section">
          <h2>{t("eventPrizes")}</h2>
          <For each={e().awards}>
            {(award) => (
              <div class="prize-row">
                <Show
                  when={award.image}
                  fallback={
                    <span class="prize-icon">
                      <Gift size={22} />
                    </span>
                  }
                >
                  <img class="prize-icon" src={award.image} alt="" />
                </Show>
                <div>
                  <h3>
                    {award.name && award.name !== award.prizeName
                      ? award.name + " · "
                      : ""}
                    {award.prizeName}
                  </h3>
                  <p>
                    {t("quantityText", { count: award.quantity })}
                    {award.valueLabel ? " · " + award.valueLabel : ""}
                  </p>
                </div>
              </div>
            )}
          </For>
        </section>
        <section class="event-section">
          <Show when={status() === "active" && (props.demo || e().video)}>
            <p class="entry-description">{t("entryDescription")}</p>
          </Show>
          <Show when={props.demo}>
            <a class="button-red block-button" href={path("/demo/results")}>
              {t("demoResults")}
              <ArrowRight size={16} />
            </a>
          </Show>
          <Show when={e().video}>
            <a
              class={
                status() === "active"
                  ? "button-red block-button"
                  : "button-secondary block-button"
              }
              href={"https://www.youtube.com/watch?v=" + e().video}
              target="_blank"
              rel="noreferrer"
              title={e().videoTitle || undefined}
            >
              <Play size={20} />
              {t(status() === "active" ? "enter" : "viewVideo")}
              <ArrowUpRight size={16} />
            </a>
          </Show>
          <div class="date-line">
            <CalendarClock size={16} />
            <span>
              {t("ends")} · {when(e().end, e().zone, lang())} ({e().zone})
            </span>
          </div>
        </section>
      </Show>
      <Show when={!props.demo}>
        <details class="event-rules">
          <summary>{t("rules")}</summary>
          <div class="details-body">
            <Show when={e().description}>
              <p>{e().description}</p>
            </Show>
            <Show when={e().rules}>
              <p>{e().rules}</p>
            </Show>
            <p>
              {t("starts")} · {when(e().start, e().zone, lang())}
            </p>
            <Show when={e().drawAt}>
              <p>
                {t("drawTime")} · {when(e().drawAt, e().zone, lang())}
              </p>
            </Show>
            <Show when={e().claimBy}>
              <p>
                {t("claimBy")} · {when(e().claimBy, e().zone, lang())}
              </p>
            </Show>
            <p>{t("free")}</p>
          </div>
        </details>
      </Show>
      <Show when={notice()}>
        <p class="notice" role="status">
          {notice()}
        </p>
      </Show>
    </article>
  );
}

export function Home() {
  const { t, path, lang } = useLocale();
  const settings = useData(() => request<Settings>("/settings"));
  const data = useData(() => request<Event[]>("/giveaways"));
  const [filter, setFilter] = createSignal("");
  const events = () =>
    (data.value() ?? []).filter(
      (item) => !filter() || item.status === filter(),
    );
  return (
    <>
      <Header brand={settings.value()?.name} />
      <main class="shell public-main">
        <Show when={!data.loading() || data.value()} fallback={<Skeleton />}>
          <Problem error={data.error()} retry={data.reload} />
          <Show when={!data.error()}>
            <Show when={data.value()?.length} fallback={<DemoEvent />}>
              <div class="page-heading row spread">
                <div>
                  <h1>{t("events")}</h1>
                </div>
                <SelectStatus
                  values={stateFilters}
                  value={filter()}
                  onChange={setFilter}
                />
              </div>
              <div class="event-stack">
                <For each={events()} fallback={<Empty />}>
                  {(item) => (
                    <a
                      class="panel event-tile"
                      href={path("/giveaways/" + item.slug)}
                    >
                      <Show
                        when={item.cover}
                        fallback={
                          <span class="tile-placeholder">
                            <Gift size={27} />
                          </span>
                        }
                      >
                        <img src={item.cover} alt="" />
                      </Show>
                      <div>
                        <Status value={item.status} />
                        <h2>{item.title}</h2>
                        <p>{item.awards.map((a) => a.prizeName).join(" · ")}</p>
                        <span class="tile-date">
                          {t("ends")} · {when(item.end, item.zone, lang())} ·{" "}
                          {t("people", { count: item.slots })}
                        </span>
                      </div>
                      <ArrowRight
                        class="tile-link"
                        size={16}
                        aria-hidden="true"
                      />
                    </a>
                  )}
                </For>
              </div>
            </Show>
          </Show>
        </Show>
      </main>
    </>
  );
}

export function Detail() {
  const params = useParams();
  const settings = useData(() => request<Settings>("/settings"));
  const data = useData(() =>
    request<Event>("/giveaways/" + encodeURIComponent(params.slug ?? "")),
  );
  return (
    <>
      <Header brand={settings.value()?.name} />
      <main class="shell public-main">
        <Problem error={data.error()} retry={data.reload} />
        <Show
          when={data.value()}
          keyed
          fallback={
            <Show when={data.loading()}>
              <Skeleton />
            </Show>
          }
        >
          {(item) => <EventCard event={item} reload={data.reload} />}
        </Show>
      </main>
    </>
  );
}

export function Demo(props: { results?: boolean }) {
  return (
    <>
      <Header />
      <main class="shell public-main">
        <DemoEvent results={props.results} />
      </main>
    </>
  );
}

export function MyPrizes() {
  const { t, path } = useLocale();
  const settings = useData(() => request<Settings>("/settings"));
  const data = useData(() => request<Win[]>("/me/prizes"));
  const action = createAsyncAction();
  const oauthFailure = () =>
    new URLSearchParams(window.location.search).get("oauth");
  const switchAccount = () =>
    action.run(async () => {
      await request("/auth/youtube/logout", "POST", {});
      data.reload();
      if (settings.value()?.oauth) window.location.href = oauthLink();
    });
  const oauthLink = () =>
    "/api/v1/auth/youtube?return=" + encodeURIComponent(path("/my/prizes"));
  return (
    <>
      <Header brand={settings.value()?.name} />
      <main class="shell public-main">
        <div class="panel page-panel">
          <div class="row spread">
            <h1>{t("my")}</h1>
            <Show when={data.value() && !data.error()}>
              <button
                class="button-secondary button-small"
                onClick={() => void switchAccount()}
                disabled={action.pending()}
              >
                {t("switchChannel")}
              </button>
            </Show>
          </div>
          <Problem error={action.error()} />
          <Show when={oauthFailure()}>
            {(key) => (
              <p class="notice error" role="alert">
                {t(key())}
              </p>
            )}
          </Show>
          <Show when={data.loading() && !data.value()}>
            <Skeleton />
          </Show>
          <Show when={data.error()?.status === 401}>
            <div class="claim-box">
              <Show
                when={settings.value()?.oauth}
                fallback={<p class="notice">{t("oauthConfig")}</p>}
              >
                <small>{t("dataUse")}</small>
                <PolicyNotice privacy={settings.value()?.privacy} />
                <a
                  class="button-red block-button"
                  href={oauthLink()}
                  target="_self"
                >
                  <Play size={19} />
                  {t("verify")}
                </a>
              </Show>
            </div>
          </Show>
          <Show when={data.error() && data.error()?.status !== 401}>
            <Problem error={data.error()} retry={data.reload} />
          </Show>
          <Show when={data.value() && !data.error()}>
            <For each={data.value()} fallback={<Empty>{t("noWins")}</Empty>}>
              {(win) => <ClaimRow win={win} />}
            </For>
          </Show>
          <Show when={settings.value()?.privacy}>
            <a
              class="quiet-button policy-link"
              href={settings.value()?.privacy}
              target="_blank"
              rel="noreferrer"
            >
              {t("privacy")}
            </a>
          </Show>
        </div>
      </main>
    </>
  );
}

function ClaimRow(props: { win: Win }) {
  const { t, lang, path } = useLocale();
  const action = createAsyncAction();
  const [contact, setContact] = createSignal("");
  const [content, setContent] = createSignal<Content>();
  const [manual, setManual] = createSignal(false);
  const [copied, setCopied] = createSignal("");
  const win = () => props.win;
  const pending = () => win().status === "unclaimed" && !content();
  const showContent = () =>
    action.run(async () => {
      const root = "/me/prizes/" + win().id;
      const response = pending()
        ? await request<Content>(root + "/claim", "POST", {
            contact: contact(),
          })
        : await request<Content>(root + "/content");
      setContent(response);
      setContact("");
      setManual(false);
    });
  const copy = async (value: string) => {
    try {
      await navigator.clipboard.writeText(value);
      setCopied(t("copied"));
    } catch {
      setCopied(t("copyError"));
    }
  };
  return (
    <section class="claim-row">
      <div class="prize-row">
        <span class="prize-icon">
          {win().kind === "code" ? <Ticket size={21} /> : <Trophy size={21} />}
        </span>
        <div>
          <h2>{win().prize}</h2>
          <p>
            <a href={path("/giveaways/" + win().slug)}>{win().event}</a> ·{" "}
            {win().award}
          </p>
          <Show when={win().claimBy}>
            <p>
              {t("claimBy")} · {when(win().claimBy, win().zone, lang())}
            </p>
          </Show>
        </div>
        <Status
          value={
            content()
              ? win().kind === "manual"
                ? "processing"
                : "claimed"
              : win().status
          }
        />
      </div>
      <WinnerComment
        comment={win().comment}
        publishedAt={win().commentPublishedAt}
        zone={win().zone}
      />
      <Problem error={action.error()} />
      <Show when={manual()}>
        <Field label={t("privateInfo")}>
          <textarea
            class="field"
            value={contact()}
            onInput={(e) => setContact(e.currentTarget.value)}
            maxlength={2000}
          />
        </Field>
      </Show>
      <Show when={!content() && win().status !== "expired"}>
        <button
          class={pending() ? "button-red" : "button-secondary"}
          type="button"
          disabled={action.pending() || (manual() && !contact().trim())}
          onClick={() =>
            pending() && win().kind === "manual" && !manual()
              ? setManual(true)
              : void showContent()
          }
        >
          {t(pending() ? "claim" : "viewPrize")}
          <ArrowDownRight size={16} />
        </button>
      </Show>
      <Show when={content()}>
        {(details) => (
          <div class="claim-box">
            <Show when={details().value}>
              {(value) => (
                <>
                  <code class="secret-value">{value()}</code>
                  <div class="button-row">
                    <button
                      class="button-secondary"
                      onClick={() => void copy(value())}
                    >
                      {t("copy")}
                    </button>
                    <Show when={details().kind === "link"}>
                      <a
                        class="button-primary"
                        href={value()}
                        target="_blank"
                        rel="noreferrer"
                      >
                        {t("openLink")}
                      </a>
                    </Show>
                  </div>
                </>
              )}
            </Show>
            <p>{details().instructions}</p>
            <Show when={details().expiry}>
              <p>
                {t("prizeExpiry")} ·{" "}
                {when(details().expiry, win().zone, lang())}
              </p>
            </Show>
            <Show when={copied()}>
              <small role="status">{copied()}</small>
            </Show>
          </div>
        )}
      </Show>
    </section>
  );
}

export function NotFound() {
  const { t, path } = useLocale();
  return (
    <>
      <Header />
      <main class="shell public-main">
        <div class="panel page-panel">
          <h1>{t("notFound")}</h1>
          <a class="back-link" href={path("/")}>
            <ArrowLeft size={16} />
            {t("home")}
          </a>
        </div>
      </main>
    </>
  );
}
