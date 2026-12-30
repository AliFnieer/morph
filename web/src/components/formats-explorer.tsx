"use client";

import {
  ArrowRight,
  LayoutGrid,
  Loader2,
  RefreshCw,
  Search,
  Sparkles,
} from "lucide-react";
import { useMemo, useState } from "react";
import { FormatGlyph } from "@/components/format-glyph";
import { useMorph } from "@/components/morph-provider";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import {
  formatCategory,
  formatName,
  sortCategories,
} from "@/lib/format";
import type { FormatInfo } from "@/lib/types";
import { cn } from "@/lib/utils";

const PAGE_SIZE = 12;

export function FormatsExplorer() {
  const {
    formats,
    info,
    status,
    error,
    refresh,
    requestConversion,
  } = useMorph();
  const [query, setQuery] = useState("");
  const [category, setCategory] = useState("All");
  const [visible, setVisible] = useState(PAGE_SIZE);

  const categories = useMemo(() => {
    const names =
      info?.categories.map((entry) => entry.name) ??
      [...new Set(formats.flatMap((format) => format.categories))];
    return ["All", ...sortCategories(names)];
  }, [formats, info]);

  const filtered = useMemo(() => {
    const needle = query.trim().toLowerCase();
    return formats.filter((format) => {
      if (category !== "All" && !format.categories.includes(category)) {
        return false;
      }
      if (!needle) return true;
      return (
        format.ext.toLowerCase().includes(needle) ||
        formatName(format.ext).toLowerCase().includes(needle) ||
        format.targets.some((target) => target.includes(needle)) ||
        format.sources.some((source) => source.includes(needle))
      );
    });
  }, [category, formats, query]);

  const shown = filtered.slice(0, visible);

  return (
    <section id="formats" className="scroll-mt-24">
      <div className="mb-5 flex flex-wrap items-end justify-between gap-3">
        <div>
          <div className="flex items-center gap-2">
            <h2 className="text-xl font-semibold tracking-tight sm:text-2xl">
              Explore the matrix
            </h2>
            <Badge variant="brand">
              <LayoutGrid className="size-3" />
              {status === "online" && info
                ? `${info.formatCount} formats`
                : "registry"}
            </Badge>
          </div>
          <p className="mt-1.5 max-w-2xl text-sm text-muted-foreground">
            Search every source format and tap a target to load it into the
            converter. The list comes straight from the Go registry.
          </p>
        </div>
        {status === "online" && info ? (
          <Badge variant="outline">
            <Sparkles className="size-3" />
            {info.conversionCount.toLocaleString()} pairs
          </Badge>
        ) : null}
      </div>

      <Card className="overflow-hidden">
        <div className="flex flex-col gap-3 border-b border-border p-3.5 sm:flex-row sm:items-center">
          <div className="relative flex-1">
            <Search className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
            <Input
              value={query}
              onChange={(event) => {
                setQuery(event.target.value);
                setVisible(PAGE_SIZE);
              }}
              placeholder="Search formats, sources, or targets…"
              className="pl-9"
              aria-label="Search formats"
            />
          </div>
          <div className="flex items-center gap-1.5 overflow-x-auto pb-0.5 no-scrollbar">
            {categories.map((name) => (
              <button
                key={name}
                type="button"
                onClick={() => {
                  setCategory(name);
                  setVisible(PAGE_SIZE);
                }}
                className={cn(
                  "whitespace-nowrap rounded-lg border px-2.5 py-1.5 text-[11px] font-medium transition",
                  category === name
                    ? "border-brand/30 bg-brand/10 text-brand"
                    : "border-border bg-surface text-muted-foreground hover:border-brand/25 hover:text-foreground",
                )}
              >
                {name}
              </button>
            ))}
          </div>
        </div>

        {status === "loading" ? (
          <SkeletonGrid />
        ) : status === "offline" ? (
          <div className="flex flex-col items-center gap-3 px-6 py-16 text-center">
            <div className="flex size-12 items-center justify-center rounded-2xl border border-warning/25 bg-warning/10 text-warning">
              <RefreshCw className="size-5" />
            </div>
            <div>
              <p className="text-sm font-medium">Waiting for the registry</p>
              <p className="mx-auto mt-1 max-w-md text-xs leading-relaxed text-muted-foreground">
                {error ??
                  "The formats list is served by the Gin API. Start it and retry."}
              </p>
            </div>
            <Button variant="secondary" size="sm" onClick={() => void refresh()}>
              <RefreshCw className="size-3.5" />
              Retry
            </Button>
          </div>
        ) : filtered.length === 0 ? (
          <div className="flex flex-col items-center gap-2 px-6 py-16 text-center">
            <div className="flex size-12 items-center justify-center rounded-2xl border border-border bg-surface-muted text-muted-foreground">
              <Search className="size-5" />
            </div>
            <p className="text-sm font-medium">No formats match</p>
            <p className="max-w-sm text-xs text-muted-foreground">
              Try a different keyword or clear the category filter.
            </p>
            <Button
              variant="ghost"
              size="sm"
              onClick={() => {
                setQuery("");
                setCategory("All");
                setVisible(PAGE_SIZE);
              }}
            >
              Reset filters
            </Button>
          </div>
        ) : (
          <div className="grid gap-3 p-3.5 sm:grid-cols-2 xl:grid-cols-3">
            {shown.map((format) => (
              <FormatCard
                key={format.ext}
                format={format}
                onSelect={requestConversion}
              />
            ))}
          </div>
        )}

        {status === "online" && filtered.length > visible ? (
          <div className="flex items-center justify-between gap-3 border-t border-border px-4 py-3">
            <p className="text-[11px] text-muted-foreground">
              Showing {shown.length} of {filtered.length} source formats
            </p>
            <Button
              variant="secondary"
              size="sm"
              onClick={() => setVisible((current) => current + PAGE_SIZE)}
            >
              <Loader2 className="size-3.5" />
              Show more
            </Button>
          </div>
        ) : null}
      </Card>
    </section>
  );
}

