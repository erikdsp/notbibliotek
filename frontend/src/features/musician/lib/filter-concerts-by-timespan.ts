import type { ConcertDetailedResponse } from "@/core/types";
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
  const noFiltering = timespanMonths === null || timespanMonths === "all";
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
