"use client";

import {
  ArrowRight,
  CheckCircle2,
  Copy,
  Download,
  Trash2,
} from "lucide-react";
import { toast } from "sonner";
import { FormatGlyph } from "@/components/format-glyph";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Tooltip } from "@/components/ui/tooltip";
import type { ConversionResult } from "@/lib/types";
import { cn, formatBytes } from "@/lib/utils";

export function ConversionResults({
  results,
  onClear,
}: {
  results: ConversionResult[];
  onClear: () => void;
}) {
  if (results.length === 0) return null;

  return (
    <div className="mt-4 animate-fade-up">
      <div className="mb-3 flex items-center justify-between">
        <div className="flex items-center gap-2">
          <h3 className="text-sm font-semibold">Results</h3>
          <Badge variant="success">
            {results.length} {results.length === 1 ? "file" : "files"}
          </Badge>
        </div>
        <Button variant="ghost" size="sm" onClick={onClear}>
          <Trash2 className="size-3.5" />
          Clear
        </Button>
      </div>

      <div className="grid gap-3 sm:grid-cols-2">
        {results.map((result) => (
          <ResultCard key={result.id} result={result} />
        ))}
      </div>
    </div>
  );
}

function ResultCard({ result }: { result: ConversionResult }) {
  async function copyLink() {
    const url = new URL(result.downloadUrl, window.location.origin).toString();
    try {
      await navigator.clipboard.writeText(url);
      toast.success("Download link copied");
    } catch {
      toast.error("Could not copy the download link");
    }
  }

  return (
    <Card className="group overflow-hidden p-4">
      <div className="flex items-start gap-3">
        <FormatGlyph ext={result.to} size="lg" />
        <div className="min-w-0 flex-1">
          <p className="truncate text-sm font-semibold">{result.filename}</p>
          <div className="mt-1 flex flex-wrap items-center gap-1.5 text-[11px] text-muted-foreground">
            <span className="font-mono uppercase">{result.from}</span>
            <ArrowRight className="size-3" />
            <span className="font-mono uppercase">{result.to}</span>
            <span aria-hidden>·</span>
            <span>{formatBytes(result.size)}</span>
            <span aria-hidden>·</span>
            <span>{result.durationMs} ms</span>
          </div>
          <div className="mt-2 flex items-center gap-1.5">
            <Badge variant="success">
              <CheckCircle2 className="size-3" />
              ready
            </Badge>
            <span className="text-[10px] text-muted-foreground">
              temporary link
            </span>
          </div>
        </div>
      </div>

      <div className="mt-4 flex items-center gap-2">
        <Tooltip label="Copy download link">
          <button
            type="button"
            onClick={() => void copyLink()}
            className={cn(
              "flex size-9 items-center justify-center rounded-xl border border-border bg-surface text-muted-foreground transition",
              "hover:border-brand/30 hover:text-foreground",
            )}
            aria-label={`Copy download link for ${result.filename}`}
          >
            <Copy className="size-4" />
          </button>
        </Tooltip>
        <Button variant="brand" size="sm" className="flex-1" asChild>
          <a href={result.downloadUrl} download={result.filename}>
            <Download className="size-4" />
            Download
          </a>
        </Button>
      </div>
    </Card>
  );
}
