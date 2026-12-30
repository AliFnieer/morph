import type {
  ApiErrorBody,
  Conversion,
  ConversionResult,
  FormatInfo,
  MorphInfo,
} from "./types";

const API_BASE = "/api/v1";

export class ApiError extends Error {
  readonly status: number;
  readonly code?: string;
  readonly suggestions: string[];

  constructor(
    message: string,
    status: number,
    code?: string,
    suggestions?: string[],
  ) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.suggestions = suggestions ?? [];
  }
}

type ConversionsResponse = {
  count: number;
  conversions: Conversion[];
};

type FormatsResponse = {
  count: number;
  formats: FormatInfo[];
};

async function getJSON<T>(path: string): Promise<T> {
  let response: Response;
  try {
    response = await fetch(`${API_BASE}${path}`, {
      headers: { Accept: "application/json" },
      cache: "no-store",
    });
  } catch {
    throw new ApiError(
      "Could not reach the morph API. Make sure it is running.",
      0,
      "network_error",
    );
  }

  if (!response.ok) {
    throw await toApiError(response);
  }

  return (await response.json()) as T;
}

async function toApiError(response: Response): Promise<ApiError> {
  let body: ApiErrorBody | undefined;
  try {
    body = (await response.json()) as ApiErrorBody;
  } catch {
    body = undefined;
  }
  const message =
    body?.error?.message ?? defaultMessage(response.status);
  return new ApiError(
    message,
    response.status,
    body?.error?.code,
    body?.error?.suggestions,
  );
}

function defaultMessage(status: number): string {
  switch (status) {
    case 413:
      return "This file is larger than the API upload limit.";
    case 422:
      return "This conversion is not supported.";
    case 404:
      return "The requested resource was not found.";
    default:
      return `The morph API returned an error (${status}).`;
  }
}

export type ConvertOptions = {
  from?: string;
  signal?: AbortSignal;
  onProgress?: (percent: number) => void;
};

export function convert(
  file: File,
  to: string,
  options: ConvertOptions = {},
): Promise<ConversionResult> {
  return new Promise((resolve, reject) => {
    const request = new XMLHttpRequest();
    request.open("POST", `${API_BASE}/convert`);
    request.responseType = "json";
    request.setRequestHeader("Accept", "application/json");

    request.upload.onprogress = (event) => {
      if (event.lengthComputable && event.total > 0) {
        options.onProgress?.(Math.round((event.loaded / event.total) * 90));
      }
    };
    request.upload.onload = () => options.onProgress?.(92);

    request.onload = () => {
      const body = request.response as
        | ConversionResult
        | ApiErrorBody
        | null;
      if (request.status >= 200 && request.status < 300) {
        options.onProgress?.(100);
        resolve(body as ConversionResult);
        return;
      }
      const errorBody = body as ApiErrorBody | null;
      reject(
        new ApiError(
          errorBody?.error?.message ?? defaultMessage(request.status),
          request.status,
          errorBody?.error?.code,
          errorBody?.error?.suggestions,
        ),
      );
    };

    request.onerror = () => {
      reject(
        new ApiError(
          "Could not reach the morph API. Make sure it is running.",
          0,
          "network_error",
        ),
      );
    };

    request.onabort = () => {
      reject(new ApiError("Conversion cancelled.", 0, "aborted"));
    };

    if (options.signal) {
      if (options.signal.aborted) {
        request.abort();
        return;
      }
      options.signal.addEventListener("abort", () => request.abort(), {
        once: true,
      });
    }

    const form = new FormData();
    form.append("file", file, file.name);
    form.append("to", to);
    if (options.from) form.append("from", options.from);

    request.send(form);
  });
}

export const api = {
  info: () => getJSON<MorphInfo>("/info"),
  conversions: () => getJSON<ConversionsResponse>("/conversions"),
  formats: () => getJSON<FormatsResponse>("/formats"),
  convert,
};
