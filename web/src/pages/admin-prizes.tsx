import { ArrowUpRight, Copy, Download, Pencil, Plus } from "@lucide/solid";
import { useSearchParams } from "@solidjs/router";
import { createSignal, For, Show } from "solid-js";
import type { AdminEvent, Prize, Stock, Win } from "../api/types";
import {
  AdminConfirm,
  AdminDialog,
  AdminPageHeader,
  AdminPager,
  AdminSearch,
  createAdminPagination,
} from "../components/admin";
import {
  Empty,
  Field,
  Problem,
  SelectStatus,
  Skeleton,
  Status,
} from "../components/common";
import { useLocale } from "../i18n";
import { WinnerComment } from "../components/winner-comment";
import { ApiError, request } from "../lib/client";
import { exportCSV, parseStockCSV } from "../lib/csv";
import { createAsyncAction, useData } from "../lib/state";
import { dateInput, parseDateInput, when } from "../lib/time";

export function AdminPrizes() {
  const { t } = useLocale();
  const data = useData(() => request<Prize[]>("/admin/prizes"));
  const [editing, setEditing] = createSignal<Prize | "new">();
  const [search, setSearch] = createSignal("");
  const [notice, setNotice] = createSignal("");
  const paging = createAdminPagination(() =>
    data
      .value()
      ?.filter((item) =>
        item.name.toLowerCase().includes(search().trim().toLowerCase()),
      ),
  );
  return (
    <>
      <AdminPageHeader title={t("prizes")}>
        <button
          class="button-primary"
          type="button"
          onClick={() => setEditing("new")}
        >
          <Plus size={17} />
          {t("newPrize")}
        </button>
      </AdminPageHeader>
      <Show when={notice()}>
        <p class="admin-feedback" role="status">
          {notice()}
        </p>
      </Show>
      <section class="admin-surface">
        <div class="admin-toolbar">
          <AdminSearch
            value={search()}
            onInput={(value) => {
              paging.reset();
              setSearch(value);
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
                  <th>{t("prizeName")}</th>
                  <th>{t("kind")}</th>
                  <th>{t("status")}</th>
                  <th class="admin-column-actions">{t("actions")}</th>
                </tr>
              </thead>
              <tbody>
                <For
                  each={paging.items()}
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
                      <td>
                        <strong>{item.name}</strong>
                        <Show when={item.summary}>
                          <small class="table-note">{item.summary}</small>
                        </Show>
                      </td>
                      <td>{t(item.kind)}</td>
                      <td>
                        <Status
                          value={item.enabled ? "available" : "disabled"}
                        />
                      </td>
                      <td class="admin-column-actions">
                        <button
                          type="button"
                          class="admin-row-action"
                          onClick={() => setEditing(item)}
                        >
                          <Pencil size={14} />
                          {t("edit")}
                        </button>
                      </td>
                    </tr>
                  )}
                </For>
              </tbody>
            </table>
          </div>
          <AdminPager
            page={paging.page()}
            pages={paging.pages()}
            total={paging.total()}
            onPage={paging.move}
          />
        </Show>
      </section>
      <Show when={editing()} keyed>
        {(item) => (
          <PrizeForm
            prize={item === "new" ? undefined : item}
            onClose={() => setEditing(undefined)}
            onSave={() => {
              setEditing(undefined);
              setNotice(t("actionDone"));
              data.reload();
            }}
          />
        )}
      </Show>
    </>
  );
}

