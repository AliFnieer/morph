import { GithubIcon } from "@/components/github-icon";
import { LogoMark } from "@/components/logo";

export function Footer() {
  return (
    <footer className="mt-16 border-t border-border pt-6">
      <div className="flex flex-col items-start justify-between gap-4 text-xs text-muted-foreground sm:flex-row sm:items-center">
        <div className="flex items-center gap-2.5">
          <LogoMark className="size-6" />
          <span>
            <span className="font-medium text-foreground">morph</span> · offline
            file conversion
          </span>
        </div>
        <div className="flex flex-wrap items-center gap-x-5 gap-y-2">
          <span className="font-mono text-[10px] uppercase tracking-wide text-muted-foreground/60">
            Go · Gin · Next.js · Bun
          </span>
          <a
            href="https://github.com/AliFnieer/morph"
            target="_blank"
            rel="noreferrer"
            className="inline-flex items-center gap-1.5 transition hover:text-foreground"
          >
            <GithubIcon className="size-3.5" />
            GitHub
          </a>
          <a
            href="https://github.com/AliFnieer/morph/blob/main/LICENSE"
            target="_blank"
            rel="noreferrer"
            className="transition hover:text-foreground"
          >
            MIT license
          </a>
        </div>
      </div>
    </footer>
  );
}
