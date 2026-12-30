export type CategorySummary = {
  name: string;
  count: number;
};

export type MorphInfo = {
  name: string;
  version: string;
  mode: "offline" | string;
  conversionCount: number;
  formatCount: number;
  categoryCount: number;
  categories: CategorySummary[];
  maxUploadBytes: number;
  artifactTtlSeconds: number;
  uptimeSeconds: number;
};

export type Conversion = {
  from: string;
  to: string;
  via: string;
  category: string;
};

export type FormatInfo = {
  ext: string;
  sources: string[];
  targets: string[];
  categories: string[];
};

export type ConversionResult = {
  id: string;
  filename: string;
  contentType: string;
  size: number;
  from: string;
  to: string;
  converter: string;
  durationMs: number;
  downloadUrl: string;
  expiresAt: string;
};

export type ApiErrorBody = {
  error?: {
    code?: string;
    message?: string;
    suggestions?: string[];
  };
};

export type HistoryEntry = {
  id: string;
  filename: string;
  from: string;
  to: string;
  size: number;
  at: string;
  downloadUrl: string;
  expiresAt: string;
};

export type ConversionRequest = {
  from?: string;
  to: string;
};
