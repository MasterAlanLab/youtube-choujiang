import {
  ArrowLeft,
  ArrowUpRight,
  Check,
  Pencil,
  Plus,
  Trash2,
} from "@lucide/solid";
import { useNavigate, useParams, useSearchParams } from "@solidjs/router";
import { For, Show, createEffect, createSignal } from "solid-js";
import type {
  AdminEvent,
  AwardInput,
  Comment,
  EventInput,
  Prize,
} from "../api/types";
import {
  AdminConfirm,
  AdminDialog,
  AdminPageHeader,
  AdminPager,
  AdminSearch,
} from "../components/admin";
import { Empty, Field, Problem, Skeleton, Status } from "../components/common";
import { useLocale } from "../i18n";
import { ApiError, request } from "../lib/client";
import { createAsyncAction, useData } from "../lib/state";
import { dateInput, parseDateInput, when } from "../lib/time";
import { WinnerTable } from "./admin-prizes";

const workspaceTabs = [
  "basics",
  "sync",
  "candidates",
  "draw",
  "results",
  "claims",
] as const;
type WorkspaceTab = (typeof workspaceTabs)[number];
type EventAction = { label: string; command: string; destructive?: boolean };

export function EventEditor() {
  const params = useParams();
  const { t, path } = useLocale();
  const navigate = useNavigate();
  return (
    <Show
      when={params.id}
      keyed
      fallback={
        <>
          <a class="admin-row-action admin-back" href={path("/admin/events")}>
            <ArrowLeft size={16} />
            {t("backToEvents")}
          </a>
          <AdminPageHeader title={t("createEvent")} />
          <EventForm
            onClose={() => void navigate(path("/admin/events"))}
            onSaved={(id) =>
              void navigate(path("/admin/events/" + id), { replace: true })
            }
          />
        </>
      }
    >
      {(id) => <EventWorkspace id={id} />}
    </Show>
  );
}

