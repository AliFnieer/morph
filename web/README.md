# morph web

The web interface for [morph](../README.md): a polished, offline-friendly
conversion console backed by the local Gin API.

## Stack

- [Next.js 16](https://nextjs.org) App Router with React 19 and Turbopack
- TypeScript and Tailwind CSS v4
- [Bun](https://bun.sh) 1.4+ for installs and scripts
- Gin API from the parent Go module

## Run locally

Start the API from the repository root:

```bash
go run ./cmd/morph-api
```

In another terminal, start the UI:

```bash
cd web
bun install
bun run dev
```

Open <http://localhost:3000>. The UI proxies `/api/v1/*` to
`http://localhost:8080` by default.

If the API runs elsewhere, set the proxy target before starting Next:

```bash
MORPH_API_ORIGIN=http://localhost:8090 bun run dev
```

The proxy is a runtime route handler, so `MORPH_API_ORIGIN` does not need to be
set at build time.

## Scripts

| Command | Description |
| --- | --- |
| `bun run dev` | Start the development server |
| `bun run build` | Create a production build |
| `bun run start` | Serve the production build |
| `bun run lint` | Run ESLint |
| `bun run typecheck` | Run TypeScript without emitting |
| `bun run check` | Lint, typecheck, and build |

## API configuration

| Variable | Default | Description |
| --- | --- | --- |
| `MORPH_API_ORIGIN` | `http://localhost:8080` | Upstream Gin API used by the proxy |

The API itself accepts `MORPH_API_ADDR`, `MORPH_API_MAX_UPLOAD_MB`,
`MORPH_API_ARTIFACT_TTL_MIN`, `MORPH_API_TEMP_DIR`, and `MORPH_API_ORIGINS`.
See the root README for details.

## How it works

- `src/app/api/v1/[...path]/route.ts` streams requests and responses to the
  Gin API, including multipart uploads and downloads.
- `src/components/morph-provider.tsx` loads API metadata, conversion history,
  and format lists after mount.
- Conversion history is stored in the browser only. Converted artifacts live on
  the API host until their TTL expires.
- The UI is designed to work without the API for browsing the embedded fallback
  format list, with clear offline and error states.

The app requires a Node.js server runtime for the proxy route; it is not a
static export.
