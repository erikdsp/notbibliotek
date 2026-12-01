import { apiDelete, apiPost } from "@/lib";
import { ApiError } from "@/errors";
import { API_BASE_URL } from "@/config";

export async function createConcertSongConnection(
  concertId: string,
  songId: string,
): Promise<void> {
  const url = new URL(`${API_BASE_URL}/concerts/${concertId}/songs/${songId}`);

  try {
    await apiPost(url.toString(), { response: "ignore" });
  } catch (error: unknown) {
    if (error instanceof ApiError) {
      throw new ApiError(
        `Failed to create concert song connection: ${error.message}`,
        url.toString(),
        error.status,
      );
    }
    throw error;
  }
}

export async function deleteConcertSongConnection(
  concertId: string,
  songId: string,
): Promise<void> {
  const url = new URL(`${API_BASE_URL}/concerts/${concertId}/songs/${songId}`);

  try {
    await apiDelete(url.toString(), { response: "ignore" });
  } catch (error: unknown) {
    if (error instanceof ApiError) {
      throw new ApiError(
        `Failed to delete concert song connection: ${error.message}`,
        url.toString(),
        error.status,
      );
    }
    throw error;
  }
}