function EventWorkspace(props: { id: string }) {
  const { t, path, lang } = useLocale();
  const data = useData(() =>
    request<AdminEvent>("/admin/giveaways/" + props.id),
  );
  const action = createAsyncAction();
  const [params] = useSearchParams<{ tab?: string }>();
  const [editing, setEditing] = createSignal(false);
  const [confirmation, setConfirmation] = createSignal<EventAction>();
  const [notice, setNotice] = createSignal("");
  const tab = () => workspaceTabs.find((key) => key === params.tab) ?? "basics";
  const tabPath = (key: WorkspaceTab) =>
    path("/admin/events/" + props.id) + (key === "basics" ? "" : "?tab=" + key);
  createEffect(
    () => data.value()?.syncState,
    (state) => {
      if (state !== "running") return;
      const timer = window.setInterval(data.reload, 1800);
      return () => window.clearInterval(timer);
    },
  );
  const confirm = (label: string, command: string, destructive = false) => {
    action.clear();
    setConfirmation({ label, command, destructive });
  };
  const operate = (command: string) =>
    action.run(async () => {
      await request("/admin/giveaways/" + props.id + "/" + command, "POST", {});
      setConfirmation(undefined);
      setNotice(t(command.startsWith("sync") ? "syncStarted" : "actionDone"));
      data.reload();
    });
  const canSync = (event: AdminEvent) =>
    ["scheduled", "active", "ended"].includes(event.status);
  const finalSync = (event: AdminEvent) =>
    event.syncState === "success" && event.syncAt >= event.end;
  return (
    <>
      <a class="admin-row-action admin-back" href={path("/admin/events")}>
        <ArrowLeft size={16} />
        {t("backToEvents")}
      </a>
      <Problem error={data.error()} retry={data.reload} />
      <Show
        when={data.value()}
        fallback={
          <Show when={data.loading()}>
            <Skeleton />
          </Show>
        }
      >
        {(event) => (
          <>
            <AdminPageHeader
              title={event().title}
              status={<Status value={event().status} />}
            >
              <div class="button-row admin-header-actions">
                <Show when={event().status === "draft"}>
                  <button
                    type="button"
                    class="button-secondary"
                    onClick={() => setEditing(true)}
                  >
                    <Pencil size={15} />
                    {t("edit")}
                  </button>
                  <button
                    type="button"
                    class="button-primary"
                    disabled={action.pending()}
                    onClick={() => confirm("publishEvent", "publish")}
                  >
                    {t("publishEvent")}
                  </button>
                </Show>
                <Show when={event().visible && event().status !== "draft"}>
                  <a
                    class="button-secondary"
                    href={path("/giveaways/" + event().slug)}
                    target="_blank"
                    rel="noreferrer"
                  >
                    {t("preview")}
                    <ArrowUpRight size={15} />
                  </a>
                </Show>
              </div>
            </AdminPageHeader>
            <Show when={!confirmation()}>
              <Problem error={action.error()} />
            </Show>
            <Show when={notice()}>
              <p class="admin-feedback" role="status">
                {notice()}
              </p>
            </Show>
            <nav class="admin-tabs" aria-label={t("events")}>
              <For each={workspaceTabs}>
                {(key) => (
                  <a
                    href={tabPath(key)}
                    aria-current={tab() === key ? "page" : undefined}
                  >
                    {t(key)}
                  </a>
                )}
              </For>
            </nav>
            <Show when={tab() === "basics"}>
              <EventOverview
                event={event()}
                cancel={
                  canSync(event()) || event().status === "draft"
                    ? () => confirm("cancelEvent", "cancel", true)
                    : undefined
                }
              />
            </Show>
            <Show when={tab() === "sync"}>
              <section class="admin-surface">
                <div class="admin-section-heading">
                  <div class="admin-page-title">
                    <h2>{t("sync")}</h2>
                    <Show when={event().syncState}>
                      <Status value={event().syncState} />
                    </Show>
                  </div>
                  <Show when={canSync(event())}>
                    <div class="button-row">
                      <Show
                        when={
                          event().status !== "ended" &&
                          !event().config.replies &&
                          event().syncState === "success"
                        }
                      >
                        <button
                          type="button"
                          class="button-secondary"
                          disabled={action.pending()}
                          onClick={() => void operate("sync?mode=incremental")}
                        >
                          {t("incremental")}
                        </button>
                      </Show>
                      <button
                        type="button"
                        class="button-primary"
                        disabled={
                          action.pending() || event().syncState === "running"
                        }
                        onClick={() => void operate("sync")}
                      >
                        {t("fullSync")}
                      </button>
                    </div>
                  </Show>
                </div>
                <dl class="admin-facts">
                  <dt>{t("syncedAt")}</dt>
                  <dd>{when(event().syncAt, event().zone, lang())}</dd>
                  <dt>{t("commentCount")}</dt>
                  <dd>{event().syncCount}</dd>
                  <dt>{t("eligible")}</dt>
                  <dd>{event().eligible}</dd>
                </dl>
                <Show when={event().syncError}>
                  <p class="admin-section-callout notice error">
                    {t(event().syncError)}
                  </p>
                </Show>
              </section>
            </Show>
            <Show when={tab() === "candidates"}>
              <CandidateTable id={props.id} zone={event().zone} />
            </Show>
            <Show when={tab() === "draw"}>
              <section class="admin-surface">
                <div class="admin-section-heading">
                  <h2>{t("draw")}</h2>
                  <Show when={event().status === "ended"}>
                    <button
                      type="button"
                      class="button-primary"
                      disabled={action.pending() || !finalSync(event())}
                      onClick={() => confirm("draw", "draw")}
                    >
                      {t("draw")}
                    </button>
                  </Show>
                  <Show when={event().status === "drawn"}>
                    <button
                      type="button"
                      class="button-primary"
                      disabled={action.pending()}
                      onClick={() =>
                        confirm("publishResults", "publish-results")
                      }
                    >
                      {t("publishResults")}
                    </button>
                  </Show>
                </div>
                <dl class="admin-facts">
                  <dt>{t("eligible")}</dt>
                  <dd>{event().eligible}</dd>
                  <dt>{t("slots")}</dt>
                  <dd>{event().slots}</dd>
                  <Show when={event().digest}>
                    <dt>{t("drawHash")}</dt>
                    <dd>
                      <code>{event().digest}</code>
                    </dd>
                  </Show>
                </dl>
                <Show when={event().status === "ended" && !finalSync(event())}>
                  <div class="admin-section-callout">
                    <p>{t("syncHelp")}</p>
                    <a class="admin-row-action" href={tabPath("sync")}>
                      {t("sync")}
                      <ArrowUpRight size={14} />
                    </a>
                  </div>
                </Show>
              </section>
            </Show>
            <Show when={tab() === "results" || tab() === "claims"}>
              <WinnerTable
                eventId={props.id}
                mode={tab() === "claims" ? "claims" : "winners"}
              />
            </Show>
            <Show when={editing()}>
              <EventForm
                event={event()}
                onClose={() => setEditing(false)}
                onSaved={() => {
                  setEditing(false);
                  setNotice(t("actionDone"));
                  data.reload();
                }}
              />
            </Show>
            <Show when={confirmation()} keyed>
              {(choice) => (
                <AdminConfirm
                  title={t(choice.label)}
                  subject={event().title}
                  destructive={choice.destructive}
                  busy={action.pending()}
                  error={action.error()}
                  onClose={() => {
                    action.clear();
                    setConfirmation(undefined);
                  }}
                  onConfirm={() => void operate(choice.command)}
                />
              )}
            </Show>
          </>
        )}
      </Show>
    </>
  );
}

