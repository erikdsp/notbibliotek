import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { QueryClientProvider } from "@tanstack/react-query";
import { queryClient } from "@/lib/query-client";
import { RouterProvider } from "react-router";
import { router } from "@/Router.tsx";
import "./index.css";
import { createLogger } from "@/utils";
import { setHttpErrorHandler } from "@/lib";
import { API_BASE_URL } from "@/config";

const log = createLogger("main");

loadStylesheet("/customization/theme.css");

setHttpErrorHandler(handleSessionExpired);

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} onError={(error) => log.error(error)} />
    </QueryClientProvider>
  </StrictMode>,
);

function loadStylesheet(href: string): Promise<void> {
  return new Promise((resolve) => {
    const link = document.createElement("link");
    link.rel = "stylesheet";
    link.href = href;
    link.onload = () => resolve();
    link.onerror = () => resolve();
    document.head.appendChild(link);
  });
}

function handleSessionExpired(url: string, status: number) {
  if (status !== 401) {
    return;
  }

  if (url.startsWith(`${API_BASE_URL}/auth/`)) {
    return;
  }

  void router.revalidate();
}