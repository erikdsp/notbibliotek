export function LoadingPage() {
  return (
    <div className="min-h-screen flex items-center justify-center bg-background">
      <div role="status" className="flex items-center gap-3 text-muted-foreground">
        <div
          aria-hidden="true"
          className="size-5 rounded-full border-2 border-muted border-t-primary motion-safe:animate-spin"
        />
        <span>Loading...</span>
      </div>
    </div>
  );
}