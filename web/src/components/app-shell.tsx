import { MobileHeader, MobileNav } from "./mobile-nav";
import { Sidebar } from "./sidebar";

export function AppShell({ children }: { children: React.ReactNode }) {
  return (
    <div id="top" className="relative min-h-screen">
      <div aria-hidden className="pointer-events-none fixed inset-0 overflow-hidden">
        <div className="absolute inset-0 bg-grid opacity-70" />
        <div
          className="absolute -top-48 left-1/2 h-[36rem] w-[36rem] -translate-x-1/2 rounded-full blur-[130px]"
          style={{ background: "var(--glow-a)" }}
        />
        <div
          className="absolute -bottom-48 right-[-10rem] h-[30rem] w-[30rem] rounded-full blur-[130px]"
          style={{ background: "var(--glow-b)" }}
        />
        <div className="absolute inset-x-0 top-0 h-px bg-gradient-to-r from-transparent via-border to-transparent" />
      </div>

      <Sidebar />
      <MobileHeader />

      <div className="relative lg:pl-72">
        <main className="mx-auto w-full max-w-6xl px-4 pb-28 pt-8 sm:px-6 lg:px-10 lg:pb-20 lg:pt-12">
          {children}
        </main>
      </div>

      <MobileNav />
    </div>
  );
}
