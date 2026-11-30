import type { ConcertDetailedResponse } from "@/core/types";
import { concertTimespanValues } from "@/features/musician/constants/concert-timespan-options";
import { toLocalISODateString } from "@/utils/to-local-iso-date-string";

type FilterConcertsByTimespanParams = {
  concerts: ConcertDetailedResponse[];
  timespanMonths: string | null;
  selectedConcertKey: string | null;
};

export function filterConcertsByTimespan({
  concerts,
  timespanMonths,
  selectedConcertKey,
}: FilterConcertsByTimespanParams): ConcertDetailedResponse[] {
  const noFiltering =
    timespanMonths === null ||
    timespanMonths === concertTimespanValues.allPastConcerts;
  if (noFiltering) return concerts;

  const months = Number(timespanMonths);
  const cutoffDate = new Date();
  cutoffDate.setMonth(cutoffDate.getMonth() - months);

  const cutoffDateString = toLocalISODateString(cutoffDate);

  return concerts.filter(
    (concert) =>
      concert.date >= cutoffDateString || concert.key === selectedConcertKey,
  );
}
