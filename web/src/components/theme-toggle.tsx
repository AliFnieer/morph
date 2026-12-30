"use client";

import { Moon, Sun } from "lucide-react";
import { cn } from "@/lib/utils";
import { useTheme } from "./theme-provider";
import { Tooltip } from "./ui/tooltip";

export function ThemeToggle({ className }: { className?: string }) {
  const { theme, toggle, mounted } = useTheme();
  const isDark = theme === "dark";

  return (
    <Tooltip label={isDark ? "Switch to light mode" : "Switch to dark mode"}>
      <button
        type="button"
        onClick={toggle}
        aria-label="Toggle color theme"
        className={cn(
          "relative flex size-10 items-center justify-center overflow-hidden rounded-xl border border-border bg-surface/70 text-muted-foreground shadow-sm transition hover:border-brand/30 hover:text-foreground",
          className,
        )}
      >
        <Sun
          className={cn(
            "absolute size-[18px] transition-all duration-300",
            mounted && !isDark
              ? "translate-y-0 rotate-0 opacity-100"
              : "translate-y-5 rotate-90 opacity-0",
          )}
        />
        <Moon
          className={cn(
            "absolute size-[18px] transition-all duration-300",
            mounted && isDark
              ? "translate-y-0 rotate-0 opacity-100"
              : "-translate-y-5 -rotate-90 opacity-0",
          )}
        />
      </button>
    </Tooltip>
  );
}