function EventOverview(props: { event: AdminEvent; cancel?: () => void }) {
  const { t, lang } = useLocale();
  return (
    <section class="admin-surface">
      <div class="admin-section-heading">
        <h2>{t("basics")}</h2>
        <Show when={props.cancel}>
          <button
            type="button"
            class="admin-row-action danger"
            onClick={() => props.cancel?.()}
          >
            {t("cancelEvent")}
          </button>
        </Show>
      </div>
      <dl class="admin-facts">
        <dt>{t("sourceVideo")}</dt>
        <dd>
          <a
            class="admin-row-action"
            href={"https://www.youtube.com/watch?v=" + props.event.video}
            target="_blank"
            rel="noreferrer"
          >
            {props.event.videoTitle || props.event.video}
            <ArrowUpRight size={14} />
          </a>
        </dd>
        <dt>{t("starts")}</dt>
        <dd>{when(props.event.start, props.event.zone, lang())}</dd>
        <dt>{t("ends")}</dt>
        <dd>{when(props.event.end, props.event.zone, lang())}</dd>
        <dt>{t("zone")}</dt>
        <dd>{props.event.zone}</dd>
        <Show when={props.event.drawAt}>
          <dt>{t("drawTime")}</dt>
          <dd>{when(props.event.drawAt, props.event.zone, lang())}</dd>
        </Show>
        <Show when={props.event.claimBy}>
          <dt>{t("claimBy")}</dt>
          <dd>{when(props.event.claimBy, props.event.zone, lang())}</dd>
        </Show>
        <Show when={props.event.rules}>
          <dt>{t("rules")}</dt>
          <dd>{props.event.rules}</dd>
        </Show>
      </dl>
      <div class="admin-section-heading divider">
        <h2>{t("awards")}</h2>
      </div>
      <div class="table-scroller">
        <table class="data-table">
          <thead>
            <tr>
              <th>{t("awardName")}</th>
              <th>{t("prizeName")}</th>
              <th>{t("slots")}</th>
            </tr>
          </thead>
          <tbody>
            <For each={props.event.awards}>
              {(award) => (
                <tr>
                  <td>{award.name}</td>
                  <td>{award.prizeName}</td>
                  <td>{award.quantity}</td>
                </tr>
              )}
            </For>
          </tbody>
        </table>
      </div>
    </section>
  );
}

const formSteps = ["basics", "schedule", "awards", "entryRules"] as const;
const defaultRules = {
  replies: false,
  excludeOwner: true,
  excludedChannels: [],
  keyword: "",
  multiple: false,
  history: false,
  historyEvent: "",
  historyFrom: 0,
  historyTo: 0,
};

