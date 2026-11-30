import type { SongResponse } from "@/core/types";

export type SongSelection =
  | { status: "not-selected" }
  | { status: "not-found" }
  | { status: "selected"; song: SongResponse };
