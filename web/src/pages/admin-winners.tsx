import { ArrowUpRight, Copy, Download } from "@lucide/solid";
import { useSearchParams } from "@solidjs/router";
import { createSignal, For, Show } from "solid-js";
import type { AdminEvent, Settings, Win } from "../api/types";
import {
  AdminPageHeader,
  AdminPager,
  AdminSearch,
  createAdminPagination,
} from "../components/admin";
import {
  Empty,
  Problem,
  SelectStatus,
  Skeleton,
  Status,
} from "../components/common";
import { useLocale } from "../i18n";
import { WinnerComment } from "../components/winner-comment";
import { request } from "../lib/client";
import { exportCSV } from "../lib/csv";
import { useData } from "../lib/state";
import { when } from "../lib/time";

export function WinnerPage() {
  const { t } = useLocale();
  return (
    <>
      <AdminPageHeader title={t("winners")} />
      <WinnerTable />
    </>
  );
}

// Winners contact the organizer, who sends the prize personally. This list
// shows the full YouTube name and a link to the winning comment so the
// organizer can check who is getting in touch.
export function WinnerTable(props: { eventId?: string }) {
  const { t, lang, path } = useLocale();
  const data = useData(() => request<Win[]>("/admin/winners"));
  const events = useData(() =>
    props.eventId
      ? Promise.resolve([])
      : request<AdminEvent[]>("/admin/giveaways"),
  );
  const settings = useData(() => request<Settings>("/settings"));
  const [params, setParams] = useSearchParams<{ status?: string }>();
  const [query, setQuery] = createSignal("");
  const [eventId, setEventId] = createSignal("");
  const [prize, setPrize] = createSignal("");
  const [notice, setNotice] = createSignal("");
  const states = ["published", "unpublished"];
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
          (row.name + " " + row.comment)
            .toLowerCase()
            .includes(query().trim().toLowerCase()),
      );
  const paging = createAdminPagination(items);
  const claimContact = () => {
    const config = settings.value();
    const channels = [
      config?.prizeEmail ? t("email") + " " + config.prizeEmail : "",
      config?.prizeTelegram ? "Telegram " + config.prizeTelegram : "",
    ].filter(Boolean);
    return channels.length ? channels.join(" / ") : t("organizer");
  };
  const copyNotice = async (row: Win) => {
    const text = t("notice", {
      prize: row.prize,
      event: row.event,
      url: window.location.origin + path("/giveaways/" + row.slug),
      contact: claimContact(),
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
    exportCSV("giveaway-winners.csv", [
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
        t("commentLink"),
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
        row.commentUrl ?? "",
      ]),
    ]);
  return (
    <>
      <Problem
        error={data.error() || events.error()}
        retry={data.error() ? data.reload : events.reload}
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
            <option value="">{t("allPrizes")}</option>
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
            <table class="data-table winner-table">
              <thead>
                <tr>
                  <th>{t("author")}</th>
                  <th>{t("winningComment")}</th>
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
                      <td colspan={5}>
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
                      <td>
                        {row.prize}
                        <small class="table-note">
                          {props.eventId
                            ? row.award
                            : row.award + " · " + row.event}
                        </small>
                      </td>
                      <td>
                        <Status value={row.status} />
                      </td>
                      <td class="admin-column-actions">
                        <div class="table-actions">
                          <Show when={row.commentUrl}>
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
                          <Show when={row.status === "published"}>
                            <button
                              type="button"
                              class="admin-row-action"
                              onClick={() => void copyNotice(row)}
                            >
                              <Copy size={14} />
                              {t("copyNotice")}
                            </button>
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
    </>
  );
}
