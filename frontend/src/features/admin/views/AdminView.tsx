import { useSearchParams } from "react-router";
import { LogoutFooter } from "@/components/auth/LogoutFooter";
import { Separator } from "@/components/ui/separator";
import { AdminLayout } from "@/features/admin/components/shared/AdminLayout";
import { AdminTitle } from "@/features/admin/components/shared/AdminTitle";
import { AdminTabs } from "@/features/admin/components/shared/AdminTabs";

export type AdminTab = "songs" | "concerts" | "instruments";

const adminTabWidths: Record<AdminTab, string> = {
  songs: "max-w-3xl",
  concerts: "max-w-2xl",
  instruments: "max-w-md",
};

function isAdminTab(value: unknown): value is AdminTab {
  return typeof value === "string" && Object.hasOwn(adminTabWidths, value);
}

export function AdminView() {
  const [searchParams, setSearchParams] = useSearchParams();

  const requestedTab = searchParams.get("tab");
  const activeTab = isAdminTab(requestedTab) ? requestedTab : "songs";

  function handleTabChange(value: unknown) {
    if (isAdminTab(value)) {
      setSearchParams({ tab: value });
    }
  }

  return (
    <AdminLayout>
      <AdminTitle />

      <Separator />

      <AdminTabs
        activeTab={activeTab}
        onTabChange={handleTabChange}
        tabWidths={adminTabWidths}
      />

      <LogoutFooter className={adminTabWidths[activeTab]} />
    </AdminLayout>
  );
}
