import {
  Archive,
  Binary,
  BookOpen,
  Braces,
  File,
  FileText,
  FileType2,
  Image as ImageIcon,
  Music,
  PenTool,
  Video,
  type LucideIcon,
} from "lucide-react";
import type { Conversion, FormatInfo } from "./types";

export const CATEGORY_ORDER = [
  "Text/Markup",
  "Data/Config",
  "Documents",
  "Office (OOXML)",
  "Office (ODF)",
  "Ebooks",
  "Images",
  "Vector",
  "Archives",
  "Audio",
  "Video",
  "Raw/Other",
  "Other",
];

const CATEGORY_ICONS: Record<string, LucideIcon> = {
  "Text/Markup": FileText,
  "Data/Config": Braces,
  Documents: FileText,
  "Office (OOXML)": FileType2,
  "Office (ODF)": FileType2,
  Ebooks: BookOpen,
  Images: ImageIcon,
  Vector: PenTool,
  Archives: Archive,
  Audio: Music,
  Video: Video,
  "Raw/Other": Binary,
  Other: File,
};

const CATEGORY_ACCENTS: Record<string, string> = {
  "Text/Markup": "from-sky-500/20 to-sky-500/5 text-sky-500 dark:text-sky-300",
  "Data/Config":
    "from-amber-500/20 to-amber-500/5 text-amber-500 dark:text-amber-300",
  Documents: "from-rose-500/20 to-rose-500/5 text-rose-500 dark:text-rose-300",
  "Office (OOXML)":
    "from-blue-500/20 to-blue-500/5 text-blue-500 dark:text-blue-300",
  "Office (ODF)":
    "from-cyan-500/20 to-cyan-500/5 text-cyan-500 dark:text-cyan-300",
  Ebooks:
    "from-orange-500/20 to-orange-500/5 text-orange-500 dark:text-orange-300",
  Images:
    "from-fuchsia-500/20 to-pink-500/5 text-fuchsia-500 dark:text-fuchsia-300",
  Vector:
    "from-emerald-500/20 to-emerald-500/5 text-emerald-500 dark:text-emerald-300",
  Archives:
    "from-yellow-500/20 to-yellow-500/5 text-yellow-500 dark:text-yellow-300",
  Audio:
    "from-indigo-500/20 to-indigo-500/5 text-indigo-500 dark:text-indigo-300",
  Video: "from-purple-500/20 to-purple-500/5 text-purple-500 dark:text-purple-300",
  "Raw/Other":
    "from-zinc-500/20 to-zinc-500/5 text-zinc-500 dark:text-zinc-300",
  Other: "from-slate-500/20 to-slate-500/5 text-slate-500 dark:text-slate-300",
};

const FORMAT_CATEGORY: Record<string, string> = {
  txt: "Text/Markup",
  text: "Text/Markup",
  md: "Text/Markup",
  html: "Text/Markup",
  htm: "Text/Markup",
  rtf: "Text/Markup",
  log: "Text/Markup",
  json: "Data/Config",
  yaml: "Data/Config",
  yml: "Data/Config",
  toml: "Data/Config",
  csv: "Data/Config",
  tsv: "Data/Config",
  jsonl: "Data/Config",
  ndjson: "Data/Config",
  xml: "Data/Config",
  ini: "Data/Config",
  env: "Data/Config",
  pdf: "Documents",
  docx: "Office (OOXML)",
  xlsx: "Office (OOXML)",
  pptx: "Office (OOXML)",
  odt: "Office (ODF)",
  ods: "Office (ODF)",
  odp: "Office (ODF)",
  epub: "Ebooks",
  png: "Images",
  jpg: "Images",
  jpeg: "Images",
  gif: "Images",
  bmp: "Images",
  tiff: "Images",
  tif: "Images",
  webp: "Images",
  avif: "Images",
  heic: "Images",
  heif: "Images",
  ico: "Images",
  svg: "Vector",
  zip: "Archives",
  tar: "Archives",
  gz: "Archives",
  tgz: "Archives",
  "tar.gz": "Archives",
  xz: "Archives",
  "tar.xz": "Archives",
  bz2: "Archives",
  tbz2: "Archives",
  "tar.bz2": "Archives",
  wav: "Audio",
  pcm: "Audio",
  mp4: "Video",
  webm: "Video",
  mkv: "Video",
  avi: "Video",
  mov: "Video",
  flv: "Video",
  bin: "Raw/Other",
  dat: "Raw/Other",
  raw: "Raw/Other",
  hex: "Raw/Other",
};

