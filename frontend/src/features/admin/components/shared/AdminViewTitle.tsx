import { useCustomizationConfig } from "@/hooks/useCustomizationConfig";

export function AdminViewTitle() {
  const { data: config, isPending, isError } = useCustomizationConfig();

  const orchestraName =
    isPending || isError || config === null
      ? "Orchestra"
      : config.orchestraName;

  return (
    <div className="grid w-full grid-cols-1 items-center md:grid-cols-[1fr_auto_1fr]">
      <h1 className="font-brand text-brand-sm text-center font-bold mt-6 mb-4 md:col-start-2">
        {orchestraName} Sheet Music Library
      </h1>
      <p className="font-brand text-center text-2xl md:col-start-3 md:justify-self-end md:mr-4">
        Admin
      </p>
    </div>
  );
}
