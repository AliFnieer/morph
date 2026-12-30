"use client";

import * as Tooltip from "@radix-ui/react-tooltip";
import { Toaster } from "sonner";
import { MorphProvider } from "./morph-provider";
import { ThemeProvider, useTheme } from "./theme-provider";

function ThemedToaster() {
  const { theme } = useTheme();
  return (
    <Toaster
      theme={theme}
      position="bottom-right"
      richColors
      closeButton
      toastOptions={{
        style: {
          borderRadius: "14px",
          border: "1px solid var(--border)",
          background: "var(--surface-raised)",
          color: "var(--foreground)",
        },
      }}
    />
  );
}

export function AppProviders({ children }: { children: React.ReactNode }) {
  return (
    <ThemeProvider>
      <Tooltip.Provider delayDuration={250} skipDelayDuration={120}>
        <MorphProvider>
          {children}
          <ThemedToaster />
        </MorphProvider>
      </Tooltip.Provider>
    </ThemeProvider>
  );
}