function EventForm(props: {
  event?: AdminEvent;
  onClose: () => void;
  onSaved: (id: string) => void;
}) {
  const { t, path } = useLocale();
  const prizes = useData(() => request<Prize[]>("/admin/prizes"));
  const history = useData(() => request<AdminEvent[]>("/admin/giveaways"));
  const action = createAsyncAction();
  const [step, setStep] = createSignal(0);
  const [problem, setProblem] = createSignal("");
  const [zone, setZone] = createSignal(props.event?.zone ?? "Asia/Shanghai");
  const [awards, setAwards] = createSignal<AwardInput[]>(
    props.event?.awards ?? [],
  );
  const [editAward, setEditAward] = createSignal<number>();
  const [historyEnabled, setHistoryEnabled] = createSignal(
    props.event?.config.history ?? false,
  );
  const sections: HTMLElement[] = [];
  let body!: HTMLDivElement;
  const changeStep = (index: number) => {
    setStep(index);
    requestAnimationFrame(() => {
      if (!body.isConnected) return;
      body.scrollTop = 0;
      const top = sections[index].getBoundingClientRect().top;
      if (!props.event && (top < 65 || top > window.innerHeight - 90)) {
        body.scrollIntoView({ block: "start" });
      }
    });
  };
  const config = () => props.event?.config ?? defaultRules;
  const dateValue = (seconds?: number) =>
    seconds ? dateInput(seconds, props.event?.zone ?? "Asia/Shanghai") : "";
  const readDates = (form: FormData) => {
    const parse = (key: string) =>
      parseDateInput(String(form.get(key) ?? ""), zone());
    return {
      start: parse("start"),
      end: parse("end"),
      drawAt: parse("drawAt"),
      claimBy: parse("claimBy"),
    };
  };
  const validate = (index: number, form: FormData) => {
    const invalid = sections[index].querySelector<
      HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement
    >("input:invalid, select:invalid, textarea:invalid");
    if (invalid) {
      changeStep(index);
      requestAnimationFrame(() => invalid.reportValidity());
      return false;
    }
    if (formSteps[index] === "schedule") {
      try {
        const { start, end, drawAt, claimBy } = readDates(form);
        if (
          start > 0 &&
          end > start &&
          (!drawAt || drawAt >= end) &&
          (!claimBy || claimBy > Math.max(end, drawAt))
        )
          return true;
      } catch {
        // Invalid time zones and missing local times share the date validation message.
      }
      changeStep(index);
      setProblem(t("badDates"));
      return false;
    }
    if (formSteps[index] === "awards" && awards().length === 0) {
      changeStep(index);
      setProblem(t("selectAward"));
      return false;
    }
    return true;
  };
  const submit = (event: SubmitEvent & { currentTarget: HTMLFormElement }) => {
    event.preventDefault();
    setProblem("");
    action.clear();
    const form = new FormData(event.currentTarget);
    if (step() < formSteps.length - 1) {
      if (validate(step(), form)) changeStep(step() + 1);
      return;
    }
    if (!formSteps.every((_, index) => validate(index, form))) return;
    const text = (key: string) => String(form.get(key) ?? "").trim();
    void action.run(async () => {
      const dates = readDates(form);
      let historyFrom: number, historyTo: number;
      try {
        const date = (key: string) => parseDateInput(text(key), zone());
        historyFrom = date("historyFrom");
        historyTo = date("historyTo");
      } catch {
        throw new ApiError("", 400, "badDates");
      }
      const payload: EventInput = {
        slug: text("slug"),
        title: text("title"),
        organizer: text("organizer"),
        cover: text("cover"),
        summary: text("summary"),
        description: text("description"),
        rules: text("rules"),
        video: text("video"),
        zone: zone(),
        ...dates,
        visible: form.has("visible"),
        awards: awards(),
        config: {
          replies: form.has("replies"),
          excludeOwner: form.has("excludeOwner"),
          multiple: form.has("multiple"),
          excludedChannels: text("excluded").split(/\s+/).filter(Boolean),
          keyword: text("keyword"),
          history: historyEnabled(),
          historyEvent: text("historyEvent"),
          historyFrom,
          historyTo,
        },
      };
      const id = props.event?.id;
      const response = await request<{ id: string }>(
        "/admin/giveaways" + (id ? "/" + id : ""),
        id ? "PATCH" : "POST",
        payload,
      );
      props.onSaved(response.id);
    });
  };
  const form = () => (
    <form class="admin-editor-form" novalidate onSubmit={submit}>
      <ol class="admin-steps" aria-label={t("events")}>
        <For each={formSteps}>
          {(name, i) => (
            <li aria-current={step() === i() ? "step" : undefined}>
              <button
                type="button"
                disabled={i() >= step() || action.pending()}
                onClick={() => {
                  setProblem("");
                  action.clear();
                  changeStep(i());
                }}
              >
                <span>{i() < step() ? <Check size={14} /> : i() + 1}</span>
                {t(name)}
              </button>
            </li>
          )}
        </For>
      </ol>
      <div class="admin-editor-body" ref={body} inert={action.pending()}>
        <section
          hidden={step() !== 0}
          ref={(element) => {
            sections[0] = element;
          }}
        >
          <h2>{t("basics")}</h2>
          <div class="admin-fields paired">
            <Field label={t("title")}>
              <input
                class="field"
                name="title"
                required
                value={props.event?.title ?? ""}
              />
            </Field>
            <Field label={t("slug")}>
              <input
                class="field"
                name="slug"
                required
                pattern="[a-z0-9]+(-[a-z0-9]+)*"
                value={props.event?.slug ?? ""}
              />
            </Field>
            <Field label={t("video")} wide>
              <input
                class="field"
                name="video"
                required
                value={props.event?.video ?? ""}
              />
            </Field>
            <Field label={t("organizer")}>
              <input
                class="field"
                name="organizer"
                value={props.event?.organizer ?? ""}
              />
            </Field>
            <Field label={t("cover")}>
              <input
                class="field"
                name="cover"
                type="url"
                value={props.event?.cover ?? ""}
              />
            </Field>
            <Field label={t("summary")} wide>
              <input
                class="field"
                name="summary"
                value={props.event?.summary ?? ""}
              />
            </Field>
            <Field label={t("description")} wide>
              <textarea
                class="field"
                name="description"
                value={props.event?.description ?? ""}
              />
            </Field>
            <label class="check wide">
              <input
                type="checkbox"
                name="visible"
                checked={props.event?.visible ?? true}
              />
              {t("visible")}
            </label>
          </div>
        </section>
        <section
          hidden={step() !== 1}
          ref={(element) => {
            sections[1] = element;
          }}
        >
          <h2>{t("schedule")}</h2>
          <div class="admin-fields paired">
            <Field label={t("zone")} wide>
              <input
                class="field"
                name="zone"
                required
                value={zone()}
                onInput={(e) => setZone(e.currentTarget.value)}
              />
            </Field>
            <Field label={t("starts")}>
              <input
                class="field"
                name="start"
                type="datetime-local"
                required
                value={dateValue(props.event?.start)}
              />
            </Field>
            <Field label={t("ends")}>
              <input
                class="field"
                name="end"
                type="datetime-local"
                required
                value={dateValue(props.event?.end)}
              />
            </Field>
            <Field label={t("drawTime")}>
              <input
                class="field"
                name="drawAt"
                type="datetime-local"
                value={dateValue(props.event?.drawAt)}
              />
            </Field>
            <Field label={t("claimBy")}>
              <input
                class="field"
                name="claimBy"
                type="datetime-local"
                value={dateValue(props.event?.claimBy)}
              />
            </Field>
          </div>
        </section>
        <section
          hidden={step() !== 2}
          ref={(element) => {
            sections[2] = element;
          }}
        >
          <div class="row spread">
            <h2>{t("awards")}</h2>
            <button
              type="button"
              class="button-secondary button-small"
              disabled={!prizes.value()?.some((item) => item.enabled)}
              onClick={() => setEditAward(-1)}
            >
              <Plus size={16} />
              {t("addAward")}
            </button>
          </div>
          <Problem error={prizes.error()} retry={prizes.reload} />
          <Show
            when={
              prizes.value() && !prizes.value()?.some((item) => item.enabled)
            }
          >
            <div class="admin-section-callout">
              <p>{t("noAvailablePrizes")}</p>
              <a
                class="admin-row-action"
                href={path("/admin/prizes")}
                target="_blank"
                rel="noreferrer"
              >
                {t("prizes")}
                <ArrowUpRight size={14} />
              </a>
              <button
                class="admin-row-action"
                type="button"
                onClick={prizes.reload}
              >
                {t("retry")}
              </button>
            </div>
          </Show>
          <div class="table-scroller admin-award-table">
            <table class="data-table">
              <thead>
                <tr>
                  <th>{t("awardName")}</th>
                  <th>{t("prizeName")}</th>
                  <th>{t("slots")}</th>
                  <th class="admin-column-actions">{t("actions")}</th>
                </tr>
              </thead>
              <tbody>
                <For
                  each={awards()}
                  fallback={
                    <tr>
                      <td colspan={4}>
                        <Empty />
                      </td>
                    </tr>
                  }
                >
                  {(award, i) => (
                    <tr>
                      <td>{award.name}</td>
                      <td>
                        {prizes.value()?.find((p) => p.id === award.prizeId)
                          ?.name ?? "—"}
                      </td>
                      <td>{award.quantity}</td>
                      <td class="admin-column-actions">
                        <div class="table-actions">
                          <button
                            type="button"
                            class="admin-row-action"
                            onClick={() => setEditAward(i())}
                          >
                            {t("edit")}
                          </button>
                          <button
                            type="button"
                            class="icon-button danger"
                            aria-label={t("remove")}
                            onClick={() => {
                              const index = i();
                              setAwards((all) =>
                                all.filter((_, n) => n !== index),
                              );
                            }}
                          >
                            <Trash2 size={15} />
                          </button>
                        </div>
                      </td>
                    </tr>
                  )}
                </For>
              </tbody>
            </table>
          </div>
        </section>
        <section
          hidden={step() !== 3}
          ref={(element) => {
            sections[3] = element;
          }}
        >
          <h2>{t("entryRules")}</h2>
          <div class="admin-fields">
            <Field label={t("rules")}>
              <textarea
                class="field"
                name="rules"
                value={props.event?.rules ?? ""}
              />
            </Field>
            <Field label={t("keyword")}>
              <input class="field" name="keyword" value={config().keyword} />
            </Field>
            <Field label={t("excluded")}>
              <textarea
                class="field"
                name="excluded"
                value={config().excludedChannels?.join("\n") ?? ""}
              />
            </Field>
            <label class="check">
              <input
                type="checkbox"
                name="replies"
                checked={config().replies}
              />
              {t("allowReplies")}
            </label>
            <label class="check">
              <input
                type="checkbox"
                name="excludeOwner"
                checked={config().excludeOwner}
              />
              {t("excludeOwner")}
            </label>
            <label class="check">
              <input
                type="checkbox"
                name="multiple"
                checked={config().multiple}
              />
              {t("multiple")}
            </label>
            <label class="check">
              <input
                type="checkbox"
                checked={historyEnabled()}
                onChange={(event) =>
                  setHistoryEnabled(event.currentTarget.checked)
                }
              />
              {t("filterHistory")}
            </label>
            <fieldset
              class="admin-fields paired admin-conditional-fields"
              hidden={!historyEnabled()}
              disabled={!historyEnabled()}
            >
              <Problem error={history.error()} retry={history.reload} />
              <Field label={t("events")} wide>
                <select class="field" name="historyEvent">
                  <option value="">{t("allHistory")}</option>
                  <For
                    each={history
                      .value()
                      ?.filter((item) => item.id !== props.event?.id)}
                  >
                    {(item) => (
                      <option
                        value={item.id}
                        selected={item.id === config().historyEvent}
                      >
                        {item.title}
                      </option>
                    )}
                  </For>
                </select>
              </Field>
              <Field label={t("historyFrom")}>
                <input
                  class="field"
                  name="historyFrom"
                  type="datetime-local"
                  value={dateValue(config().historyFrom)}
                />
              </Field>
              <Field label={t("historyTo")}>
                <input
                  class="field"
                  name="historyTo"
                  type="datetime-local"
                  value={dateValue(config().historyTo)}
                />
              </Field>
            </fieldset>
          </div>
        </section>
        <Show when={problem()}>
          <p class="notice error" role="alert">
            {problem()}
          </p>
        </Show>
        <Problem error={action.error()} />
      </div>
      <div class="admin-modal-actions">
        <button
          type="button"
          class="button-secondary"
          disabled={action.pending()}
          onClick={() => {
            setProblem("");
            action.clear();
            if (step()) changeStep(step() - 1);
            else props.onClose();
          }}
        >
          {t(step() ? "previousStep" : "cancel")}
        </button>
        <button
          type="submit"
          class="button-primary"
          disabled={action.pending()}
        >
          {t(
            action.pending()
              ? "working"
              : step() < formSteps.length - 1
                ? "nextStep"
                : "save",
          )}
        </button>
      </div>
    </form>
  );
  return (
    <>
      <Show
        when={props.event}
        fallback={
          <section class="admin-surface admin-editor">{form()}</section>
        }
      >
        <AdminDialog
          title={t("editEvent")}
          busy={action.pending()}
          wide
          onClose={props.onClose}
        >
          {form()}
        </AdminDialog>
      </Show>
      <Show when={editAward() !== undefined}>
        <AwardForm
          current={awards()[editAward() ?? -1]}
          prizes={prizes.value() ?? []}
          onClose={() => setEditAward(undefined)}
          onSave={(item) => {
            const index = editAward();
            if (index === undefined) return;
            setAwards((all) =>
              index < 0
                ? [...all, item]
                : all.map((old, i) => (i === index ? item : old)),
            );
            setProblem("");
            setEditAward(undefined);
          }}
        />
      </Show>
    </>
  );
}