function PrizeForm(props: {
  prize?: Prize;
  onSave: () => void;
  onClose: () => void;
}) {
  const { t } = useLocale();
  const [kind, setKind] = createSignal(props.prize?.kind ?? "code");
  const action = createAsyncAction();
  const submit = (event: SubmitEvent & { currentTarget: HTMLFormElement }) => {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    const text = (key: string) => String(form.get(key) ?? "").trim();
    void action.run(async () => {
      const payload = {
        name: text("name"),
        image: text("image"),
        summary: text("summary"),
        description: text("description"),
        valueLabel: text("valueLabel"),
        kind: kind(),
        instructions: text("instructions"),
        expiry: parseDateInput(text("expiry"), "UTC"),
        content: text("content"),
        enabled: form.has("enabled"),
      };
      const prize = props.prize;
      await request(
        "/admin/prizes" + (prize ? "/" + prize.id : ""),
        prize ? "PATCH" : "POST",
        payload,
      );
      props.onSave();
    });
  };
  return (
    <AdminDialog
      title={t(props.prize ? "editPrize" : "newPrize")}
      busy={action.pending()}
      onClose={props.onClose}
    >
      <form class="admin-modal-form" onSubmit={submit}>
        <div class="admin-modal-body">
          <fieldset class="admin-fields paired" disabled={action.pending()}>
            <Field label={t("prizeName")}>
              <input
                class="field"
                name="name"
                required
                value={props.prize?.name ?? ""}
              />
            </Field>
            <Field label={t("kind")}>
              <select
                class="field"
                value={kind()}
                disabled={Boolean(props.prize)}
                onChange={(e) => setKind(e.currentTarget.value)}
              >
                <For each={["code", "link", "text", "manual"]}>
                  {(key) => <option value={key}>{t(key)}</option>}
                </For>
              </select>
            </Field>
            <Field label={t("image")} wide>
              <input
                class="field"
                name="image"
                type="url"
                value={props.prize?.image ?? ""}
              />
            </Field>
            <Field label={t("value")}>
              <input
                class="field"
                name="valueLabel"
                value={props.prize?.valueLabel ?? ""}
              />
            </Field>
            <Field label={t("prizeExpiry") + " (UTC)"}>
              <input
                class="field"
                name="expiry"
                type="datetime-local"
                value={dateInput(props.prize?.expiry ?? 0, "UTC")}
              />
            </Field>
            <Field label={t("summary")} wide>
              <input
                class="field"
                name="summary"
                value={props.prize?.summary ?? ""}
              />
            </Field>
            <Field label={t("description")} wide>
              <textarea
                class="field"
                name="description"
                value={props.prize?.description ?? ""}
              />
            </Field>
            <Field label={t("instructions")} wide>
              <textarea
                class="field"
                name="instructions"
                value={props.prize?.instructions ?? ""}
              />
            </Field>
            <Show when={kind() === "link" || kind() === "text"}>
              <Field label={t("privateContent")} wide>
                <textarea
                  class="field"
                  name="content"
                  required={!props.prize?.hasContent}
                  placeholder={props.prize?.hasContent ? t("keepSecret") : ""}
                />
              </Field>
            </Show>
            <label class="check wide">
              <input
                type="checkbox"
                name="enabled"
                checked={props.prize?.enabled ?? true}
              />
              {t("enabled")}
            </label>
          </fieldset>
          <Problem error={action.error()} />
        </div>
        <div class="admin-modal-actions">
          <button
            class="button-secondary"
            type="button"
            disabled={action.pending()}
            onClick={props.onClose}
          >
            {t("cancel")}
          </button>
          <button
            class="button-primary"
            type="submit"
            disabled={action.pending()}
          >
            {t(action.pending() ? "working" : "save")}
          </button>
        </div>
      </form>
    </AdminDialog>
  );
}

const stockStatuses = [
  "available",
  "reserved",
  "claimed",
  "expired",
  "disabled",
];

