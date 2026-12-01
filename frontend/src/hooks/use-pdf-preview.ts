import { skipToken, useQuery } from "@tanstack/react-query";
import { fetchFile } from "@/services/files-service";

export function usePdfPreview(fileId: string | undefined) {
  return useQuery({
    queryKey: ["pdf-preview", fileId],
    queryFn: fileId === undefined
      ? skipToken
      : () => fetchFile(fileId),
    staleTime: Infinity,
  });
}