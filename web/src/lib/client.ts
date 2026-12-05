import axios from "axios";
import { localeFromPath } from "../i18n/locales";

export class ApiError extends Error {
  constructor(
    message: string,
    public status: number,
    public code: string,
  ) {
    super(message);
  }
}

const client = axios.create({
  baseURL: "/api/v1",
  withCredentials: true,
  timeout: 20000,
});
client.interceptors.request.use((request) => {
  request.headers.set(
    "Accept-Language",
    localeFromPath(window.location.pathname),
  );
  request.headers.set("X-Giveaway-Request", "1");
  return request;
});
client.interceptors.response.use(
  (response) => response,
  (error: unknown) => {
    if (!axios.isAxiosError(error)) throw error;
    const info = error.response?.data;
    const status = error.response?.status ?? 0;
    if (status === 401 && error.config?.url?.startsWith("/admin/"))
      window.dispatchEvent(new Event("admin-unauthorized"));
    throw new ApiError(info?.message ?? "", status, info?.error ?? "internal");
  },
);

export async function request<T>(
  url: string,
  method = "GET",
  data?: unknown,
): Promise<T> {
  const response = await client.request<{ data: T }>({ url, method, data });
  return response.data.data;
}