export function Inventory() {
  const { t, lang } = useLocale();
  const prizes = useData(() => request<Prize[]>("/admin/prizes"));
  const data = useData(() => request<Stock[]>("/admin/inventory"));
  const [prize, setPrize] = createSignal("");
  const [status, setStatus] = createSignal("");
  const [search, setSearch] = createSignal("");
  const [summary, setSummary] = createSignal("");
  const [importing, setImporting] = createSignal(false);
  const [disabling, setDisabling] = createSignal<Stock>();
  const action = createAsyncAction();
  const filteredPrize = () =>
    data.value()?.filter((row) => !prize() || row.prizeId === prize());
  const paging = createAdminPagination(() =>
    filteredPrize()?.filter(
      (row) =>
        (!status() || row.status === status()) &&
        row.fingerprint.includes(search().trim().toLowerCase()),
    ),
  );
  const size = (state: string) =>
    filteredPrize()?.filter((row) => row.status === state).length ?? 0;
  const finishImport = (response: { added: number; duplicates: number }) => {
    setImporting(false);
    setSummary(t("stockAdded", response));
    data.reload();
  };
  return (
    <>
      <AdminPageHeader title={t("inventory")}>
        <button
          type="button"
          class="button-primary"
          onClick={() => setImporting(true)}
        >
          <Plus size={17} />
          {t("stockImport")}
        </button>
      </AdminPageHeader>
      <Problem
        error={data.error() || prizes.error()}
        retry={() => {
          data.reload();
          prizes.reload();
        }}
      />
      <Show when={summary()}>
        <p class="admin-feedback" role="status">
          {summary()}
        </p>
      </Show>
      <section class="admin-surface">
        <div class="admin-toolbar">
          <AdminSearch
            value={search()}
            onInput={(value) => {
              paging.reset();
              setSearch(value);
            }}
          />
          <select
            class="field filter"
            aria-label={t("prizeName")}
            value={prize()}
            onChange={(event) => {
              paging.reset();
              setPrize(event.currentTarget.value);
            }}
          >
            <option value="">{t("prizes")}</option>
            <For each={prizes.value()}>
              {(item) => <option value={item.id}>{item.name}</option>}
            </For>
          </select>
          <SelectStatus
            values={stockStatuses}
            value={status()}
            onChange={(value) => {
              paging.reset();
              setStatus(value);
            }}
          />
        </div>
        <Show
          when={data.value()}
          fallback={
            <Show when={data.loading()}>
              <Skeleton />
            </Show>
          }
        >
          <div class="admin-status-line">
            <div class="metric-inline">
              <For each={stockStatuses}>
                {(state) => (
                  <span>
                    {t(state)} <strong>{size(state)}</strong>
                  </span>
                )}
              </For>
            </div>
            <Show when={prize() && size("available") < 5}>
              <span class="admin-warning">{t("lowStock")}</span>
            </Show>
          </div>
          <div class="table-scroller">
            <table class="data-table">
              <thead>
                <tr>
                  <th>{t("prizeName")}</th>
                  <th>{t("stockFinger")}</th>
                  <th>{t("prizeExpiry")}</th>
                  <th>{t("status")}</th>
                  <th class="admin-column-actions">{t("actions")}</th>
                </tr>
              </thead>
              <tbody>
                <For
                  each={paging.items()}
                  fallback={
                    <tr>
                      <td colspan={5}>
                        <Empty />
                      </td>
                    </tr>
                  }
                >
                  {(row) => (
                    <tr>
                      <td>
                        {prizes.value()?.find((item) => item.id === row.prizeId)
                          ?.name || "—"}
                      </td>
                      <td>
                        <code>{row.fingerprint}</code>
                      </td>
                      <td class="admin-nowrap">
                        {when(row.expiry, "UTC", lang())}
                      </td>
                      <td>
                        <Status value={row.status} />
                      </td>
                      <td class="admin-column-actions">
                        <Show
                          when={
                            row.status === "available" ||
                            row.status === "expired"
                          }
                        >
                          <button
                            type="button"
                            class="admin-row-action danger"
                            onClick={() => {
                              action.clear();
                              setDisabling(row);
                            }}
                          >
                            {t("disable")}
                          </button>
                        </Show>
                      </td>
                    </tr>
                  )}
                </For>
              </tbody>
            </table>
          </div>
          <AdminPager
            page={paging.page()}
            pages={paging.pages()}
            total={paging.total()}
            onPage={paging.move}
          />
        </Show>
      </section>
      <Show when={importing()}>
        <InventoryImport
          prizes={(prizes.value() ?? []).filter((item) => item.kind === "code")}
          initialPrize={prize()}
          onClose={() => setImporting(false)}
          onSave={finishImport}
        />
      </Show>
      <Show when={disabling()}>
        {(row) => (
          <AdminConfirm
            title={t("disable")}
            subject={row().fingerprint}
            destructive
            busy={action.pending()}
            error={action.error()}
            onClose={() => setDisabling(undefined)}
            onConfirm={() =>
              void action.run(async () => {
                await request(
                  "/admin/inventory/" + row().id + "/disable",
                  "POST",
                  {},
                );
                setDisabling(undefined);
                setSummary(t("actionDone"));
                data.reload();
              })
            }
          />
        )}
      </Show>
    </>
  );
}

