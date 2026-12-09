import { createBrowserRouter } from "react-router";
import App from "./App";
import { MusicianView } from "@/features/musician/views/MusicianView";
import { AdminView } from "./features/admin/views/AdminView";

export const router = createBrowserRouter([
  {
    path: "/",
    element: (
        <App />
    ),

    errorElement: (
      <>
        <h1>Error Page</h1>
      </>
    ),
    children: [
      {
        index: true,
        element: <MusicianView />,
      },
      {
        path: "admin/",
        element: <AdminView />,
      },
    ],
  },
]);
