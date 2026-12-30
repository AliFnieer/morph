"use client";

import { LogoMark } from "@/components/logo";
import { StatusPill } from "@/components/sidebar";
import { ThemeToggle } from "@/components/theme-toggle";
import { useActiveSection } from "@/hooks/use-active-section";
import { NAV_ITEMS, SECTION_IDS } from "@/lib/navigation";
import { cn } from "@/lib/utils";

export function MobileHeader() {
  return (
    <header className="sticky top-0 z-40 flex items-center justify-between gap-3 border-b border-border/70 bg-background/75 px-4 py-3 backdrop-blur-2xl lg:hidden">
      <a href="#top" className="flex items-center gap-2" aria-label="Morph home">
        <LogoMark className="size-8" />
        <span className="text-[15px] font-semibold tracking-[-0.03em]">
          morph
        </span>
      </a>
      <div className="flex items-center gap-2">
        <StatusPill compact />
        <ThemeToggle className="size-9" />
      </div>
    </header>
  );
}

export function MobileNav() {
  const active = useActiveSection(SECTION_IDS);

  return (
    <nav
      className="fixed inset-x-0 bottom-0 z-40 border-t border-border/70 bg-background/85 pb-[env(safe-area-inset-bottom)] backdrop-blur-2xl lg:hidden"
      aria-label="Sections"
    >
      <div className="mx-auto grid max-w-md grid-cols-4 px-2 py-1.5">
        {NAV_ITEMS.map((item) => {
          const Icon = item.icon;
          const isActive = active === item.id;
          return (
            <a
              key={item.id}
              href={`#${item.id}`}
              className={cn(
                "flex flex-col items-center gap-1 rounded-xl px-1 py-2 text-[10px] font-medium transition",
                isActive
                  ? "text-brand"
                  : "text-muted-foreground hover:text-foreground",
              )}
            >
              <span
                className={cn(
                  "flex size-8 items-center justify-center rounded-lg transition",
                  isActive && "bg-brand/10",
                )}
              >
                <Icon className="size-[18px]" strokeWidth={1.9} />
              </span>
              {item.label}
            </a>
          );
        })}
      </div>
    </nav>
  );
}
