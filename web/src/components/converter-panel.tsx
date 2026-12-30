"use client";

import {
  AlertTriangle,
  ArrowRight,
  Files,
  Loader2,
  Lock,
  Plus,
  RefreshCw,
  ShieldCheck,
  Sparkles,
  Upload,
  X,
  Zap,
} from "lucide-react";
import {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ChangeEvent,
  type DragEvent,
  type KeyboardEvent,
} from "react";
import { toast } from "sonner";
import { ConversionResults } from "@/components/conversion-results";
import { FormatGlyph } from "@/components/format-glyph";
import { useMorph } from "@/components/morph-provider";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { FormatPicker } from "@/components/ui/format-picker";
import { api, ApiError } from "@/lib/api";
import {
  buildSourceGroups,
  buildTargetGroups,
  formatCategory,
  formatName,
} from "@/lib/format";
import type { ConversionResult } from "@/lib/types";
import {
  cn,
  extensionOf,
  fileBaseName,
  formatBytes,
  pluralize,
} from "@/lib/utils";

const MAX_FILES = 10;

type ConversionError = {
  message: string;
  suggestions: string[];
};

export function ConverterPanel() {
  const {
    conversions,
    formats,
    info,
    status,
    error: apiError,
    refresh,
    addHistory,
    prefill,
    consumePrefill,
  } = useMorph();

  const [files, setFiles] = useState<File[]>([]);
  const [target, setTarget] = useState("");
  const [sourceOverride, setSourceOverride] = useState("");
  const [dragging, setDragging] = useState(false);
  const [busy, setBusy] = useState(false);
  const [progress, setProgress] = useState(0);
  const [currentFile, setCurrentFile] = useState<string | null>(null);
  const [results, setResults] = useState<ConversionResult[]>([]);
  const [conversionError, setConversionError] =
    useState<ConversionError | null>(null);

  const inputRef = useRef<HTMLInputElement>(null);
  const dragDepth = useRef(0);
  const abortRef = useRef<AbortController | null>(null);

  useEffect(() => {
    if (!prefill) return;
    setTarget(prefill.to);
    setSourceOverride(prefill.from ?? "");
    document
      .getElementById("converter")
      ?.scrollIntoView({ behavior: "smooth", block: "start" });
    consumePrefill();
  }, [consumePrefill, prefill]);

  const sourceExtensions = useMemo(() => {
    if (sourceOverride) return [sourceOverride];
    return [
      ...new Set(
        files
          .map((file) => extensionOf(file.name))
          .filter((extension) => extension !== ""),
      ),
    ];
  }, [files, sourceOverride]);

  const targetGroups = useMemo(
    () => buildTargetGroups(conversions, sourceExtensions),
    [conversions, sourceExtensions],
  );

  const sourceGroups = useMemo(
    () => buildSourceGroups(formats),
    [formats],
  );

  const availableTargets = useMemo(
    () =>
      new Set(
        targetGroups.flatMap((group) =>
          group.options.map((option) => option.value),
        ),
      ),
    [targetGroups],
  );

  const targetOption = useMemo(
    () =>
      targetGroups
        .flatMap((group) => group.options)
        .find((option) => option.value === target),
    [targetGroups, target],
  );

  const totalSize = useMemo(
    () => files.reduce((sum, file) => sum + file.size, 0),
    [files],
  );

  const maxUpload = info?.maxUploadBytes ?? 100 * 1024 * 1024;
  const targetSupported = target === "" || availableTargets.has(target);
  const canConvert =
    status === "online" &&
    !busy &&
    files.length > 0 &&
    target !== "" &&
    targetSupported;

  const addFiles = useCallback((incoming: FileList | File[]) => {
    const candidates = Array.from(incoming).filter((file) => file.size > 0);
    if (candidates.length === 0) return;

    setFiles((previous) => {
      const seen = new Set(
        previous.map(
          (file) => `${file.name}:${file.size}:${file.lastModified}`,
        ),
      );
      const fresh = candidates.filter(
        (file) => !seen.has(`${file.name}:${file.size}:${file.lastModified}`),
      );

      if (fresh.length === 0) return previous;
      const merged = [...previous, ...fresh];
      if (merged.length > MAX_FILES) {
        toast.message(`Only ${MAX_FILES} files are converted at a time.`);
      }
      return merged.slice(0, MAX_FILES);
    });

    setConversionError(null);
  }, []);

  const handleInput = useCallback(
    (event: ChangeEvent<HTMLInputElement>) => {
      if (event.target.files) addFiles(event.target.files);
      event.target.value = "";
    },
    [addFiles],
  );

  const handleDragEnter = useCallback((event: DragEvent<HTMLElement>) => {
    event.preventDefault();
    dragDepth.current += 1;
    if (event.dataTransfer.types.includes("Files")) setDragging(true);
  }, []);

  const handleDragOver = useCallback((event: DragEvent<HTMLElement>) => {
    event.preventDefault();
    event.dataTransfer.dropEffect = "copy";
  }, []);

  const handleDragLeave = useCallback((event: DragEvent<HTMLElement>) => {
    event.preventDefault();
    dragDepth.current = Math.max(0, dragDepth.current - 1);
    if (dragDepth.current === 0) setDragging(false);
  }, []);

  const handleDrop = useCallback(
    (event: DragEvent<HTMLElement>) => {
      event.preventDefault();
      dragDepth.current = 0;
      setDragging(false);
      if (busy) return;
      if (event.dataTransfer.files) addFiles(event.dataTransfer.files);
    },
    [addFiles, busy],
  );

  const removeFile = useCallback((index: number) => {
    setFiles((previous) => previous.filter((_, current) => current !== index));
    setConversionError(null);
  }, []);

  const clearFiles = useCallback(() => {
    setFiles([]);
    setResults([]);
    setConversionError(null);
    setProgress(0);
  }, []);

  const handleSuggestion = useCallback((suggestion: string) => {
    const [from, to] = suggestion.split("->").map((part) => part.trim());
    if (!from || !to) return;
    setSourceOverride(from);
    setTarget(to);
    setConversionError(null);
  }, []);

  const handleConvert = useCallback(async () => {
    if (!canConvert) return;

    setBusy(true);
    setProgress(0);
    setResults([]);
    setConversionError(null);

    const controller = new AbortController();
    abortRef.current = controller;
    const completed: ConversionResult[] = [];
    const total = files.length;

    try {
      for (const [index, file] of files.entries()) {
        setCurrentFile(file.name);
        const result = await api.convert(file, target, {
          from: sourceOverride || undefined,
          signal: controller.signal,
          onProgress: (percent) => {
            setProgress(
              Math.round(((index + percent / 100) / total) * 100),
            );
          },
        });

        completed.push(result);
        setResults([...completed]);
        addHistory({
          id: result.id,
          filename: result.filename,
          from: result.from,
          to: result.to,
          size: result.size,
          at: new Date().toISOString(),
          downloadUrl: result.downloadUrl,
          expiresAt: result.expiresAt,
        });
      }

      setProgress(100);
      toast.success(
        completed.length === 1
          ? `${completed[0]?.filename ?? "File"} is ready`
          : `${completed.length} files converted`,
      );
    } catch (cause) {
      if (cause instanceof ApiError && cause.code === "aborted") {
        toast.message("Conversion cancelled");
      } else {
        const message =
          cause instanceof Error ? cause.message : "Conversion failed.";
        setConversionError({
          message,
          suggestions: cause instanceof ApiError ? cause.suggestions : [],
        });
        toast.error(message);
      }
    } finally {
      setBusy(false);
      setCurrentFile(null);
      abortRef.current = null;
    }
  }, [addHistory, canConvert, files, sourceOverride, target]);

  const cancel = useCallback(() => {
    abortRef.current?.abort();
  }, []);

  return (
    <section id="convert" className="scroll-mt-24">
      <div className="mb-5 flex flex-wrap items-end justify-between gap-3">
        <div>
          <div className="flex items-center gap-2">
            <h2 className="text-xl font-semibold tracking-tight sm:text-2xl">
              Convert a file
            </h2>
            <Badge variant="brand">
              <Sparkles className="size-3" />
              {status === "online" && info
                ? `${info.conversionCount.toLocaleString()} routes`
                : "registry"}
            </Badge>
          </div>
          <p className="mt-1.5 max-w-xl text-sm text-muted-foreground">
            Drag in up to {MAX_FILES} files at once. Morph detects the source
            format, runs the matching converter, and hands you a download.
          </p>
        </div>
        <Badge variant="outline" className="hidden sm:inline-flex">
          <Lock className="size-3" />
          processed on your machine
        </Badge>
      </div>

      <Card
        id="converter"
        className={cn(
          "overflow-hidden transition-all duration-300",
          dragging && "border-brand/50 ring-2 ring-brand/15",
        )}
        onDragEnter={handleDragEnter}
        onDragOver={handleDragOver}
        onDragLeave={handleDragLeave}
        onDrop={handleDrop}
      >
        {status === "offline" ? (
          <div className="flex flex-wrap items-center gap-3 border-b border-warning/20 bg-warning/5 px-5 py-3">
            <span className="flex size-8 items-center justify-center rounded-lg bg-warning/10 text-warning">
              <AlertTriangle className="size-4" />
            </span>
            <div className="min-w-0 flex-1">
              <p className="text-xs font-medium">The local API is offline</p>
              <p className="truncate text-[11px] text-muted-foreground">
                {apiError ??
                  "Start it with `go run ./cmd/morph-api` to enable conversions."}
              </p>
            </div>
            <Button
              variant="secondary"
              size="sm"
              onClick={() => void refresh()}
            >
              <RefreshCw className="size-3.5" />
              Retry
            </Button>
          </div>
        ) : null}

        <div className="grid lg:grid-cols-[1fr_21rem]">
          <div className="p-4 sm:p-6">
            {files.length === 0 ? (
              <Dropzone
                dragging={dragging}
                maxUpload={maxUpload}
                onBrowse={() => inputRef.current?.click()}
              />
            ) : (
              <FileQueue
                files={files}
                busy={busy}
                currentFile={currentFile}
                onAdd={() => inputRef.current?.click()}
                onClear={clearFiles}
                onRemove={removeFile}
              />
            )}

            <input
              ref={inputRef}
              type="file"
              multiple
              className="sr-only"
              onChange={handleInput}
              aria-label="Choose files to convert"
            />

            <div className="mt-5 grid gap-3 sm:grid-cols-2">
              <Field label="Convert to">
                <FormatPicker
                  groups={targetGroups}
                  value={target}
                  onValueChange={setTarget}
                  disabled={status !== "online" || targetGroups.length === 0}
                  placeholder={
                    targetGroups.length === 0
                      ? "No formats available"
                      : "Choose a target format"
                  }
                  ariaLabel="Target format"
                />
                {!targetSupported ? (
                  <p className="mt-1.5 flex items-center gap-1.5 text-[11px] text-warning">
                    <AlertTriangle className="size-3" />
                    {target.toUpperCase()} is not available for this source.
                  </p>
                ) : null}
              </Field>

              <Field label="Source format">
                <FormatPicker
                  groups={sourceGroups}
                  value={sourceOverride}
                  onValueChange={setSourceOverride}
                  allowAuto
                  disabled={status !== "online" || sourceGroups.length === 0}
                  ariaLabel="Source format"
                />
                <p className="mt-1.5 text-[11px] text-muted-foreground">
                  {sourceExtensions.length > 0 && !sourceOverride
                    ? `Detected ${sourceExtensions.map((ext) => ext.toUpperCase()).join(", ")} from the selection.`
                    : "Leave on auto unless the extension is misleading."}
                </p>
              </Field>
            </div>

            {conversionError ? (
              <div className="mt-4 rounded-2xl border border-danger/25 bg-danger/5 p-3.5">
                <div className="flex items-start gap-2.5">
                  <AlertTriangle className="mt-0.5 size-4 shrink-0 text-danger" />
                  <div className="min-w-0">
                    <p className="text-xs font-medium text-foreground">
                      {conversionError.message}
                    </p>
                    {conversionError.suggestions.length > 0 ? (
                      <div className="mt-2 flex flex-wrap gap-1.5">
                        <span className="text-[11px] text-muted-foreground">
                          Try:
                        </span>
                        {conversionError.suggestions.map((suggestion) => (
                          <button
                            key={suggestion}
                            type="button"
                            onClick={() => handleSuggestion(suggestion)}
                            className="rounded-md border border-border bg-surface px-1.5 py-0.5 font-mono text-[10px] text-muted-foreground transition hover:border-brand/30 hover:text-brand"
                          >
                            {suggestion}
                          </button>
                        ))}
                      </div>
                    ) : null}
                  </div>
                </div>
              </div>
            ) : null}
          </div>

          <aside className="flex flex-col justify-between gap-5 border-t border-border bg-surface-muted/25 p-4 sm:p-6 lg:border-l lg:border-t-0">
            <div>
              <p className="text-[10px] font-semibold uppercase tracking-[0.16em] text-muted-foreground">
                Conversion summary
              </p>

              <div className="mt-4 space-y-3">
                <SummaryRow
                  icon={<Files className="size-3.5" />}
                  label="Files"
                  value={
                    files.length === 0
                      ? "None selected"
                      : `${files.length} ${pluralize(files.length, "file")}`
                  }
                />
                <SummaryRow
                  icon={<Upload className="size-3.5" />}
                  label="Total size"
                  value={formatBytes(totalSize)}
                />
                <SummaryRow
                  icon={<Zap className="size-3.5" />}
                  label="Source"
                  value={
                    sourceOverride
                      ? formatName(sourceOverride)
                      : sourceExtensions.length === 1
                        ? formatName(sourceExtensions[0] ?? "")
                        : "Auto-detect"
                  }
                />
                <SummaryRow
                  icon={<ArrowRight className="size-3.5" />}
                  label="Target"
                  value={
                    targetOption
                      ? `${targetOption.label}`
                      : target
                        ? formatName(target)
                        : "Not selected"
                  }
                />
              </div>

              {busy ? (
                <div className="mt-5 space-y-2">
                  <div className="flex items-center justify-between gap-2 text-[11px]">
                    <span className="flex min-w-0 items-center gap-1.5 text-muted-foreground">
                      <Loader2 className="size-3 animate-spin text-brand" />
                      <span className="truncate">
                        {currentFile
                          ? `Converting ${currentFile}`
                          : "Finishing up"}
                      </span>
                    </span>
                    <span className="font-mono text-foreground">{progress}%</span>
                  </div>
                  <div className="h-1.5 w-full overflow-hidden rounded-full bg-surface-muted">
                    <div
                      className="h-full rounded-full bg-gradient-to-r from-brand to-accent transition-[width] duration-300"
                      style={{ width: `${Math.max(progress, 4)}%` }}
                    />
                  </div>
                  <Button
                    variant="ghost"
                    size="sm"
                    className="w-full"
                    onClick={cancel}
                  >
                    Cancel
                  </Button>
                </div>
              ) : null}
            </div>

            <div className="space-y-3">
              <Button
                variant="brand"
                size="lg"
                className="w-full"
                disabled={!canConvert}
                onClick={() => void handleConvert()}
              >
                {busy ? (
                  <Loader2 className="size-4 animate-spin" />
                ) : (
                  <Zap className="size-4" />
                )}
                {busy
                  ? "Converting…"
                  : files.length > 1
                    ? `Convert ${files.length} files`
                    : "Convert file"}
                {!busy ? <ArrowRight className="size-4" /> : null}
              </Button>
              <p className="flex items-center gap-1.5 text-[10px] leading-relaxed text-muted-foreground">
                <ShieldCheck className="size-3 shrink-0 text-success" />
                Files are sent only to your local API and converted artifacts
                expire after{" "}
                {info ? Math.round(info.artifactTtlSeconds / 60) : 30} minutes.
              </p>
            </div>
          </aside>
        </div>
      </Card>

      <ConversionResults results={results} onClear={() => setResults([])} />
    </section>
  );
}

