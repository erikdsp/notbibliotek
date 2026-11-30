import { useQuery } from "@tanstack/react-query";
import { fetchCustomizationConfig } from "@/services/customization";

export function useCustomizationConfig() {
  return useQuery({
    queryKey: ["customization-config"],
    queryFn: fetchCustomizationConfig,
    staleTime: Infinity,
    retry: false,
  });
}
