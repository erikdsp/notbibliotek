import type { SongResponse } from "@/core/types";
import { resetValue, type SelectOptionSection } from "@/types/select-option";

export function createSongOptions(
  songs: SongResponse[],
): SelectOptionSection[] {
  const resetSection: SelectOptionSection = {
    options: [{ label: "Reset song selection", value: resetValue }],
    hideWhenNoSelection: true,
  };

  const songSection: SelectOptionSection = {
    options: songs.map((song) => ({
      label: song.title,
      value: song.id,
    })),
  };

  return [resetSection, songSection];
}
