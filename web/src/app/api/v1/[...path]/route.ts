import type { NextRequest } from "next/server";

export const dynamic = "force-dynamic";
export const runtime = "nodejs";

type RouteContext = {
  params: Promise<{ path: string[] }>;
};

function errorResponse(status: number, code: string, message: string) {
  return Response.json({ error: { code, message } }, { status });
}

async function proxy(request: NextRequest, context: RouteContext) {
  const { path } = await context.params;

  if (path.some((segment) => segment.includes(".."))) {
    return errorResponse(400, "invalid_path", "Invalid API path.");
  }

  const origin = (
    process.env.MORPH_API_ORIGIN ?? "http://localhost:8080"
  ).replace(/\/$/, "");

  const target = new URL(
    `/api/v1/${path.map((segment) => encodeURIComponent(segment)).join("/")}`,
    origin,
  );
  target.search = new URL(request.url).search;

  const headers = new Headers(request.headers);
  headers.delete("host");
  headers.delete("connection");
  headers.delete("content-length");
  headers.set("accept-encoding", "identity");

  const init: RequestInit & { duplex?: "half" } = {
    method: request.method,
    headers,
    redirect: "manual",
    cache: "no-store",
  };

  if (request.method !== "GET" && request.method !== "HEAD") {
    init.body = request.body;
    init.duplex = "half";
  }

  let upstream: Response;
  try {
    upstream = await fetch(target, init);
  } catch {
    return errorResponse(
      502,
      "api_unreachable",
      "Could not reach the morph API. Make sure it is running.",
    );
  }

  const responseHeaders = new Headers(upstream.headers);
  for (const header of [
    "content-encoding",
    "transfer-encoding",
    "connection",
    "keep-alive",
  ]) {
    responseHeaders.delete(header);
  }

  return new Response(upstream.body, {
    status: upstream.status,
    statusText: upstream.statusText,
    headers: responseHeaders,
  });
}

export {
  proxy as GET,
  proxy as POST,
  proxy as PUT,
  proxy as PATCH,
  proxy as DELETE,
  proxy as HEAD,
  proxy as OPTIONS,
};