function FormatCard({
  format,
  onSelect,
}: {
  format: FormatInfo;
  onSelect: (request: { from: string; to: string }) => void;
}) {
  const category = format.categories[0] ?? formatCategory(format.ext);
  const previewTargets = format.targets.slice(0, 6);
  const remaining = format.targets.length - previewTargets.length;

  return (
    <div className="group rounded-2xl border border-border bg-surface-muted/25 p-3.5 transition hover:border-brand/30 hover:bg-surface-muted/50">
      <div className="flex items-start gap-3">
        <FormatGlyph ext={format.ext} category={category} size="md" />
        <div className="min-w-0 flex-1">
          <div className="flex items-center gap-2">
            <p className="font-mono text-sm font-semibold uppercase tracking-tight">
              {format.ext}
            </p>
            <Badge variant="outline" className="px-1.5 py-0 text-[9px]">
              {format.targets.length} out
            </Badge>
          </div>
          <p className="truncate text-[11px] text-muted-foreground">
            {formatName(format.ext)}
          </p>
        </div>
      </div>

      <div className="mt-3 flex flex-wrap gap-1.5">
        {previewTargets.map((target) => (
          <button
            key={target}
            type="button"
            onClick={() => onSelect({ from: format.ext, to: target })}
            title={`Convert ${format.ext.toUpperCase()} to ${target.toUpperCase()}`}
            className="inline-flex items-center gap-1 rounded-md border border-border bg-surface px-1.5 py-0.5 font-mono text-[9px] font-semibold uppercase text-muted-foreground transition hover:border-brand/40 hover:bg-brand/5 hover:text-brand"
          >
            {target}
            <ArrowRight className="size-2.5 opacity-40" />
          </button>
        ))}
        {remaining > 0 ? (
          <span className="inline-flex items-center rounded-md border border-dashed border-border px-1.5 py-0.5 font-mono text-[9px] text-muted-foreground/70">
            +{remaining}
          </span>
        ) : null}
      </div>

      {format.sources.length > 0 ? (
        <p className="mt-2.5 truncate text-[10px] text-muted-foreground/70">
          accepts {format.sources.slice(0, 4).join(", ")}
          {format.sources.length > 4 ? ` +${format.sources.length - 4}` : ""}
        </p>
      ) : null}
    </div>
  );
}

function SkeletonGrid() {
  return (
    <div className="grid gap-3 p-3.5 sm:grid-cols-2 xl:grid-cols-3">
      {Array.from({ length: 6 }).map((_, index) => (
        <div
          key={index}
          className="rounded-2xl border border-border bg-surface-muted/25 p-3.5"
        >
          <div className="flex items-center gap-3">
            <div className="shimmer size-9 rounded-xl" />
            <div className="flex-1 space-y-2">
              <div className="shimmer h-3 w-14 rounded" />
              <div className="shimmer h-2.5 w-24 rounded" />
            </div>
          </div>
          <div className="mt-3 flex gap-1.5">
            {Array.from({ length: 3 }).map((__, chip) => (
              <div key={chip} className="shimmer h-4 w-10 rounded" />
            ))}
          </div>
        </div>
      ))}
    </div>
  );
}