const FORMAT_NAMES: Record<string, string> = {
  txt: "Plain text",
  text: "Plain text",
  md: "Markdown",
  html: "HTML document",
  htm: "HTML document",
  rtf: "Rich text",
  log: "Log file",
  json: "JSON data",
  yaml: "YAML data",
  yml: "YAML data",
  toml: "TOML config",
  csv: "CSV spreadsheet",
  tsv: "TSV spreadsheet",
  jsonl: "JSON Lines",
  ndjson: "NDJSON data",
  xml: "XML document",
  ini: "INI config",
  env: "Environment file",
  pdf: "PDF document",
  docx: "Word document",
  xlsx: "Excel workbook",
  pptx: "PowerPoint deck",
  odt: "OpenDocument text",
  ods: "OpenDocument sheet",
  odp: "OpenDocument slides",
  epub: "EPUB ebook",
  png: "PNG image",
  jpg: "JPEG image",
  jpeg: "JPEG image",
  gif: "GIF image",
  bmp: "Bitmap image",
  tiff: "TIFF image",
  tif: "TIFF image",
  webp: "WebP image",
  avif: "AVIF image",
  heic: "HEIC image",
  heif: "HEIF image",
  ico: "Icon file",
  svg: "SVG vector",
  zip: "ZIP archive",
  tar: "TAR archive",
  gz: "Gzip archive",
  tgz: "TarGz archive",
  "tar.gz": "TarGz archive",
  xz: "XZ archive",
  "tar.xz": "TarXz archive",
  bz2: "Bzip2 archive",
  tbz2: "TarBz2 archive",
  "tar.bz2": "TarBz2 archive",
  wav: "WAV audio",
  pcm: "PCM audio",
  mp4: "MP4 video",
  webm: "WebM video",
  mkv: "Matroska video",
  avi: "AVI video",
  mov: "QuickTime video",
  flv: "Flash video",
  bin: "Binary file",
  dat: "Data file",
  raw: "Raw file",
  hex: "Hex data",
};

export type FormatOption = {
  value: string;
  label: string;
  ext: string;
  category: string;
};

export type FormatGroup = {
  name: string;
  options: FormatOption[];
};

export function formatCategory(ext: string): string {
  return FORMAT_CATEGORY[ext.toLowerCase()] ?? "Other";
}

export function formatName(ext: string): string {
  return FORMAT_NAMES[ext.toLowerCase()] ?? `${ext.toUpperCase()} file`;
}

export function formatIcon(ext: string): LucideIcon {
  return CATEGORY_ICONS[formatCategory(ext)] ?? File;
}

export function categoryIcon(category: string): LucideIcon {
  return CATEGORY_ICONS[category] ?? File;
}

export function categoryAccent(category: string): string {
  return CATEGORY_ACCENTS[category] ?? CATEGORY_ACCENTS.Other;
}

export function sortCategories(categories: string[]): string[] {
  return [...categories].sort((a, b) => {
    const ai = CATEGORY_ORDER.indexOf(a);
    const bi = CATEGORY_ORDER.indexOf(b);
    return (ai === -1 ? 99 : ai) - (bi === -1 ? 99 : bi);
  });
}

function toOption(ext: string): FormatOption {
  return {
    value: ext,
    ext,
    label: formatName(ext),
    category: formatCategory(ext),
  };
}

export function buildTargetGroups(
  conversions: Conversion[],
  sources?: string[],
): FormatGroup[] {
  const allowed = new Set(
    (sources ?? []).map((source) => source.toLowerCase()).filter(Boolean),
  );
  const targets = new Set<string>();

  for (const conversion of conversions) {
    if (allowed.size > 0 && !allowed.has(conversion.from.toLowerCase())) continue;
    targets.add(conversion.to.toLowerCase());
  }

  if (targets.size === 0) {
    for (const conversion of conversions) targets.add(conversion.to.toLowerCase());
  }

  return groupOptions([...targets].map(toOption));
}

export function buildSourceGroups(formats: FormatInfo[]): FormatGroup[] {
  return groupOptions(formats.map((format) => toOption(format.ext)));
}

export function groupOptions(options: FormatOption[]): FormatGroup[] {
  const buckets = new Map<string, FormatOption[]>();
  for (const option of options) {
    const list = buckets.get(option.category) ?? [];
    list.push(option);
    buckets.set(option.category, list);
  }

  return sortCategories([...buckets.keys()]).map((name) => ({
    name,
    options: (buckets.get(name) ?? []).sort((a, b) => a.ext.localeCompare(b.ext)),
  }));
}

export function targetFormatsForExt(
  conversions: Conversion[],
  ext: string,
): string[] {
  const targets = new Set<string>();
  for (const conversion of conversions) {
    if (conversion.from.toLowerCase() === ext.toLowerCase()) {
      targets.add(conversion.to.toLowerCase());
    }
  }
  return [...targets].sort();
}