function Dropzone({
  dragging,
  maxUpload,
  onBrowse,
}: {
  dragging: boolean;
  maxUpload: number;
  onBrowse: () => void;
}) {
  function onKeyDown(event: KeyboardEvent<HTMLDivElement>) {
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      onBrowse();
    }
  }

  return (
    <div
      role="button"
      tabIndex={0}
      onClick={onBrowse}
      onKeyDown={onKeyDown}
      className={cn(
        "group relative flex min-h-[15.5rem] cursor-pointer flex-col items-center justify-center overflow-hidden rounded-2xl border border-dashed p-6 text-center outline-none transition-all duration-300 sm:p-8",
        dragging
          ? "border-brand bg-brand/[0.06] ring-4 ring-brand/10"
          : "border-border bg-surface-muted/25 hover:border-brand/40 hover:bg-surface-muted/50 focus-visible:border-brand/50 focus-visible:ring-2 focus-visible:ring-brand/20",
      )}
    >
      <div
        aria-hidden
        className="absolute inset-0 bg-[radial-gradient(circle_at_50%_0%,var(--glow-a),transparent_65%)] opacity-0 transition-opacity duration-300 group-hover:opacity-100"
      />
      <div className="relative">
        <div
          className={cn(
            "mx-auto flex size-14 items-center justify-center rounded-2xl border border-white/10 bg-gradient-to-br from-brand/25 via-brand/10 to-accent/10 text-brand shadow-sm transition-transform duration-300",
            dragging && "scale-110",
          )}
        >
          <Upload className="size-6" strokeWidth={1.7} />
        </div>
        <p className="mt-4 text-base font-medium">
          {dragging ? (
            "Drop to add files"
          ) : (
            <>
              Drag files here, or{" "}
              <span className="text-brand underline decoration-brand/30 underline-offset-4">
                browse
              </span>
            </>
          )}
        </p>
        <p className="mx-auto mt-1.5 max-w-sm text-[11px] leading-relaxed text-muted-foreground">
          Documents, images, data, archives, audio and video · up to{" "}
          {formatBytes(maxUpload)} per file
        </p>
        <div className="mt-4 flex flex-wrap justify-center gap-1.5">
          {["pdf", "docx", "png", "json", "zip", "mp4"].map((ext) => (
            <span
              key={ext}
              className="rounded-md border border-border bg-surface/70 px-1.5 py-0.5 font-mono text-[9px] font-semibold uppercase tracking-wide text-muted-foreground"
            >
              {ext}
            </span>
          ))}
        </div>
      </div>
    </div>
  );
}

