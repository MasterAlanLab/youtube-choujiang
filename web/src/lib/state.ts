import { createEffect, createSignal } from "solid-js";
import { ApiError } from "./client";

export function useData<T>(read: () => Promise<T>) {
  const [version, setVersion] = createSignal(0);
  const [value, setValue] = createSignal<T>();
  const [loading, setLoading] = createSignal(true);
  const [error, setError] = createSignal<ApiError>();
  createEffect(
    () => {
      version();
      return { promise: read() };
    },
    ({ promise }) => {
      let current = true;
      setLoading(true);
      setError(undefined);
      void promise.then(
        (data) => {
          if (current) {
            setValue(() => data);
            setLoading(false);
          }
        },
        (err: ApiError) => {
          if (current) {
            setError(err);
            setLoading(false);
          }
        },
      );
      return () => {
        current = false;
      };
    },
  );
  return { value, loading, error, reload: () => setVersion((n) => n + 1) };
}

export function createAsyncAction() {
  const [pending, setPending] = createSignal(false);
  const [error, setError] = createSignal<ApiError>();
  const run = async (fn: () => Promise<void>) => {
    if (pending()) return;
    setError(undefined);
    setPending(true);
    try {
      await fn();
    } catch (e) {
      setError(e instanceof ApiError ? e : new ApiError("", 0, "internal"));
    } finally {
      setPending(false);
    }
  };
  return { pending, error, run, clear: () => setError(undefined) };
}
