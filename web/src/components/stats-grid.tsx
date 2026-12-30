"use client";

import {
  Layers,
  LayoutGrid,
  Repeat2,
  Server,
  ShieldCheck,
} from "lucide-react";
import { useMorph } from "@/components/morph-provider";
import { Card } from "@/components/ui/card";
import { cn } from "@/lib/utils";

const CARDS = [
  {
    key: "conversions",
    label: "Conversions",
    hint: "registered format pairs",
    icon: Repeat2,
    accent: "from-brand/20 to-brand/5 text-brand",
  },
  {
    key: "formats",
    label: "Formats",
    hint: "sources & targets",
    icon: LayoutGrid,
    accent: "from-accent/20 to-accent/5 text-accent",
  },
  {
    key: "categories",
    label: "Families",
    hint: "document categories",
    icon: Layers,
    accent: "from-fuchsia-500/20 to-fuchsia-500/5 text-fuchsia-500 dark:text-fuchsia-300",
  },
  {
    key: "engine",
    label: "Engine",
    hint: "Go + Gin, local only",
    icon: Server,
    accent: "from-emerald-500/20 to-emerald-500/5 text-emerald-500 dark:text-emerald-300",
  },
] as const;

export function StatsGrid() {
  const { info, status } = useMorph();

  const values: Record<(typeof CARDS)[number]["key"], string> = {
    conversions:
      status === "online" && info
        ? info.conversionCount.toLocaleString()
        : "—",
    formats: status === "online" && info ? info.formatCount.toLocaleString() : "—",
    categories:
      status === "online" && info ? info.categoryCount.toLocaleString() : "—",
    engine: status === "online" ? "Online" : status === "loading" ? "…" : "Offline",
  };

  return (
    <div className="grid grid-cols-2 gap-3 sm:gap-4 xl:grid-cols-4">
      {CARDS.map((card, index) => {
        const Icon = card.icon;
        const isEngine = card.key === "engine";
        return (
          <Card
            key={card.key}
            className="animate-fade-up overflow-hidden p-4 sm:p-5"
            style={{ animationDelay: `${index * 70}ms` }}
          >
            <div className="flex items-start justify-between gap-3">
              <div>
                <p className="text-[11px] font-medium uppercase tracking-[0.14em] text-muted-foreground">
                  {card.label}
                </p>
                <p className="mt-2 text-2xl font-semibold tabular-nums tracking-[-0.03em] sm:text-3xl">
                  {values[card.key]}
                </p>
                <p className="mt-1 text-[11px] text-muted-foreground">
                  {card.hint}
                </p>
              </div>
              <span
                className={cn(
                  "flex size-9 shrink-0 items-center justify-center rounded-xl border border-white/10 bg-gradient-to-br",
                  card.accent,
                )}
              >
                {isEngine && status === "online" ? (
                  <ShieldCheck className="size-[18px]" strokeWidth={1.8} />
                ) : (
                  <Icon className="size-[18px]" strokeWidth={1.8} />
                )}
              </span>
            </div>
            <div className="mt-4 h-px w-full bg-gradient-to-r from-border via-border to-transparent" />
            <p className="mt-3 flex items-center gap-1.5 text-[10px] text-muted-foreground/80">
              <span
                className={cn(
                  "size-1.5 rounded-full",
                  card.key === "engine"
                    ? status === "online"
                      ? "bg-success"
                      : status === "loading"
                        ? "bg-warning animate-pulse"
                        : "bg-danger"
                    : "bg-brand",
                )}
              />
              {card.key === "engine"
                ? status === "online"
                  ? "Accepting conversions"
                  : status === "loading"
                    ? "Waking up the API"
                    : "Start the local API"
                : "served by the registry"}
            </p>
          </Card>
        );
      })}
    </div>
  );
}
