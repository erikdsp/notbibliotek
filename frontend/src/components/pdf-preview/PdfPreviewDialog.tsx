import { useCallback } from "react";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import type { Preview } from "@/types";
import { usePdfPreview } from "@/hooks";

type PdfPreviewDialogProps = {
  preview: Preview | null;
  onClose: () => void;
};

export function PdfPreviewDialog({
  preview,
  onClose,
}: PdfPreviewDialogProps) {
  const open = preview !== null;

  function handleOpenChange(open: boolean) {
    if (!open) {
      onClose();
    }
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent className="flex h-[95vh] w-[95vw] sm:max-w-none flex-col">
        <DialogHeader>
          <DialogTitle>{preview?.title ?? "PDF Preview"}</DialogTitle>
        </DialogHeader>

        {preview !== null && (
          preview.type === "local" ? (
            <PdfViewer file={preview.file} />
          ) : (
            <SavedPdfPreview fileId={preview.fileId} />
          )
        )}
      </DialogContent>
    </Dialog>
  );
}

function PdfViewer({ file }: { file: Blob }) {
  const setIframeRef = useCallback(
    (iframe: HTMLIFrameElement | null) => {
      if (!iframe) return;

      const url = URL.createObjectURL(file);
      iframe.src = url;

      return () => {
        iframe.removeAttribute("src");
        URL.revokeObjectURL(url);
      };
    },
    [file],
  );

  return (
    <iframe
      ref={setIframeRef}
      title="PDF Preview"
      className="min-h-0 w-full flex-1"
    />
  );
}

function SavedPdfPreview({ fileId }: { fileId: string }) {
  const { data, isPending, isError, error } = usePdfPreview(fileId);

  if (isPending) {
    return <p>Loading PDF...</p>;
  }

  if (isError) {
    return <p>Failed to load PDF: {error.message}</p>;
  }

  return <PdfViewer file={data} />;
}