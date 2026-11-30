import { useCustomizationConfig } from "@/hooks/useCustomizationConfig";

export function MusiciansViewTitle() {
  const { data: config, isPending, isError } = useCustomizationConfig();

  const orchestraName =
    isPending || isError || config === null
      ? "Orchestra"
      : config.orchestraName;

  return (
    <div>
      <h1 className="font-brand text-brand font-bold mt-6 mb-4 text-center">
        {orchestraName} Sheet Music Library
      </h1>
    </div>
  );
}
