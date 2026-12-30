"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { api, ApiError } from "@/lib/api";
import type {
  Conversion,
  ConversionRequest,
  FormatInfo,
  HistoryEntry,
  MorphInfo,
} from "@/lib/types";

type MorphStatus = "loading" | "online" | "offline";

type Prefill = ConversionRequest & { nonce: number };

type MorphContextValue = {
  info: MorphInfo | null;
  conversions: Conversion[];
  formats: FormatInfo[];
  status: MorphStatus;
  error: string | null;
  refresh: () => Promise<void>;
  history: HistoryEntry[];
  addHistory: (entry: HistoryEntry) => void;
  removeHistory: (id: string) => void;
  clearHistory: () => void;
  prefill: Prefill | null;
  requestConversion: (request: ConversionRequest) => void;
  consumePrefill: () => void;
};

const HISTORY_KEY = "morph-history-v1";
const HISTORY_LIMIT = 20;

const MorphContext = createContext<MorphContextValue | null>(null);

export function MorphProvider({ children }: { children: ReactNode }) {
  const [info, setInfo] = useState<MorphInfo | null>(null);
  const [conversions, setConversions] = useState<Conversion[]>([]);
  const [formats, setFormats] = useState<FormatInfo[]>([]);
  const [status, setStatus] = useState<MorphStatus>("loading");
  const [error, setError] = useState<string | null>(null);
  const [history, setHistory] = useState<HistoryEntry[]>([]);
  const [prefill, setPrefill] = useState<Prefill | null>(null);
  const mounted = useRef(true);

  const refresh = useCallback(async () => {
    setStatus("loading");
    setError(null);
    try {
      const [infoResponse, conversionsResponse, formatsResponse] =
        await Promise.all([api.info(), api.conversions(), api.formats()]);
      if (!mounted.current) return;
      setInfo(infoResponse);
      setConversions(conversionsResponse.conversions);
      setFormats(formatsResponse.formats);
      setStatus("online");
    } catch (cause) {
      if (!mounted.current) return;
      setStatus("offline");
      setError(
        cause instanceof ApiError
          ? cause.message
          : "Could not connect to the morph API.",
      );
    }
  }, []);

  useEffect(() => {
    mounted.current = true;
    void refresh();
    return () => {
      mounted.current = false;
    };
  }, [refresh]);

  useEffect(() => {
    try {
      const raw = window.localStorage.getItem(HISTORY_KEY);
      if (!raw) return;
      const parsed: unknown = JSON.parse(raw);
      if (!Array.isArray(parsed)) return;
      const entries = parsed.filter(isHistoryEntry).slice(0, HISTORY_LIMIT);
      setHistory(entries);
    } catch {
      // Ignore malformed or unavailable storage.
    }
  }, []);

  const persistHistory = useCallback((entries: HistoryEntry[]) => {
    setHistory(entries);
    try {
      window.localStorage.setItem(HISTORY_KEY, JSON.stringify(entries));
    } catch {
      // Ignore quota errors; in-memory history still works for this session.
    }
  }, []);

  const addHistory = useCallback(
    (entry: HistoryEntry) => {
      setHistory((previous) => {
        const next = [
          entry,
          ...previous.filter((item) => item.id !== entry.id),
        ].slice(0, HISTORY_LIMIT);
        try {
          window.localStorage.setItem(HISTORY_KEY, JSON.stringify(next));
        } catch {
          // Ignore quota errors.
        }
        return next;
      });
    },
    [],
  );

  const removeHistory = useCallback((id: string) => {
    setHistory((previous) => {
      const next = previous.filter((item) => item.id !== id);
      try {
        window.localStorage.setItem(HISTORY_KEY, JSON.stringify(next));
      } catch {
        // Ignore quota errors.
      }
      return next;
    });
  }, []);

  const clearHistory = useCallback(() => {
    persistHistory([]);
  }, [persistHistory]);

  const requestConversion = useCallback((request: ConversionRequest) => {
    setPrefill({ ...request, nonce: Date.now() });
  }, []);

  const consumePrefill = useCallback(() => {
    setPrefill(null);
  }, []);

  const value = useMemo<MorphContextValue>(
    () => ({
      info,
      conversions,
      formats,
      status,
      error,
      refresh,
      history,
      addHistory,
      removeHistory,
      clearHistory,
      prefill,
      requestConversion,
      consumePrefill,
    }),
    [
      addHistory,
      clearHistory,
      consumePrefill,
      conversions,
      error,
      formats,
      history,
      info,
      prefill,
      refresh,
      removeHistory,
      requestConversion,
      status,
    ],
  );

  return <MorphContext.Provider value={value}>{children}</MorphContext.Provider>;
}

function isHistoryEntry(value: unknown): value is HistoryEntry {
  if (!value || typeof value !== "object") return false;
  const entry = value as Record<string, unknown>;
  return (
    typeof entry.id === "string" &&
    typeof entry.filename === "string" &&
    typeof entry.from === "string" &&
    typeof entry.to === "string" &&
    typeof entry.size === "number" &&
    typeof entry.at === "string" &&
    typeof entry.downloadUrl === "string" &&
    typeof entry.expiresAt === "string"
  );
}

export function useMorph(): MorphContextValue {
  const context = useContext(MorphContext);
  if (!context) {
    throw new Error("useMorph must be used within a MorphProvider");
  }
  return context;
}
