"use client";

import * as Popover from "@radix-ui/react-popover";
import { Command } from "cmdk";
import { Check, ChevronDown, Search } from "lucide-react";
import { useState } from "react";
import { FormatGlyph } from "@/components/format-glyph";
import { formatCategory, type FormatGroup } from "@/lib/format";
import { cn } from "@/lib/utils";

export function FormatPicker({
  groups,
  value,
  onValueChange,
  placeholder = "Choose a format",
  disabled = false,
  ariaLabel = "Choose a format",
  allowAuto = false,
  className,
}: {
  groups: FormatGroup[];
  value: string;
  onValueChange: (value: string) => void;
  placeholder?: string;
  disabled?: boolean;
  ariaLabel?: string;
  allowAuto?: boolean;
  className?: string;
}) {
  const [open, setOpen] = useState(false);
  const selected = groups
    .flatMap((group) => group.options)
    .find((option) => option.value === value);
  const isAuto = allowAuto && value === "";

  return (
    <Popover.Root open={open} onOpenChange={setOpen}>
      <Popover.Trigger asChild disabled={disabled}>
        <button
          type="button"
          aria-label={ariaLabel}
          className={cn(
            "flex h-11 w-full items-center gap-3 rounded-xl border border-border bg-surface px-3 text-left text-sm shadow-sm outline-none transition",
            "hover:border-brand/40 hover:bg-surface-muted/60 focus-visible:border-brand/50 focus-visible:ring-2 focus-visible:ring-brand/20",
            "disabled:cursor-not-allowed disabled:opacity-50",
            className,
          )}
        >
          {isAuto ? (
            <>
              <span className="flex size-8 shrink-0 items-center justify-center rounded-lg border border-white/10 bg-gradient-to-br from-emerald-500/20 to-emerald-500/5 text-emerald-500 dark:text-emerald-300">
                <Search className="size-4" strokeWidth={1.9} />
              </span>
              <span className="min-w-0 flex-1">
                <span className="block truncate font-medium">Auto-detect</span>
                <span className="block truncate text-[11px] text-muted-foreground">
                  Detect from the file extension or magic bytes
                </span>
              </span>
            </>
          ) : selected ? (
            <>
              <FormatGlyph ext={selected.ext} size="sm" />
              <span className="min-w-0 flex-1">
                <span className="block truncate font-medium">
                  {selected.label}
                </span>
                <span className="block font-mono text-[11px] uppercase tracking-wide text-muted-foreground">
                  {selected.ext}
                </span>
              </span>
            </>
          ) : (
            <>
              <span className="flex size-8 shrink-0 items-center justify-center rounded-lg border border-dashed border-border text-muted-foreground">
                <Search className="size-4" />
              </span>
              <span className="flex-1 text-muted-foreground">{placeholder}</span>
            </>
          )}
          <ChevronDown
            className={cn(
              "size-4 shrink-0 text-muted-foreground transition-transform",
              open && "rotate-180",
            )}
          />
        </button>
      </Popover.Trigger>

      <Popover.Portal>
        <Popover.Content
          sideOffset={8}
          align="start"
          collisionPadding={12}
          className="z-50 w-[var(--radix-popover-trigger-width)] min-w-[17rem] overflow-hidden rounded-2xl border border-border bg-surface-raised shadow-2xl outline-none"
        >
          <Command
            loop
            className="flex max-h-[22rem] w-full flex-col overflow-hidden"
          >
            <div className="flex items-center gap-2 border-b border-border px-3 py-2.5">
              <Search className="size-4 text-muted-foreground" />
              <Command.Input
                autoFocus
                placeholder="Search formats..."
                className="h-7 w-full bg-transparent text-sm outline-none placeholder:text-muted-foreground/70"
              />
            </div>
            <Command.List className="flex-1 overflow-y-auto p-1.5">
              <Command.Empty className="px-3 py-8 text-center text-sm text-muted-foreground">
                No format matches that search.
              </Command.Empty>

              {allowAuto ? (
                <Command.Item
                  value="auto detect source format"
                  onSelect={() => {
                    onValueChange("");
                    setOpen(false);
                  }}
                  className="flex cursor-pointer items-center gap-3 rounded-xl px-2.5 py-2 text-sm outline-none data-[selected=true]:bg-surface-muted"
                >
                  <span className="flex size-8 shrink-0 items-center justify-center rounded-lg border border-white/10 bg-gradient-to-br from-emerald-500/20 to-emerald-500/5 text-emerald-500 dark:text-emerald-300">
                    <Search className="size-4" />
                  </span>
                  <span className="flex-1">
                    <span className="block font-medium">Auto-detect</span>
                    <span className="block text-[11px] text-muted-foreground">
                      Let morph inspect the file
                    </span>
                  </span>
                  {value === "" ? <Check className="size-4 text-brand" /> : null}
                </Command.Item>
              ) : null}

              {groups.map((group) => (
                <Command.Group
                  key={group.name}
                  heading={group.name}
                  className="[&_[cmdk-group-heading]]:px-2.5 [&_[cmdk-group-heading]]:pb-1 [&_[cmdk-group-heading]]:pt-3 [&_[cmdk-group-heading]]:text-[10px] [&_[cmdk-group-heading]]:font-semibold [&_[cmdk-group-heading]]:uppercase [&_[cmdk-group-heading]]:tracking-[0.14em] [&_[cmdk-group-heading]]:text-muted-foreground/70"
                >
                  {group.options.map((option) => (
                    <Command.Item
                      key={option.value}
                      value={`${option.ext} ${option.label} ${formatCategory(option.ext)}`}
                      onSelect={() => {
                        onValueChange(option.value);
                        setOpen(false);
                      }}
                      className="flex cursor-pointer items-center gap-3 rounded-xl px-2.5 py-2 text-sm outline-none data-[selected=true]:bg-surface-muted"
                    >
                      <FormatGlyph
                        ext={option.ext}
                        category={option.category}
                        size="sm"
                      />
                      <span className="min-w-0 flex-1">
                        <span className="block truncate font-medium">
                          {option.label}
                        </span>
                        <span className="block font-mono text-[11px] uppercase tracking-wide text-muted-foreground">
                          {option.ext}
                        </span>
                      </span>
                      {value === option.value ? (
                        <Check className="size-4 text-brand" />
                      ) : null}
                    </Command.Item>
                  ))}
                </Command.Group>
              ))}
            </Command.List>
          </Command>
        </Popover.Content>
      </Popover.Portal>
    </Popover.Root>
  );
}
