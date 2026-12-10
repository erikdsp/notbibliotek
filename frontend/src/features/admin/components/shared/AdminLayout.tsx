import type { ReactNode } from "react";

type AdminLayoutProps = {
  children: ReactNode;
};

export function AdminLayout({ children }: AdminLayoutProps) {
  return (
    <div className="min-h-screen">
      <main className="w-full max-w-6xl mx-auto px-6 py-6 bg-background">
        <section className="flex flex-1 flex-col items-center justify-center gap-4 px-5 py-6 lg:gap-6 lg:p-4">
          {children}
        </section>
      </main>
    </div>
  );
}
