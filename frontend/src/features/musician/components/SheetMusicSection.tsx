import type { ConcertDetailedResponse, SongResponse } from "@/core/types";
import type { FileMetadata } from "@/core/types/file";
import { SetlistList } from "@/features/musician/components/SetlistList";
import { SetlistTable } from "@/features/musician/components/SetlistTable";
import { SheetMusicSectionHeader } from "@/features/musician/components/SheetMusicSectionHeader";
import { SongList } from "@/features/musician/components/SongList";
import {
  getSetlistHeaderData,
  getSongHeaderData,
} from "@/features/musician/lib/get-header-data";
import type { SongSelection } from "@/types/song-selection";

type SheetMusicSectionProps = {
  songSelection: SongSelection
  partsSelected: boolean;
  songs: SongResponse[];
  selectedConcertDetails: ConcertDetailedResponse | undefined;
  isDownloading: boolean;
  onDownload: (file: FileMetadata) => void;
  onPreview: (file: FileMetadata, title: string) => void;
  onDownloadAll: () => void;
};

export function SheetMusicSection({
  songSelection,
  partsSelected,
  songs,
  selectedConcertDetails,
  isDownloading,
  onDownload,
  onPreview,
  onDownloadAll,
}: SheetMusicSectionProps) {
  if (songSelection.status === "not-found") {
    return <p role="alert">Selected song could not be found.</p>;
  }

  const headerData = songSelection.status === "selected"
    ? getSongHeaderData({ selectedSong: songSelection.song })
    : getSetlistHeaderData({ partsSelected, selectedConcertDetails });

  return (
    <section
      className={`flex flex-col items-center w-full ${partsSelected ? "max-w-4xl" : "max-w-2xl"}`}
    >
      <div className={`w-full rounded-lg border p-6 `}>
        <SheetMusicSectionHeader
          headerData={headerData}
          isDownloading={isDownloading}
          onDownloadAll={onDownloadAll}
        />

        {songSelection.status === "selected" ? (
          <SongList
            selectedSong={songSelection.song}
            isDownloading={isDownloading}
            onDownload={onDownload}
            onPreview={onPreview}
          />
        ) : (
          <>
            <div className="lg:hidden">
              <SetlistList
                songs={songs}
                partsSelected={partsSelected}
                isDownloading={isDownloading}
                onDownload={onDownload}
                onPreview={onPreview}
              />
            </div>

            <div className="hidden lg:block">
              <SetlistTable
                songs={songs}
                partsSelected={partsSelected}
                isDownloading={isDownloading}
                onDownload={onDownload}
                onPreview={onPreview}
              />
            </div>
          </>
        )}
      </div>
    </section>
  );
}