function AwardForm(props: {
  current?: AwardInput;
  prizes: Prize[];
  onClose: () => void;
  onSave: (input: AwardInput) => void;
}) {
  const { t } = useLocale();
  const submit = (event: SubmitEvent & { currentTarget: HTMLFormElement }) => {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    props.onSave({
      name: String(form.get("name") ?? "").trim(),
      prizeId: String(form.get("prize") ?? ""),
      quantity: Number(form.get("quantity")),
    });
  };
  return (
    <AdminDialog
      title={t(props.current ? "edit" : "addAward")}
      onClose={props.onClose}
    >
      <form class="admin-modal-form" onSubmit={submit}>
        <div class="admin-modal-body admin-fields">
          <Field label={t("awardName")}>
            <input
              class="field"
              name="name"
              required
              value={props.current?.name ?? ""}
            />
          </Field>
          <Field label={t("prizeName")}>
            <select class="field" name="prize" required>
              <option value="">{t("selectPrize")}</option>
              <For each={props.prizes}>
                {(prize) => (
                  <option
                    value={prize.id}
                    selected={props.current?.prizeId === prize.id}
                    disabled={!prize.enabled}
                  >
                    {prize.name}
                  </option>
                )}
              </For>
            </select>
          </Field>
          <Field label={t("slots")}>
            <input
              class="field"
              name="quantity"
              type="number"
              min="1"
              max="500"
              required
              value={props.current?.quantity ?? 1}
            />
          </Field>
        </div>
        <div class="admin-modal-actions">
          <button
            type="button"
            class="button-secondary"
            onClick={props.onClose}
          >
            {t("cancel")}
          </button>
          <button type="submit" class="button-primary">
            {t("save")}
          </button>
        </div>
      </form>
    </AdminDialog>
  );
}

