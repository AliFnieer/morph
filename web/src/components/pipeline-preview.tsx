import { ArrowRight, ShieldCheck } from "lucide-react";
import { FormatGlyph } from "@/components/format-glyph";
import { Badge } from "@/components/ui/badge";
import { formatCategory, formatName } from "@/lib/format";
import { cn } from "@/lib/utils";

const FORMAT_CHIPS = [
  "pdf",
  "docx",
  "png",
  "jpg",
  "json",
  "yaml",
  "md",
  "csv",
  "zip",
  "mp4",
  "svg",
  "epub",
  "xlsx",
  "html",
  "wav",
  "toml",
];

function FileCard({
  ext,
  filename,
  className,
}: {
  ext: string;
  filename: string;
  className?: string;
}) {
  return (
    <div
      className={cn(
        "w-[7.25rem] rounded-2xl border border-border bg-surface/80 p-3 text-center shadow-sm",
        className,
      )}
    >
      <FormatGlyph ext={ext} size="lg" className="mx-auto" />
      <p className="mt-2 truncate font-mono text-[11px] text-foreground">
        {filename}
      </p>
      <p className="truncate text-[10px] text-muted-foreground">
        {formatName(ext)}
      </p>
    </div>
  );
}

export function PipelinePreview() {
  return (
    <div className="relative mx-auto w-full max-w-md">
      <div className="absolute -inset-8 rounded-[3rem] bg-[radial-gradient(circle_at_30%_20%,var(--glow-a),transparent_60%),radial-gradient(circle_at_75%_80%,var(--glow-b),transparent_55%)] blur-2xl" />

      <div className="relative overflow-hidden rounded-[2rem] border border-border bg-surface/75 p-5 shadow-[0_40px_100px_-52px_rgba(2,6,23,0.9)] backdrop-blur-2xl">
        <div className="flex items-center justify-between">
          <span className="text-xs font-medium text-muted-foreground">
            morph engine
          </span>
          <Badge variant="success">
            <span className="size-1.5 rounded-full bg-success" />
            local
          </Badge>
        </div>

        <div className="mt-6 flex items-center gap-2.5">
          <FileCard ext="pdf" filename="report.pdf" className="animate-float" />
          <div className="flex flex-1 flex-col items-center gap-1.5">
            <div className="relative h-px w-full bg-gradient-to-r from-brand/10 via-brand to-accent/30">
              <span className="absolute left-1/2 top-1/2 flex size-6 -translate-x-1/2 -translate-y-1/2 items-center justify-center rounded-full border border-brand/30 bg-surface text-brand shadow-sm">
                <ArrowRight className="size-3" />
              </span>
            </div>
            <span className="font-mono text-[10px] text-muted-foreground">
              18 ms
            </span>
          </div>
          <FileCard
            ext="docx"
            filename="report.docx"
            className="animate-float-slow"
          />
        </div>

        <div className="mt-6 rounded-2xl border border-border bg-surface-muted/40 p-3">
          <div className="flex items-center justify-between text-[11px] font-medium">
            <span className="text-muted-foreground">Supported formats</span>
            <span className="font-mono text-foreground">67</span>
          </div>
          <div className="mt-3 grid grid-cols-8 gap-1.5">
            {FORMAT_CHIPS.map((ext) => (
              <span
                key={ext}
                className={cn(
                  "flex h-6 items-center justify-center rounded-md border border-white/5 bg-gradient-to-br font-mono text-[8px] font-semibold uppercase tracking-wide",
                  formatCategory(ext) && "text-muted-foreground",
                  categoryChip(ext),
                )}
              >
                {ext.slice(0, 4)}
              </span>
            ))}
          </div>
        </div>

        <div className="mt-4 flex items-center gap-2 text-[11px] text-muted-foreground">
          <ShieldCheck className="size-3.5 text-success" />
          Converts locally, never uploaded to a third party
        </div>
      </div>

      <div className="absolute -right-3 -top-4 hidden rotate-3 rounded-xl border border-border bg-surface/90 px-3 py-2 shadow-lg backdrop-blur sm:block">
        <p className="font-mono text-[10px] uppercase tracking-wide text-muted-foreground">
          433 pairs
        </p>
        <p className="text-[10px] font-medium">one registry</p>
      </div>

      <div className="absolute -bottom-4 -left-3 hidden -rotate-2 items-center gap-2 rounded-xl border border-border bg-surface/90 px-3 py-2 shadow-lg backdrop-blur sm:flex">
        <span className="flex size-2">
          <span className="absolute size-2 animate-ping rounded-full bg-success opacity-50" />
          <span className="relative size-2 rounded-full bg-success" />
        </span>
        <span className="text-[10px] font-medium">privacy first</span>
      </div>
    </div>
  );
}

function categoryChip(ext: string): string {
  const category = formatCategory(ext);
  switch (category) {
    case "Images":
      return "from-fuchsia-500/15 to-pink-500/5 text-fuchsia-500 dark:text-fuchsia-300";
    case "Data/Config":
      return "from-amber-500/15 to-amber-500/5 text-amber-500 dark:text-amber-300";
    case "Office (OOXML)":
      return "from-blue-500/15 to-blue-500/5 text-blue-500 dark:text-blue-300";
    case "Archives":
      return "from-yellow-500/15 to-yellow-500/5 text-yellow-500 dark:text-yellow-300";
    case "Video":
      return "from-purple-500/15 to-purple-500/5 text-purple-500 dark:text-purple-300";
    case "Audio":
      return "from-indigo-500/15 to-indigo-500/5 text-indigo-500 dark:text-indigo-300";
    case "Text/Markup":
      return "from-sky-500/15 to-sky-500/5 text-sky-500 dark:text-sky-300";
    default:
      return "from-slate-500/15 to-slate-500/5 text-slate-500 dark:text-slate-300";
  }
}
