import type { JSX } from "@solidjs/web";
import { ChevronLeft, ChevronRight, Search, X } from "@lucide/solid";
import { createSignal, onSettled } from "solid-js";
import { useLocale } from "../i18n";
import type { ApiError } from "../lib/client";
import { Problem } from "./common";

export function AdminPageHeader(props: {
  title: string;
  status?: JSX.Element;
  children?: JSX.Element;
}) {
  return (
    <header class="admin-page-header">
      <div class="admin-page-title">
        <h1>{props.title}</h1>
        {props.status}
      </div>
      {props.children}
    </header>
  );
}

export function AdminSearch(props: {
  value: string;
  onInput: (value: string) => void;
}) {
  const { t } = useLocale();
  return (
    <label class="admin-search">
      <Search size={16} aria-hidden="true" />
      <input
        class="field"
        type="search"
        aria-label={t("search")}
        placeholder={t("search")}
        value={props.value}
        onInput={(event) => props.onInput(event.currentTarget.value)}
      />
    </label>
  );
}

export function AdminDialog(props: {
  title: string;
  busy?: boolean;
  wide?: boolean;
  onClose: () => void;
  children: JSX.Element;
}) {
  const { t } = useLocale();
  let dialog!: HTMLDialogElement;
  onSettled(() => {
    const previous = document.activeElement;
    dialog.showModal();
    return () => {
      if (dialog.open) dialog.close();
      if (previous instanceof HTMLElement && previous.isConnected) {
        queueMicrotask(() => previous.focus());
      }
    };
  });
  return (
    <dialog
      ref={dialog}
      class={["admin-modal", { wide: props.wide }]}
      aria-label={props.title}
      onCancel={(event) => {
        event.preventDefault();
        if (!props.busy) props.onClose();
      }}
    >
      <div class="admin-modal-heading">
        <h2>{props.title}</h2>
        <button
          type="button"
          class="icon-button"
          aria-label={t("close")}
          disabled={props.busy}
          onClick={props.onClose}
        >
          <X size={19} />
        </button>
      </div>
      {props.children}
    </dialog>
  );
}

export function AdminConfirm(props: {
  title: string;
  subject?: string;
  destructive?: boolean;
  busy: boolean;
  error?: ApiError;
  onClose: () => void;
  onConfirm: () => void;
}) {
  const { t } = useLocale();
  return (
    <AdminDialog title={props.title} busy={props.busy} onClose={props.onClose}>
      <div class="admin-modal-body">
        <p>{props.subject}</p>
        <Problem error={props.error} />
      </div>
      <div class="admin-modal-actions">
        <button
          type="button"
          class="button-secondary"
          disabled={props.busy}
          onClick={props.onClose}
        >
          {t("cancel")}
        </button>
        <button
          type="button"
          class={props.destructive ? "button-red" : "button-primary"}
          disabled={props.busy}
          onClick={props.onConfirm}
        >
          {t(props.busy ? "working" : "confirm")}
        </button>
      </div>
    </AdminDialog>
  );
}

export function createAdminPagination<T>(
  rows: () => T[] | undefined,
  size = 25,
) {
  const [position, setPosition] = createSignal(1);
  const total = () => rows()?.length ?? 0;
  const pages = () => Math.max(1, Math.ceil(total() / size));
  const page = () => Math.min(position(), pages());
  return {
    page,
    pages,
    total,
    items: () => rows()?.slice((page() - 1) * size, page() * size),
    move: setPosition,
    reset: () => setPosition(1),
  };
}

export function AdminPager(props: {
  page: number;
  pages: number;
  total?: number;
  disabled?: boolean;
  onPage: (page: number) => void;
}) {
  const { t } = useLocale();
  return (
    <div class="admin-pager">
      <span>
        {t(props.total === undefined ? "pageNumber" : "recordCount", {
          count: props.total ?? props.page,
        })}
      </span>
      <div class="button-row">
        <button
          type="button"
          class="icon-button"
          aria-label={t("prev")}
          disabled={props.disabled || props.page <= 1}
          onClick={() => props.onPage(props.page - 1)}
        >
          <ChevronLeft size={17} />
        </button>
        <button
          type="button"
          class="icon-button"
          aria-label={t("next")}
          disabled={props.disabled || props.page >= props.pages}
          onClick={() => props.onPage(props.page + 1)}
        >
          <ChevronRight size={17} />
        </button>
      </div>
    </div>
  );
}
