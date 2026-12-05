import { Show } from "solid-js";
import { useLocale } from "../i18n";
import { when } from "../lib/time";

export function WinnerComment(props: {
  comment: string;
  publishedAt: number;
  zone: string;
  compact?: boolean;
}) {
  const { t, lang } = useLocale();
  return (
    <div class="winning-comment" data-compact={props.compact ? "" : undefined}>
      <Show when={!props.compact}>
        <small class="winning-comment-label">{t("winningComment")}</small>
      </Show>
      <Show
        when={props.comment}
        fallback={
          <small class="winning-comment-time">{t("commentUnavailable")}</small>
        }
      >
        <blockquote>{props.comment}</blockquote>
      </Show>
      <Show when={props.publishedAt > 0}>
        <small class="winning-comment-time">
          {t("commentTime")} ·{" "}
          <time datetime={new Date(props.publishedAt * 1000).toISOString()}>
            {when(props.publishedAt, props.zone, lang(), true)}
          </time>{" "}
          · {props.zone}
        </small>
      </Show>
    </div>
  );
}
