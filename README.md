# morph

[![CI](https://github.com/AliFnieer/morph/actions/workflows/ci.yml/badge.svg)](https://github.com/AliFnieer/morph/actions/workflows/ci.yml)
[![Release](https://github.com/AliFnieer/morph/actions/workflows/release.yml/badge.svg)](https://github.com/AliFnieer/morph/actions/workflows/release.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/AliFnieer/morph)](https://goreportcard.com/report/github.com/AliFnieer/morph)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

## Features
- Offline only, privacy-focused CLI
- Flags-based: `morph --in file --to format [--out file] [--from format]`
- Many formats: images, text/data (json/yaml/toml/csv/ndjson/ini), html/md, pdf, office (docx/xlsx/pptx/odt/ods/odp), epub, rtf, svg, archives (zip/tar/tar.gz/tar.xz/tar.bz2)
- Registry-based design for easy extension
- Optional Gin JSON API and Next.js web UI

## Install
```bash
# Build
go build -o morph ./cmd/morph

# Install
go install ./cmd/morph
```

## Usage
```bash
morph --in notes.md --to docx
morph --in image.png --to jpg
morph doctor
morph --list
morph --list-json
morph completion bash > /etc/bash_completion.d/morph
```

## Web UI
A Next.js interface lives in [`web/`](web/README.md). It uses the local Gin API
for conversion and keeps conversion history in the browser.

```bash
# Terminal 1: start the API
go run ./cmd/morph-api

# Terminal 2: start the UI
cd web
bun install
bun run dev
```

Open <http://localhost:3000>. The UI proxies `/api/v1/*` to
`http://localhost:8080`; override it with `MORPH_API_ORIGIN`.

### API
The optional HTTP API exposes the same registry as the CLI:

```bash
go run ./cmd/morph-api
curl http://localhost:8080/api/v1/info
curl -X POST http://localhost:8080/api/v1/convert \
  -F file=@data.csv -F to=json
```

Endpoints: `GET /api/v1/health`, `GET /api/v1/info`,
`GET /api/v1/conversions`, `GET /api/v1/formats`,
`POST /api/v1/convert`, and `GET /api/v1/download/:id`.

API environment variables: `MORPH_API_ADDR` (default `:8080`),
`MORPH_API_MAX_UPLOAD_MB` (default `100`),
`MORPH_API_ARTIFACT_TTL_MIN` (default `30`), `MORPH_API_TEMP_DIR`, and
`MORPH_API_ORIGINS` (default `http://localhost:3000,http://127.0.0.1:3000`).

## Notes
- Offline only, privacy-focused
- Flags-based CLI
- Supports many formats across documents, images, data, archives, office, ebooks

## New Features
- Batch/glob support: `morph --in "*.png" --to jpg`
- Directory processing: `morph --in ./folder/ --to pdf --recursive`
- Stdin/stdout: `cat file.json | morph --in - --to yaml --out -`
- `morph doctor`, `morph version`, `morph completion`
- Verbose/quiet/force flags
- PDF text extraction
- Office writing (txt/md -> docx, csv/txt -> xlsx)
- Fuzzy suggestions for unknown conversions
- Man page in `man/`
