import { ApiError } from "@/errors/api-error";
import { createLogger } from "@/utils/logger";

const log = createLogger("apiRequest");

export function apiRequest(
  url: string,
  options: RequestOptionsWithoutResult,
): Promise<void>;

export function apiRequest<T>(
  url: string,
  options?: RequestOptionsWithResult<T>,
): Promise<T>;

export function apiRequest<T>(
  url: string,
  options: RequestOptionsWithResult<T> | RequestOptionsWithoutResult,
): Promise<T | void>;

export async function apiRequest<T>(
  url: string,
  options: RequestOptionsWithResult<T> | RequestOptionsWithoutResult = {},
): Promise<T | void> {
  const { method = "GET", body, headers = {}, responseParser } = options;

  const isFormData = body instanceof FormData;

  const requestHeaders = new Headers(headers);

  if (
    body !== undefined &&
    !isFormData &&
    !requestHeaders.has("Content-Type")
  ) {
    requestHeaders.set("Content-Type", "application/json");
  }

  try {
    const response = await fetch(url, {
      method,
      credentials: "include",
      headers: requestHeaders,
      body:
        body === undefined
          ? undefined
          : isFormData
            ? body
            : JSON.stringify(body),
    });

    log.debug(`${method} response`, response);

    if (!response.ok) {
      try {
        httpErrorHandler?.(url, response.status);
      } catch (error: unknown) {
        log.error("HTTP error handler failed", error);
      }

      throw new ApiError(
        `API ${method} failed with status ${response.status}`,
        url,
        response.status,
      );
    }

    if (options.response === "ignore") {
      return;
    }

    if (responseParser !== undefined) {
      return await responseParser(response);
    }

    return (await response.json()) as T;
  } catch (error: unknown) {
    if (error instanceof ApiError) {
      throw error;
    }

    throw new ApiError(
      `Unexpected ${method} error: ${
        error instanceof Error ? error.message : String(error)
      }`,
      url,
    );
  }
}

type HttpMethod = "GET" | "POST" | "PUT" | "PATCH" | "DELETE";

export type ResponseParser<T> = (response: Response) => Promise<T>;

export type RequestBodyOptions = {
  body?: unknown;
};

type BaseRequestOptions = RequestBodyOptions & {
  method?: HttpMethod;
  headers?: HeadersInit;
};

export type IgnoreResponseOptions = {
  response: "ignore";
  responseParser?: never;
};

type JsonResponseOptions = {
  response?: "json";
  responseParser?: never;
};

type CustomResponseOptions<T> = {
  response?: never;
  responseParser: ResponseParser<T>;
};

export type ParseResponseOptions<T> =
  | JsonResponseOptions
  | CustomResponseOptions<T>;

type RequestOptionsWithResult<T> = BaseRequestOptions & ParseResponseOptions<T>;

type RequestOptionsWithoutResult = BaseRequestOptions & IgnoreResponseOptions;

type HttpErrorHandler = (url: string, status: number) => void;

let httpErrorHandler: HttpErrorHandler | undefined;

export function setHttpErrorHandler(handler: HttpErrorHandler | undefined) {
  httpErrorHandler = handler;
}
