import { apiDelete, apiGet, apiPatch, apiPost } from "@/lib";
import { ApiError } from "@/errors";
import { API_BASE_URL } from "@/config";
import { createLogger } from "@/utils/logger";
import type { ConcertDetailedResponse, ConcertResponse } from "@/core/types";
import {
  parseFileResponse,
  type DownloadedFile,
} from "@/lib/parse-file-response";

const log = createLogger("concerts-service");

export async function fetchConcerts(): Promise<ConcertDetailedResponse[]> {
  const url = new URL(`${API_BASE_URL}/concerts`);

  try {
    const concerts = await apiGet<ConcertDetailedResponse[]>(url.toString());

    log.debug("raw payload: ", concerts);

    return concerts;
  } catch (error: unknown) {
    if (error instanceof ApiError) {
      throw new ApiError(
        `Failed to fetch concerts: ${error.message}`,
        url.toString(),
        error.status,
      );
    }
    throw error;
  }
}

export async function createConcert(
  name: string,
  key: string,
  date: string,
): Promise<ConcertResponse> {
  const url = new URL(`${API_BASE_URL}/concerts`);

  try {
    const concert = await apiPost<ConcertResponse>(url.toString(), {
      body: {
        name,
        key,
        date,
      },
    });

    log.debug("url: ", url.toString(), "raw payload: ", concert);

    return concert;
  } catch (error: unknown) {
    if (error instanceof ApiError) {
      throw new ApiError(
        `Failed to create concert: ${error.message}`,
        url.toString(),
        error.status,
      );
    }
    throw error;
  }
}

export async function updateConcert(
  concertId: string,
  name?: string,
  date?: string,
): Promise<ConcertResponse> {
  const url = new URL(`${API_BASE_URL}/concerts/${concertId}`);

  try {
    const concert = await apiPatch<ConcertResponse>(url.toString(), {
      body: {
        name,
        date,
      },
    });

    log.debug("url: ", url.toString(), "raw payload: ", concert);

    return concert;
  } catch (error: unknown) {
    if (error instanceof ApiError) {
      throw new ApiError(
        `Failed to update concert: ${error.message}`,
        url.toString(),
        error.status,
      );
    }
    throw error;
  }
}

export async function deleteConcert(concertId: string): Promise<void> {
  const url = new URL(`${API_BASE_URL}/concerts/${concertId}`);

  try {
    await apiDelete(url.toString(), { response: "ignore" });
  } catch (error: unknown) {
    if (error instanceof ApiError) {
      throw new ApiError(
        `Failed to delete concert: ${error.message}`,
        url.toString(),
        error.status,
      );
    }
    throw error;
  }
}

export type DownloadConcertRequest = {
  concertId: string;
  instrumentKeys?: string[];
  includeUnconnectedParts?: boolean;
};

export async function fetchConcertFilesAsZip(
  request: DownloadConcertRequest,
): Promise<DownloadedFile> {
  const { concertId, instrumentKeys, includeUnconnectedParts } = request;

  const hasInstruments =
    instrumentKeys !== undefined && instrumentKeys.length > 0;
  if (!hasInstruments && includeUnconnectedParts !== true) {
    throw new Error("At least one download filter must be specified");
  }

  const url = new URL(`${API_BASE_URL}/concerts/${concertId}/download`);

  for (const instrumentKey of instrumentKeys ?? []) {
    url.searchParams.append("instrument", instrumentKey);
  }

  if (includeUnconnectedParts !== undefined) {
    url.searchParams.set(
      "include_unconnected_parts",
      String(includeUnconnectedParts),
    );
  }

  try {
    const file = await apiGet<DownloadedFile>(url.toString(), {
      responseParser: parseFileResponse,
    });

    return file;
  } catch (error: unknown) {
    if (error instanceof ApiError) {
      throw new ApiError(
        `Failed to fetch zip file: ${error.message}`,
        url.toString(),
        error.status,
      );
    }
    throw error;
  }
}
