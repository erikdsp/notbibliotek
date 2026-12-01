import {
  apiRequest,
  type RequestBodyOptions,
  type ParseResponseOptions,
  type IgnoreResponseOptions,
} from "./api-request";

export function apiGet(
  url: string,
  options: IgnoreResponseOptions,
): Promise<void>;

export function apiGet<T>(
  url: string,
  options?: ParseResponseOptions<T>,
): Promise<T>;

export function apiGet<T>(
  url: string,
  options: ParseResponseOptions<T> | IgnoreResponseOptions = {},
): Promise<T | void> {
  return apiRequest<T>(url, options);
}

export function apiPost(
  url: string,
  options: RequestBodyOptions & IgnoreResponseOptions,
): Promise<void>;

export function apiPost<T>(
  url: string,
  options?: RequestBodyOptions & ParseResponseOptions<T>,
): Promise<T>;

export function apiPost<T>(
  url: string,
  options: RequestBodyOptions &
    (ParseResponseOptions<T> | IgnoreResponseOptions) = {},
): Promise<T | void> {
  return apiRequest<T>(url, { ...options, method: "POST" });
}

export function apiPut(
  url: string,
  options: RequestBodyOptions & IgnoreResponseOptions,
): Promise<void>;

export function apiPut<T>(
  url: string,
  options?: RequestBodyOptions & ParseResponseOptions<T>,
): Promise<T>;

export function apiPut<T>(
  url: string,
  options: RequestBodyOptions &
    (ParseResponseOptions<T> | IgnoreResponseOptions) = {},
): Promise<T | void> {
  return apiRequest<T>(url, { ...options, method: "PUT" });
}

export function apiPatch(
  url: string,
  options: RequestBodyOptions & IgnoreResponseOptions,
): Promise<void>;

export function apiPatch<T>(
  url: string,
  options?: RequestBodyOptions & ParseResponseOptions<T>,
): Promise<T>;

export function apiPatch<T>(
  url: string,
  options: RequestBodyOptions &
    (ParseResponseOptions<T> | IgnoreResponseOptions) = {},
): Promise<T | void> {
  return apiRequest<T>(url, { ...options, method: "PATCH" });
}

export function apiDelete(
  url: string,
  options: IgnoreResponseOptions,
): Promise<void>;

export function apiDelete<T>(
  url: string,
  options?: ParseResponseOptions<T>,
): Promise<T>;

export function apiDelete<T>(
  url: string,
  options: ParseResponseOptions<T> | IgnoreResponseOptions = {},
): Promise<T | void> {
  return apiRequest<T>(url, { ...options, method: "DELETE" });
}
