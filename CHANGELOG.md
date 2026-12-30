# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Fixed

- Read text from ordinary PDFs, which are compressed, instead of writing an
  empty file. Lines, word spacing, and Arabic text are kept, and PDFs that are
  scanned or protected with a password now report an error.
- Prefer the most specific converter, so `csv` to `json` no longer copies the
  file unchanged.
- Report an error when a list is converted to `ini` instead of copying the JSON.
- Read the audio data of `wav` files that contain metadata.
- Detect `.tar.gz`, `.tar.xz`, and `.tar.bz2` files by their full extension.

### Removed

- Conversions that always failed or only copied the file under a new name:
  video, most audio, `heic`, `avif`, and raw files, writing `bz2` archives,
  `xml`, and text pairs such as `md` to `json`.

## [0.1.2] - 2026-12-30

### Fixed

- Write valid PDFs from every supported source (text, Markdown, HTML, EPUB,
  RTF, ODF, and Office files), split over as many pages as needed.
- Render Markdown when converting to HTML instead of copying the source.
- Use the source format for piped input (`--in -`), and detect it for JSON and
  known binary formats when `--from` is omitted.
- Read Office, ODF, and EPUB documents completely instead of cutting long ones
  off, keep paragraphs and table cells apart, and decode entities such as
  `&amp;`. Unreadable documents now report an error.
- Keep spreadsheet columns aligned when cells are empty, and quote CSV values
  from `xlsx` files where needed.
- Keep JSON integers as integers when converting to TOML and other formats.

## [0.1.1] - 2026-11-04

### Added

- Unit tests for the registry, format detection, and text/data converters.
- Dependabot configuration for Go modules and GitHub Actions.
- Issue and pull request templates.

### Changed

- Bump GitHub Actions: `checkout` to v7, `setup-go` to v7, and
  `goreleaser-action` to v7.

### Fixed

- Resolve `golangci-lint` findings and run the linter in CI.
- Run the 13 integration tests in `tests/more_test2.go` that were previously
  skipped because the file was not named `*_test.go`.
- Report the actual version in `morph doctor` instead of a hardcoded value.

## [0.1.0] - 2026-11-04

### Added

- Offline, privacy-focused file conversion CLI with a registry-based design.
- Converters for images, text/data (json, yaml, toml, csv, ndjson), html/markdown,
  pdf, office (docx, xlsx, pptx, odt, ods, odp), epub, rtf, svg, and archives
  (zip, tar, gz, tar.xz, tar.bz2).
- Batch/glob and recursive directory processing.
- Stdin/stdout support for piping data.
- `doctor`, `version`, `completion`, `--list`, and `--list-json` commands.
- Verbose/quiet/force flags, PDF text extraction, and fuzzy conversion suggestions.
- CI workflow, GoReleaser release configuration, and integration test suite.

[Unreleased]: https://github.com/AliFnieer/morph/compare/v0.1.2...HEAD
[0.1.2]: https://github.com/AliFnieer/morph/releases/tag/v0.1.2
[0.1.1]: https://github.com/AliFnieer/morph/releases/tag/v0.1.1
[0.1.0]: https://github.com/AliFnieer/morph/releases/tag/v0.1.0
