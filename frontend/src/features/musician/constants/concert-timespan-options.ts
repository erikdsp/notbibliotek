import type { SelectOptionSection } from "@/types";

export const concertTimespanValues = {
  noPastConcerts: "0",
  oneMonth: "1",
  threeMonths: "3",
  sixMonths: "6",
  oneYear: "12",
  allPastConcerts: "all",
} as const;

export const concertTimespanOptions: SelectOptionSection[] = [
  {
    options: [
      {
        label: "No past concerts",
        value: concertTimespanValues.noPastConcerts,
      },
      { label: "1 month", value: concertTimespanValues.oneMonth },
      { label: "3 months", value: concertTimespanValues.threeMonths },
      { label: "6 months", value: concertTimespanValues.sixMonths },
      { label: "1 year", value: concertTimespanValues.oneYear },
      {
        label: "All past concerts",
        value: concertTimespanValues.allPastConcerts,
      },
    ],
  },
];