function InventoryImport(props: {
  prizes: Prize[];
  initialPrize: string;
  onClose: () => void;
  onSave: (response: { added: number; duplicates: number }) => void;
}) {
  const { t } = useLocale();
  const action = createAsyncAction();
  const submit = (event: SubmitEvent & { currentTarget: HTMLFormElement }) => {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    void action.run(async () => {
      const file = form.get("csv");
      const source = String(form.get("codes") ?? "");
      const expiry = parseDateInput(String(form.get("expiry") ?? ""), "UTC");
      let records = source
        .split(/\r?\n/)
        .map((code) => ({ code: code.trim(), expiry }))
        .filter((row) => row.code);
      if (file instanceof File && file.size) {
        try {
          records = records.concat(parseStockCSV(await file.text()));
        } catch {
          throw new ApiError("", 400, "invalid");
        }
      }
      const response = await request<{ added: number; duplicates: number }>(
        "/admin/prizes/" + form.get("prize") + "/inventory",
        "POST",
        records,
      );
      props.onSave(response);
    });
  };
  return (
    <AdminDialog
      title={t("stockImport")}
      busy={action.pending()}
      onClose={props.onClose}
    >
      <form class="admin-modal-form" onSubmit={submit}>
        <div class="admin-modal-body">
          <fieldset class="admin-fields" disabled={action.pending()}>
            <Field label={t("prizeName")}>
              <select class="field" name="prize" required>
                <option value="">{t("selectPrize")}</option>
                <For each={props.prizes}>
                  {(prize) => (
                    <option
                      value={prize.id}
                      selected={prize.id === props.initialPrize}
                    >
                      {prize.name}
                    </option>
                  )}
                </For>
              </select>
            </Field>
            <Field label={t("code")}>
              <textarea class="field" name="codes" spellcheck={false} />
            </Field>
            <Field label="CSV">
              <input
                class="field"
                name="csv"
                type="file"
                accept=".csv,text/csv"
              />
            </Field>
            <small class="table-note">{t("stockHelp")}</small>
            <Field label={t("prizeExpiry") + " (UTC)"}>
              <input class="field" type="datetime-local" name="expiry" />
            </Field>
          </fieldset>
          <Problem error={action.error()} />
        </div>
        <div class="admin-modal-actions">
          <button
            type="button"
            class="button-secondary"
            disabled={action.pending()}
            onClick={props.onClose}
          >
            {t("cancel")}
          </button>
          <button
            type="submit"
            class="button-primary"
            disabled={action.pending()}
          >
            {t(action.pending() ? "working" : "stockImport")}
          </button>
        </div>
      </form>
    </AdminDialog>
  );
}

type RecordMode = "winners" | "claims" | "notifications";

export function WinnerPage(props: { mode: RecordMode }) {
  const { t } = useLocale();
  return (
    <>
      <AdminPageHeader title={t(props.mode)} />
      <WinnerTable mode={props.mode} />
    </>
  );
}

