import type { ReactNode } from "react";

type MusicianLayoutProps = {
  children: ReactNode;
};

export function MusicianLayout({ children }: MusicianLayoutProps) {
  return (
    <div className="min-h-screen flex flex-col">
      <main className="w-full max-w-5xl mx-auto flex flex-col flex-1 px-3 lg:px-6 py-6 pb-10 bg-background ">
        <section className="flex flex-1 flex-col items-center justify-start gap-4 md:px-3 lg:gap-6 lg:p-0">
          {children}
        </section>
      </main>
    </div>
  );
}
