import type { Instrument } from "@/core/types";
import { oddPartsValue } from "@/features/musician/constants/select-options";
import { resetValue, type SelectOptionSection } from "@/types/select-option";

export function createInstrumentOptions(
  instruments: Instrument[],
): SelectOptionSection[] {
  const resetSection: SelectOptionSection = {
    options: [{ label: "Reset instrument selection", value: resetValue }],
    hideWhenNoSelection: true,
  };

  const instrumentSection: SelectOptionSection = {
    options: instruments.map((instrument) => ({
      label: instrument.name,
      value: instrument.key,
    })),
  };

  const oddPartsSection: SelectOptionSection = {
    options: [{ label: "Odd Parts", value: oddPartsValue }],
  };

  return [resetSection, instrumentSection, oddPartsSection];
}