export function WinnerTable(props: { mode: RecordMode; eventId?: string }) {
  const { t, lang, path } = useLocale();
  const data = useData(() => request<Win[]>("/admin/winners"));
  const events = useData(() =>
    props.eventId
      ? Promise.resolve([])
      : request<AdminEvent[]>("/admin/giveaways"),
  );
  const action = createAsyncAction();
  const fulfillment = createAsyncAction();
  const [params, setParams] = useSearchParams<{ status?: string }>();
  const [query, setQuery] = createSignal("");
  const [eventId, setEventId] = createSignal("");
  const [prize, setPrize] = createSignal("");
  const [notice, setNotice] = createSignal("");
  const [contact, setContact] = createSignal<Win>();
  const [confirm, setConfirm] = createSignal<Win>();
  const states = [
    "unclaimed",
    "claimed",
    "processing",
    "fulfilled",
    "expired",
    "unpublished",
  ];
  const status = () =>
    states.includes(params.status ?? "") ? (params.status ?? "") : "";
  const items = () =>
    data
      .value()
      ?.filter(
        (row) =>
          (!(props.eventId || eventId()) ||
            row.eventId === (props.eventId || eventId())) &&
          (!status() || row.status === status()) &&
          (!prize() || row.prize === prize()) &&
          (props.mode === "winners" || row.status !== "unpublished") &&
          (row.name + " " + row.comment)
            .toLowerCase()
            .includes(query().trim().toLowerCase()),
      );
  const paging = createAdminPagination(items);
  const markNotified = (id: string) =>
    action.run(async () => {
      await request("/admin/winners/" + id + "/notify", "POST", {});
      setNotice(t("actionDone"));
      data.reload();
    });
  const copyNotice = async (row: Win) => {
    const text = t("notice", {
      prize: row.prize,
      event: row.event,
      url: window.location.origin + path("/giveaways/" + row.slug),
      deadline: row.claimBy
        ? when(row.claimBy, row.zone, lang())
        : t("noDeadline"),
    });
    try {
      await navigator.clipboard.writeText(text);
      setNotice(t("copied"));
    } catch {
      setNotice(t("copyError"));
    }
  };
  const saveCSV = () =>
    exportCSV("giveaway-records.csv", [
      [
        t("author"),
        t("eventName"),
        t("awardName"),
        t("prizeName"),
        t("winningComment"),
        t("commentTime"),
        t("zone"),
        t("status"),
        t("drawTime"),
        t("claimed"),
      ],
      ...(items() ?? []).map((row) => [
        row.name,
        row.event,
        row.award,
        row.prize,
        row.comment,
        when(row.commentPublishedAt, row.zone, lang(), true),
        row.zone,
        t(row.status),
        when(row.drawnAt, row.zone, lang()),
        row.claimedAt ? when(row.claimedAt, row.zone, lang()) : "",
      ]),
    ]);
  return (
    <>
      <Problem
        error={action.error() || data.error() || events.error()}
        retry={data.error() ? data.reload : undefined}
      />
      <Show when={notice()}>
        <p class="admin-feedback" role="status">
          {notice()}
        </p>
      </Show>
      <section class="admin-surface">
        <div class="admin-toolbar">
          <AdminSearch
            value={query()}
            onInput={(value) => {
              paging.reset();
              setQuery(value);
            }}
          />
          <Show when={!props.eventId}>
            <select
              class="field filter"
              aria-label={t("events")}
              value={eventId()}
              onChange={(e) => {
                paging.reset();
                setEventId(e.currentTarget.value);
              }}
            >
              <option value="">{t("attendance")}</option>
              <For each={events.value()}>
                {(item) => <option value={item.id}>{item.title}</option>}
              </For>
            </select>
          </Show>
          <select
            class="field filter"
            aria-label={t("prizeName")}
            value={prize()}
            onChange={(e) => {
              paging.reset();
              setPrize(e.currentTarget.value);
            }}
          >
            <option value="">{t("prizes")}</option>
            <For
              each={[
                ...new Set((data.value() ?? []).map((item) => item.prize)),
              ]}
            >
              {(item) => <option value={item}>{item}</option>}
            </For>
          </select>
          <SelectStatus
            values={states}
            value={status()}
            onChange={(value) => {
              paging.reset();
              setParams({ status: value || undefined }, { scroll: false });
            }}
          />
          <button
            class="button-secondary button-small"
            type="button"
            disabled={!items()?.length}
            onClick={saveCSV}
          >
            <Download size={15} />
            {t("exportRecords")}
          </button>
        </div>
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
                  <th>{t("winningComment")}</th>
                  <th>{t("eventName")}</th>
                  <th>{t("prizeName")}</th>
                  <th>{t("status")}</th>
                  <th class="admin-column-actions">{t("actions")}</th>
                </tr>
              </thead>
              <tbody>
                <For
                  each={paging.items()}
                  fallback={
                    <tr>
                      <td colspan={6}>
                        <Empty />
                      </td>
                    </tr>
                  }
                >
                  {(row) => (
                    <tr>
                      <td>
                        <strong>{row.name}</strong>
                      </td>
                      <td class="winner-comment-cell">
                        <WinnerComment
                          comment={row.comment}
                          publishedAt={row.commentPublishedAt}
                          zone={row.zone}
                          compact
                        />
                      </td>
                      <td>{row.event}</td>
                      <td>
                        {row.prize}
                        <small class="table-note">{row.award}</small>
                      </td>
                      <td>
                        <Status value={row.status} />
                        <Show when={row.notifiedAt}>
                          <small class="table-note">{t("notified")}</small>
                        </Show>
                      </td>
                      <td class="admin-column-actions">
                        <div class="table-actions">
                          <Show
                            when={row.commentUrl && props.mode !== "claims"}
                          >
                            <a
                              class="admin-row-action"
                              href={row.commentUrl}
                              target="_blank"
                              rel="noreferrer"
                            >
                              {t("commentLink")}
                              <ArrowUpRight size={13} />
                            </a>
                          </Show>
                          <Show when={props.mode === "notifications"}>
                            <button
                              type="button"
                              class="admin-row-action"
                              onClick={() => void copyNotice(row)}
                            >
                              <Copy size={14} />
                              {t("copyNotice")}
                            </button>
                            <Show when={!row.notifiedAt}>
                              <button
                                type="button"
                                class="admin-row-action"
                                disabled={action.pending()}
                                onClick={() => void markNotified(row.id)}
                              >
                                {t("markNotified")}
                              </button>
                            </Show>
                          </Show>
                          <Show
                            when={
                              row.kind === "manual" &&
                              row.claimedAt > 0 &&
                              props.mode === "claims"
                            }
                          >
                            <button
                              type="button"
                              class="admin-row-action"
                              onClick={() => setContact(row)}
                            >
                              {t("showContact")}
                            </button>
                            <Show when={row.status === "processing"}>
                              <button
                                type="button"
                                class="admin-row-action"
                                onClick={() => {
                                  fulfillment.clear();
                                  setConfirm(row);
                                }}
                              >
                                {t("fulfill")}
                              </button>
                            </Show>
                          </Show>
                        </div>
                      </td>
                    </tr>
                  )}
                </For>
              </tbody>
            </table>
          </div>
          <AdminPager
            page={paging.page()}
            pages={paging.pages()}
            total={paging.total()}
            onPage={paging.move}
          />
        </Show>
      </section>
      <Show when={contact()} keyed>
        {(row) => (
          <ContactDialog row={row} onClose={() => setContact(undefined)} />
        )}
      </Show>
      <Show when={confirm()} keyed>
        {(row) => (
          <AdminConfirm
            title={t("fulfill")}
            subject={row.name + " · " + row.prize}
            busy={fulfillment.pending()}
            error={fulfillment.error()}
            onClose={() => setConfirm(undefined)}
            onConfirm={() =>
              void fulfillment.run(async () => {
                await request(
                  "/admin/winners/" + row.id + "/fulfill",
                  "POST",
                  {},
                );
                setConfirm(undefined);
                setNotice(t("actionDone"));
                data.reload();
              })
            }
          />
        )}
      </Show>
    </>
  );
}

function ContactDialog(props: { row: Win; onClose: () => void }) {
  const { t } = useLocale();
  const contact = useData(() =>
    request<{ contact: string }>("/admin/winners/" + props.row.id + "/contact"),
  );
  return (
    <AdminDialog title={t("showContact")} onClose={props.onClose}>
      <div class="admin-modal-body">
        <h3>
          {props.row.name} · {props.row.prize}
        </h3>
        <Problem error={contact.error()} retry={contact.reload} />
        <Show when={contact.loading() && !contact.value()}>
          <Skeleton />
        </Show>
        <Show when={contact.value()}>
          {(item) => <code class="secret-value">{item().contact}</code>}
        </Show>
      </div>
    </AdminDialog>
  );
}
