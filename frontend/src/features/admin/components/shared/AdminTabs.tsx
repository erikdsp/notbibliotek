import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { ConcertsTab } from "@/features/admin/components/concerts/ConcertsTab";
import { InstrumentsTab } from "@/features/admin/components/instruments/InstrumentsTab";
import { SongsTab } from "@/features/admin/components/songs/SongsTab";
import type { AdminTab } from "@/features/admin/views/AdminView";

type AdminTabsProps = {
  activeTab: AdminTab;
  onTabChange: (value: unknown) => void;
  tabWidths: Record<AdminTab, string>;
};

const tabTriggerClassName =
  "text-base rounded-none border-0 border-b-2 border-transparent bg-transparent px-5 py-3 shadow-none data-active:border-foreground";

export function AdminTabs({
  activeTab,
  onTabChange,
  tabWidths,
}: AdminTabsProps) {
  return (
    <Tabs
      value={activeTab}
      onValueChange={onTabChange}
      className="w-full h-full flex flex-col"
    >
      <TabsList className="mb-6 mx-auto h-auto shrink-0 gap-6 rounded-none bg-transparent p-0">
        <TabsTrigger value="songs" className={tabTriggerClassName}>
          Songs
        </TabsTrigger>
        <TabsTrigger value="concerts" className={tabTriggerClassName}>
          Concerts
        </TabsTrigger>
        <TabsTrigger value="instruments" className={tabTriggerClassName}>
          Instruments
        </TabsTrigger>
      </TabsList>

      <TabsContent
        value="songs"
        className={`w-full mx-auto ${tabWidths.songs}`}
      >
        <SongsTab />
      </TabsContent>

      <TabsContent
        value="concerts"
        className={`w-full mx-auto ${tabWidths.concerts}`}
      >
        <ConcertsTab />
      </TabsContent>

      <TabsContent
        value="instruments"
        className={`w-full mx-auto flex-1 min-h-0 mt-0 ${tabWidths.instruments}`}
      >
        <InstrumentsTab />
      </TabsContent>
    </Tabs>
  );
}