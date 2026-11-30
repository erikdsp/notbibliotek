import type { ConcertDetailedResponse } from "@/core/types";
import { resetValue, type SelectOptionSection } from "@/types/select-option";
import { formatDate } from "@/utils";
import { toLocalISODateString } from "@/utils/to-local-iso-date-string";

export function createConcertOptions(
  concerts: ConcertDetailedResponse[],
): SelectOptionSection[] {
  const today = toLocalISODateString(new Date());

  const resetSection: SelectOptionSection = {
    options: [
      { label: "Reset setlist / concert selection", value: resetValue },
    ],
    hideWhenNoSelection: true,
  };

  const upcomingSection: SelectOptionSection = {
    sectionLabel: "Upcoming concerts",
    options: [],
  };

  const pastSection: SelectOptionSection = {
    sectionLabel: "Past concerts",
    options: [],
  };

  for (const concert of concerts) {
    const option = {
      label: `${concert.name} - ${formatDate(concert.date)}`,
      value: concert.key,
    };

    if (concert.date >= today) {
      upcomingSection.options.push(option);
    } else {
      pastSection.options.push(option);
    }
  }

  const result = [resetSection, upcomingSection];

  if (pastSection.options.length > 0) {
    result.push(pastSection);
  }

  return result;
}
