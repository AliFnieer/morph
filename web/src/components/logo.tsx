import { cn } from "@/lib/utils";

export function LogoMark({ className }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 64 64"
      className={cn("size-9", className)}
      aria-hidden
      fill="none"
    >
      <defs>
        <linearGradient id="morph-logo-gradient" x1="8" y1="6" x2="56" y2="58">
          <stop stopColor="var(--brand)" />
          <stop offset="0.55" stopColor="var(--accent)" />
          <stop offset="1" stopColor="var(--brand)" />
        </linearGradient>
      </defs>
      <rect
        x="4"
        y="9"
        width="35"
        height="20"
        rx="10"
        fill="url(#morph-logo-gradient)"
        opacity="0.95"
      />
      <rect
        x="25"
        y="35"
        width="35"
        height="20"
        rx="10"
        fill="url(#morph-logo-gradient)"
        opacity="0.72"
      />
      <circle cx="48" cy="19" r="9" fill="url(#morph-logo-gradient)" opacity="0.9" />
      <circle cx="16" cy="45" r="5.5" fill="url(#morph-logo-gradient)" opacity="0.55" />
    </svg>
  );
}

export function Logo({
  className,
  markClassName,
}: {
  className?: string;
  markClassName?: string;
}) {
  return (
    <span className={cn("inline-flex items-center gap-2.5", className)}>
      <LogoMark className={markClassName} />
      <span className="flex flex-col leading-none">
        <span className="text-[17px] font-semibold tracking-[-0.03em]">
          morph
        </span>
        <span className="mt-1 text-[9px] font-medium uppercase tracking-[0.24em] text-muted-foreground">
          local engine
        </span>
      </span>
    </span>
  );
}
