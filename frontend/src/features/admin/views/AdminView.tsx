import { Separator } from "@/components/ui/separator";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { ConcertsTab } from "@/features/admin/components/concerts/ConcertsTab";
import { InstrumentsTab } from "@/features/admin/components/instruments/InstrumentsTab";
import { AdminViewTitle } from "@/features/admin/components/shared/AdminViewTitle";
import { SongsTab } from "@/features/admin/components/songs/SongsTab";
import { createLogger } from "@/utils/logger";

const log = createLogger("AdminView");

export function AdminView() {
  log.debug("Admin View");

  return (
    <div className="min-h-screen">
      <main className="w-full max-w-6xl mx-auto px-6 py-6 bg-background">
        <section className="flex flex-1 flex-col items-center justify-center gap-4 px-5 py-6 lg:gap-6 lg:p-4">

        <AdminViewTitle />

          <Separator />

          <Tabs defaultValue="songs" className="w-full h-full flex flex-col">
            <TabsList className="mb-6 mx-auto h-auto shrink-0 gap-6 rounded-none bg-transparent p-0">
              <TabsTrigger value="songs" 
              className="text-base rounded-none border-0 border-b-2 border-transparent bg-transparent px-5 py-3 shadow-none data-active:border-foreground"
              >Songs</TabsTrigger>
              <TabsTrigger value="concerts" 
              className="text-base rounded-none border-0 border-b-2 border-transparent bg-transparent px-5 py-3 shadow-none data-active:border-foreground"
              >Concerts</TabsTrigger>
              <TabsTrigger value="instruments" 
               className="text-base rounded-none border-0 border-b-2 border-transparent bg-transparent px-5 py-3 shadow-none data-active:border-foreground"
              >Instruments</TabsTrigger>
            </TabsList>
            <TabsContent value="songs">
              <SongsTab />
            </TabsContent>
            <TabsContent value="concerts">
              <ConcertsTab />
            </TabsContent>
            <TabsContent value="instruments" className="flex-1 min-h-0 mt-0">
              <InstrumentsTab />
            </TabsContent>
          </Tabs>
        </section>
      </main>
    </div>
  );
}
