import type { PublishedVersion, SongResponse } from "@/core/types";

export function getCurrentVersion(
  song: SongResponse | undefined,
): PublishedVersion | undefined {
  if (song === undefined) {
    return undefined;
  }

  if (song.current_version_id === null) {
    return undefined;
  }

  const version = song.versions.find(
    (version) => version.song_version_id === song.current_version_id,
  );

  if (version === undefined || version.published_at === null) {
    return undefined;
  }

  return {
    ...version,
    published_at: version.published_at,
  };
}