function CandidateTable(props: { id: string; zone: string }) {
  const { t, lang } = useLocale();
  const [page, setPage] = createSignal(1);
  const [query, setQuery] = createSignal("");
  const data = useData(() =>
    request<Comment[]>(
      "/admin/giveaways/" +
        props.id +
        "/comments?page=" +
        page() +
        "&search=" +
        encodeURIComponent(query()),
    ),
  );
  return (
    <section class="admin-surface">
      <div class="admin-toolbar">
        <AdminSearch
          value={query()}
          onInput={(value) => {
            setPage(1);
            setQuery(value);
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
        <div class="table-scroller">
          <table class="data-table">
            <thead>
              <tr>
                <th>{t("author")}</th>
                <th>{t("comment")}</th>
                <th>{t("date")}</th>
                <th>{t("status")}</th>
              </tr>
            </thead>
            <tbody>
              <For
                each={data.value()?.slice(0, 50)}
                fallback={
                  <tr>
                    <td colspan={4}>
                      <Empty />
                    </td>
                  </tr>
                }
              >
                {(item) => (
                  <tr>
                    <td>{item.author || "—"}</td>
                    <td class="wrap-cell">{item.body}</td>
                    <td class="admin-nowrap">
                      {when(item.publishedAt, props.zone, lang())}
                    </td>
                    <td>
                      {t(
                        item.exclusion === "excluded"
                          ? "excludedReason"
                          : item.exclusion || "eligibleLabel",
                      )}
                    </td>
                  </tr>
                )}
              </For>
            </tbody>
          </table>
        </div>
        <AdminPager
          page={page()}
          pages={page() + ((data.value()?.length ?? 0) > 50 ? 1 : 0)}
          disabled={data.loading()}
          onPage={setPage}
        />
      </Show>
    </section>
  );
}
