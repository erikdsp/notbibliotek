import type { Instrument } from "@/core/types";
import {
  defaultInstrumentMappings,
  nameToKey,
  suggestPartName,
} from "@/features/admin/lib";
import { createLocalId } from "@/features/admin/utils/create-local-id";

export function createEditablePartFromFile(
  file: File,
  instruments: Instrument[],
) {
  const name = suggestPartName(file.name);
  const key = nameToKey(name, new Set());
  const instrumentKeys = defaultInstrumentMappings[key] ?? [];
  const instrumentIds = instruments
    .filter((instrument) => instrumentKeys.includes(instrument.key))
    .map((instrument) => instrument.id);

  return {
    local_id: createLocalId(),
    id: null,
    key,
    name,
    file_id: null,
    file_name: file.name,
    file,
    instrument_ids: instrumentIds,
  };
}
