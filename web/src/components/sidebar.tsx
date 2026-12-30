"use client";

import { RefreshCw } from "lucide-react";
import { GithubIcon } from "@/components/github-icon";
import { useMorph } from "@/components/morph-provider";
import { Logo } from "@/components/logo";
import { ThemeToggle } from "@/components/theme-toggle";
import { Tooltip } from "@/components/ui/tooltip";
import { useActiveSection } from "@/hooks/use-active-section";
import { NAV_ITEMS, SECTION_IDS } from "@/lib/navigation";
import { cn } from "@/lib/utils";

export function StatusPill({ compact = false }: { compact?: boolean }) {
  const { status, info, refresh } = useMorph();

  const label =
    status === "loading"
      ? "Connecting"
      : status === "online"
        ? "API online"
        : "API offline";
  const dot =
    status === "loading"
      ? "bg-warning animate-pulse"
      : status === "online"
        ? "bg-success"
        : "bg-danger";

  if (compact) {
    return (
      <span className="inline-flex items-center gap-2 rounded-full border border-border bg-surface/70 px-2.5 py-1 text-[11px] font-medium text-muted-foreground">
        <span className={cn("size-1.5 rounded-full", dot)} />
        {label}
        {status === "online" && info ? (
          <span className="font-mono text-[10px] text-muted-foreground/70">
            v{info.version}
          </span>
        ) : null}
      </span>
    );
  }

  return (
    <div className="rounded-2xl border border-border bg-surface/60 p-3.5">
      <div className="flex items-center justify-between gap-2">
        <span className="inline-flex items-center gap-2 text-xs font-medium">
          <span className="relative flex size-2">
            <span
              className={cn(
                "absolute inset-0 rounded-full opacity-40",
                status === "online" && "animate-ping bg-success",
              )}
            />
            <span className={cn("relative size-2 rounded-full", dot)} />
          </span>
          {label}
        </span>
        {status === "offline" ? (
          <Tooltip label="Retry connection">
            <button
              type="button"
              onClick={() => void refresh()}
              className="flex size-7 items-center justify-center rounded-lg text-muted-foreground transition hover:bg-surface-muted hover:text-foreground"
              aria-label="Retry API connection"
            >
              <RefreshCw className="size-3.5" />
            </button>
          </Tooltip>
        ) : (
          <span className="font-mono text-[10px] text-muted-foreground/70">
            {status === "online" && info ? `v${info.version}` : "…"}
          </span>
        )}
      </div>
      <p className="mt-2 text-[11px] leading-relaxed text-muted-foreground">
        {status === "online" && info
          ? `${info.conversionCount.toLocaleString()} conversions across ${info.formatCount} formats.`
          : status === "loading"
            ? "Reaching the local conversion engine…"
            : "Start the Gin API on :8080 to convert files."}
      </p>
    </div>
  );
}

export function Sidebar() {
  const active = useActiveSection(SECTION_IDS);

  return (
    <aside className="fixed inset-y-0 left-0 z-40 hidden w-72 flex-col border-r border-border/70 bg-surface/55 px-5 py-6 backdrop-blur-2xl lg:flex">
      <a href="#top" className="mb-8 inline-flex" aria-label="Morph home">
        <Logo />
      </a>

      <nav className="flex flex-1 flex-col gap-1" aria-label="Sections">
        <p className="mb-2 px-3 text-[10px] font-semibold uppercase tracking-[0.18em] text-muted-foreground/60">
          Workspace
        </p>
        {NAV_ITEMS.map((item) => {
          const Icon = item.icon;
          const isActive = active === item.id;
          return (
            <a
              key={item.id}
              href={`#${item.id}`}
              className={cn(
                "group relative flex items-center gap-3 rounded-xl px-3 py-2.5 transition",
                isActive
                  ? "bg-surface-muted text-foreground"
                  : "text-muted-foreground hover:bg-surface-muted/60 hover:text-foreground",
              )}
            >
              <span
                className={cn(
                  "flex size-8 items-center justify-center rounded-lg border transition",
                  isActive
                    ? "border-brand/25 bg-brand/10 text-brand"
                    : "border-border bg-surface/60 text-muted-foreground group-hover:text-foreground",
                )}
              >
                <Icon className="size-4" strokeWidth={1.9} />
              </span>
              <span className="flex min-w-0 flex-1 flex-col">
                <span className="text-sm font-medium leading-tight">
                  {item.label}
                </span>
                <span className="truncate text-[11px] text-muted-foreground">
                  {item.hint}
                </span>
              </span>
              {isActive ? (
                <span className="size-1.5 rounded-full bg-brand" />
              ) : null}
            </a>
          );
        })}
      </nav>

      <div className="mt-6 space-y-4">
        <StatusPill />
        <div className="flex items-center justify-between">
          <ThemeToggle />
          <Tooltip label="View on GitHub" side="top">
            <a
              href="https://github.com/AliFnieer/morph"
              target="_blank"
              rel="noreferrer"
              className="flex size-10 items-center justify-center rounded-xl border border-border bg-surface/70 text-muted-foreground shadow-sm transition hover:border-brand/30 hover:text-foreground"
              aria-label="View morph on GitHub"
            >
              <GithubIcon className="size-[18px]" />
            </a>
          </Tooltip>
        </div>
        <p className="text-[10px] leading-relaxed text-muted-foreground/60">
          Offline by design. Files never leave the machine running the engine.
        </p>
      </div>
    </aside>
  );
}
