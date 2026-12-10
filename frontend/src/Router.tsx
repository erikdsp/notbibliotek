import { createBrowserRouter } from "react-router";
import App from "./App";
import { MusicianView } from "@/features/musician/views/MusicianView";
import { AdminView } from "./features/admin/views/AdminView";
import {
  redirectIfMusicianAccessGranted,
  requireMusicianSession,
} from "@/features/musician/loaders/musician-loaders";
import { MusicianLoginView } from "@/features/musician/views/MusicianLoginView";
import {
  redirectIfAdminAccessGranted,
  requireAdminSession,
} from "@/features/admin/loaders/admin-loaders";
import { AdminLoginView } from "@/features/admin/views/AdminLoginView";
import { ErrorPage } from "@/components/error-page";
import { LoadingPage } from "@/components/loading-page";
import { musicianLogoutAction } from "@/features/musician/actions/musician-logout-action";
import { adminLogoutAction } from "@/features/admin/actions/admin-logout-action";

export const router = createBrowserRouter([
  {
    path: "/",
    element: <App />,

    errorElement: <ErrorPage />,
    hydrateFallbackElement: <LoadingPage />,
    children: [
      {
        index: true,
        loader: requireMusicianSession,
        action: musicianLogoutAction,
        element: <MusicianView />,
      },
      {
        path: "login/",
        loader: redirectIfMusicianAccessGranted,
        element: <MusicianLoginView />,
      },
      {
        path: "admin/",
        loader: requireAdminSession,
        action: adminLogoutAction,
        element: <AdminView />,
      },
      {
        path: "admin/login/",
        loader: redirectIfAdminAccessGranted,
        element: <AdminLoginView />,
      },
    ],
  },
]);
