import type { FileMetadata } from "@/core/types/file";

export type SongResponse = {
  id: string;
  title: string;
  archived_at: string | null;
  current_version_id: string | null;
  versions: Version[];
};

export type Version = {
  song_version_id: string;
  published_at: string | null;
  created_at: string;
  score: VersionScore | null;
  parts: VersionPart[];
};

export type PublishedVersion = Version & {
  published_at: string;
};

export type VersionScore = {
  id: string;
  file: FileMetadata
};

export type VersionPart = {
  id: string;
  key: string;
  name: string;
  file: FileMetadata
};
