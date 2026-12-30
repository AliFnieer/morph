import { clsx, type ClassValue } from "clsx";
import { twMerge } from "tailwind-merge";

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

export function formatBytes(bytes: number, decimals = 1): string {
  if (!Number.isFinite(bytes) || bytes <= 0) return "0 B";
  const units = ["B", "KB", "MB", "GB", "TB"];
  const exponent = Math.min(
    Math.floor(Math.log(bytes) / Math.log(1024)),
    units.length - 1,
  );
  const value = bytes / Math.pow(1024, exponent);
  const precision = exponent === 0 ? 0 : decimals;
  return `${value.toFixed(precision)} ${units[exponent]}`;
}

export function formatRelativeTime(iso: string): string {
  const then = new Date(iso).getTime();
  if (Number.isNaN(then)) return "just now";
  const diff = Date.now() - then;
  const seconds = Math.round(diff / 1000);
  if (seconds < 45) return "just now";
  const minutes = Math.round(seconds / 60);
  if (minutes < 60) return `${minutes}m ago`;
  const hours = Math.round(minutes / 60);
  if (hours < 24) return `${hours}h ago`;
  const days = Math.round(hours / 24);
  return `${days}d ago`;
}

export function isExpired(iso: string): boolean {
  const then = new Date(iso).getTime();
  return Number.isNaN(then) ? false : then < Date.now();
}

export function extensionOf(filename: string): string {
  const lower = filename.toLowerCase();
  for (const compound of [".tar.gz", ".tar.xz", ".tar.bz2"]) {
    if (lower.endsWith(compound)) return compound.slice(1);
  }
  const index = lower.lastIndexOf(".");
  if (index <= 0 || index === lower.length - 1) return "";
  return lower.slice(index + 1);
}

export function fileBaseName(filename: string): string {
  let name = filename;
  for (const compound of [".tar.gz", ".tar.xz", ".tar.bz2"]) {
    if (name.toLowerCase().endsWith(compound)) {
      return name.slice(0, -compound.length);
    }
  }
  const index = name.lastIndexOf(".");
  if (index > 0) name = name.slice(0, index);
  return name;
}

export function prettyFormat(ext: string): string {
  return ext.toUpperCase();
}

export function pluralize(count: number, singular: string, plural?: string): string {
  return count === 1 ? singular : (plural ?? `${singular}s`);
}

export function clamp(value: number, min: number, max: number): number {
  return Math.min(Math.max(value, min), max);
}
