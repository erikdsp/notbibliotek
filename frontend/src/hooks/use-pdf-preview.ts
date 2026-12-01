import { useQuery } from "@tanstack/react-query";
import { fetchFile } from "@/services/files-service";

export function usePdfPreview(fileId: string) {
  return useQuery({
    queryKey: ["pdf-preview", fileId],
    queryFn: () => fetchFile(fileId),
    staleTime: Infinity,
  });
}