function FileQueue({
  files,
  busy,
  currentFile,
  onAdd,
  onClear,
  onRemove,
}: {
  files: File[];
  busy: boolean;
  currentFile: string | null;
  onAdd: () => void;
  onClear: () => void;
  onRemove: (index: number) => void;
}) {
  return (
    <div className="overflow-hidden rounded-2xl border border-border bg-surface-muted/20">
      <div className="flex items-center justify-between gap-2 border-b border-border px-4 py-2.5">
        <span className="text-[11px] font-medium text-muted-foreground">
          {files.length} {pluralize(files.length, "file")} selected
        </span>
        <div className="flex items-center gap-1">
          <Button variant="ghost" size="sm" onClick={onAdd} disabled={busy}>
            <Plus className="size-3.5" />
            Add
          </Button>
          <Button variant="ghost" size="sm" onClick={onClear} disabled={busy}>
            <X className="size-3.5" />
            Clear
          </Button>
        </div>
      </div>
      <ul className="max-h-64 overflow-y-auto p-2">
        {files.map((file, index) => {
          const ext = extensionOf(file.name) || "bin";
          const isCurrent = busy && currentFile === file.name;
          return (
            <li
              key={`${file.name}:${file.size}:${file.lastModified}`}
              className="flex items-center gap-3 rounded-xl px-2 py-2 transition hover:bg-surface-muted/60"
            >
              <FormatGlyph
                ext={ext}
                category={formatCategory(ext)}
                size="sm"
              />
              <div className="min-w-0 flex-1">
                <p className="truncate text-sm font-medium">{file.name}</p>
                <p className="text-[10px] text-muted-foreground">
                  {ext.toUpperCase()} · {formatBytes(file.size)} ·{" "}
                  {fileBaseName(file.name)}
                </p>
              </div>
              {isCurrent ? (
                <Loader2 className="size-4 animate-spin text-brand" />
              ) : (
                <button
                  type="button"
                  onClick={() => onRemove(index)}
                  disabled={busy}
                  className="flex size-7 items-center justify-center rounded-lg text-muted-foreground transition hover:bg-danger/10 hover:text-danger disabled:opacity-40"
                  aria-label={`Remove ${file.name}`}
                >
                  <X className="size-3.5" />
                </button>
              )}
            </li>
          );
        })}
      </ul>
    </div>
  );
}

function Field({
  label,
  children,
}: {
  label: string;
  children: React.ReactNode;
}) {
  return (
    <div>
      <label className="mb-1.5 block text-[11px] font-medium text-muted-foreground">
        {label}
      </label>
      {children}
    </div>
  );
}

function SummaryRow({
  icon,
  label,
  value,
}: {
  icon: React.ReactNode;
  label: string;
  value: string;
}) {
  return (
    <div className="flex items-center justify-between gap-3 text-xs">
      <span className="flex items-center gap-1.5 text-muted-foreground">
        {icon}
        {label}
      </span>
      <span className="truncate text-right font-medium">{value}</span>
    </div>
  );
}
