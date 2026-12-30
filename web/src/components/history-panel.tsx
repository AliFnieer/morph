"use client";

import {
  ArrowRight,
  Clock,
  Download,
  History as HistoryIcon,
  Trash2,
  X,
} from "lucide-react";
import { FormatGlyph } from "@/components/format-glyph";
import { useMorph } from "@/components/morph-provider";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Tooltip } from "@/components/ui/tooltip";
import {
  cn,
  formatBytes,
  formatRelativeTime,
  isExpired,
} from "@/lib/utils";

export function HistoryPanel() {
  const { history, clearHistory, removeHistory } = useMorph();

  return (
    <section id="history" className="scroll-mt-24">
      <div className="mb-5 flex flex-wrap items-end justify-between gap-3">
        <div>
          <div className="flex items-center gap-2">
            <h2 className="text-xl font-semibold tracking-tight sm:text-2xl">
              Recent conversions
            </h2>
            <Badge variant="default">
              <HistoryIcon className="size-3" />
              local to this browser
            </Badge>
          </div>
          <p className="mt-1.5 max-w-xl text-sm text-muted-foreground">
            A lightweight trail of your last conversions. Stored in
            localStorage, never on a server.
          </p>
        </div>
        {history.length > 0 ? (
          <Button variant="ghost" size="sm" onClick={clearHistory}>
            <Trash2 className="size-3.5" />
            Clear history
          </Button>
        ) : null}
      </div>

      <Card className="overflow-hidden">
        {history.length === 0 ? (
          <div className="flex flex-col items-center gap-3 px-6 py-14 text-center">
            <div className="flex size-12 items-center justify-center rounded-2xl border border-border bg-surface-muted text-muted-foreground">
              <Clock className="size-5" />
            </div>
            <div>
              <p className="text-sm font-medium">Nothing converted yet</p>
              <p className="mx-auto mt-1 max-w-sm text-xs leading-relaxed text-muted-foreground">
                Your completed conversions will appear here with a temporary
                download link.
              </p>
            </div>
            <Button variant="secondary" size="sm" asChild>
              <a href="#convert">
                Convert your first file
                <ArrowRight className="size-3.5" />
              </a>
            </Button>
          </div>
        ) : (
          <ul className="divide-y divide-border">
            {history.map((entry) => {
              const expired = isExpired(entry.expiresAt);
              return (
                <li
                  key={entry.id}
                  className={cn(
                    "flex items-center gap-3 px-4 py-3.5 transition hover:bg-surface-muted/30 sm:px-5",
                    expired && "opacity-70",
                  )}
                >
                  <FormatGlyph ext={entry.to} size="md" />
                  <div className="min-w-0 flex-1">
                    <p className="truncate text-sm font-medium">
                      {entry.filename}
                    </p>
                    <div className="mt-0.5 flex flex-wrap items-center gap-1.5 text-[11px] text-muted-foreground">
                      <span className="font-mono uppercase">{entry.from}</span>
                      <ArrowRight className="size-3" />
                      <span className="font-mono uppercase">{entry.to}</span>
                      <span aria-hidden>·</span>
                      <span>{formatBytes(entry.size)}</span>
                      <span aria-hidden>·</span>
                      <span>{formatRelativeTime(entry.at)}</span>
                    </div>
                  </div>

                  {expired ? (
                    <Badge variant="warning">expired</Badge>
                  ) : (
                    <Tooltip label={`Download ${entry.filename}`}>
                      <a
                        href={entry.downloadUrl}
                        download={entry.filename}
                        className="flex size-9 items-center justify-center rounded-xl border border-border bg-surface text-muted-foreground transition hover:border-brand/30 hover:text-foreground"
                        aria-label={`Download ${entry.filename}`}
                      >
                        <Download className="size-4" />
                      </a>
                    </Tooltip>
                  )}

                  <button
                    type="button"
                    onClick={() => removeHistory(entry.id)}
                    className="flex size-8 items-center justify-center rounded-lg text-muted-foreground/60 transition hover:bg-danger/10 hover:text-danger"
                    aria-label={`Remove ${entry.filename} from history`}
                  >
                    <X className="size-3.5" />
                  </button>
                </li>
              );
            })}
          </ul>
        )}
      </Card>
    </section>
  );
}
