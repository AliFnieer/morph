import {
  ArrowUpRight,
  Boxes,
  Info,
  Scale,
  Server,
  ShieldCheck,
  Sparkles,
  Terminal,
} from "lucide-react";
import { GithubIcon } from "@/components/github-icon";
import { LogoMark } from "@/components/logo";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";

const PRINCIPLES = [
  {
    icon: ShieldCheck,
    title: "Offline by design",
    description:
      "The CLI, the Gin API and every converter run on your machine. Morph never phones home.",
    accent: "from-emerald-500/20 to-emerald-500/5 text-emerald-500 dark:text-emerald-300",
  },
  {
    icon: Boxes,
    title: "Registry-driven",
    description:
      "Converters self-register at init. Adding a new format is a small Go package, not a rewrite.",
    accent: "from-brand/20 to-brand/5 text-brand",
  },
  {
    icon: Scale,
    title: "Open source, MIT",
    description:
      "Audit the code, fork the engine, or ship it inside your own tooling. Contributions are welcome.",
    accent: "from-amber-500/20 to-amber-500/5 text-amber-500 dark:text-amber-300",
  },
];

const COMMANDS = [
  { comment: "# 1 — start the Go + Gin API", command: "go run ./cmd/morph-api" },
  {
    comment: "# 2 — start the Next.js workspace",
    command: "cd web && bun install && bun dev",
  },
];

export function AboutSection() {
  return (
    <section id="about" className="scroll-mt-24">
      <div className="grid gap-8 lg:grid-cols-[1fr_0.92fr] lg:items-start">
        <div>
          <div className="flex items-center gap-2">
            <h2 className="text-xl font-semibold tracking-tight sm:text-2xl">
              One engine, three pieces
            </h2>
            <Badge variant="brand">
              <Sparkles className="size-3" />
              built in the open
            </Badge>
          </div>
          <p className="mt-1.5 max-w-xl text-sm leading-relaxed text-muted-foreground">
            morph is a privacy-first conversion engine. This workspace is the
            friendly face: a Next.js UI speaking to a small Gin HTTP API wrapped
            around the same Go registry the CLI uses.
          </p>

          <div className="mt-6 space-y-3">
            {PRINCIPLES.map((principle) => {
              const Icon = principle.icon;
              return (
                <div
                  key={principle.title}
                  className="flex gap-3 rounded-2xl border border-border bg-surface/50 p-3.5"
                >
                  <span
                    className={`flex size-9 shrink-0 items-center justify-center rounded-xl border border-white/10 bg-gradient-to-br ${principle.accent}`}
                  >
                    <Icon className="size-[18px]" strokeWidth={1.8} />
                  </span>
                  <div>
                    <p className="text-sm font-medium">{principle.title}</p>
                    <p className="mt-0.5 text-xs leading-relaxed text-muted-foreground">
                      {principle.description}
                    </p>
                  </div>
                </div>
              );
            })}
          </div>

          <div className="mt-5 flex flex-wrap gap-2">
            <Button variant="secondary" size="sm" asChild>
              <a
                href="https://github.com/AliFnieer/morph"
                target="_blank"
                rel="noreferrer"
              >
                <GithubIcon className="size-3.5" />
                Source
                <ArrowUpRight className="size-3.5 opacity-60" />
              </a>
            </Button>
            <Button variant="ghost" size="sm" asChild>
              <a
                href="https://github.com/AliFnieer/morph/issues"
                target="_blank"
                rel="noreferrer"
              >
                <Info className="size-3.5" />
                Report an issue
              </a>
            </Button>
          </div>
        </div>

        <Card className="overflow-hidden">
          <div className="flex items-center justify-between border-b border-border px-5 py-3.5">
            <div className="flex items-center gap-2">
              <Terminal className="size-4 text-muted-foreground" />
              <span className="text-xs font-medium">Run it locally</span>
            </div>
            <Badge variant="success">
              <Server className="size-3" />
              two terminals
            </Badge>
          </div>

          <div className="p-4">
            <div className="overflow-hidden rounded-2xl border border-white/10 bg-[#070a11] shadow-inner">
              <div className="flex items-center gap-1.5 border-b border-white/5 px-3 py-2">
                <span className="size-2 rounded-full bg-[#ff5f57]" />
                <span className="size-2 rounded-full bg-[#febc2e]" />
                <span className="size-2 rounded-full bg-[#28c840]" />
                <span className="ml-2 font-mono text-[10px] text-slate-500">
                  morph · quickstart
                </span>
              </div>
              <pre className="overflow-x-auto p-4 text-[11.5px] leading-6 text-slate-300">
                <code>
                  {COMMANDS.map((item) => (
                    <span key={item.command} className="block">
                      <span className="text-slate-500">{item.comment}</span>
                      {"\n"}
                      <span className="text-emerald-400">$</span>{" "}
                      <span>{item.command}</span>
                      {"\n\n"}
                    </span>
                  ))}
                  <span className="text-slate-500">
                    # API listens on :8080, UI on :3000
                  </span>
                </code>
              </pre>
            </div>

            <div className="mt-4 grid gap-2 sm:grid-cols-2">
              <EnvChip name="MORPH_API_ADDR" value=":8080" />
              <EnvChip name="MORPH_API_ORIGINS" value="localhost:3000" />
              <EnvChip name="MORPH_MAX_UPLOAD_MB" value="100" />
              <EnvChip name="MORPH_API_ARTIFACT_TTL_MIN" value="30" />
            </div>

            <div className="mt-4 flex items-start gap-2 rounded-xl border border-border bg-surface-muted/40 p-3 text-[11px] leading-relaxed text-muted-foreground">
              <LogoMark className="mt-0.5 size-5 shrink-0" />
              <p>
                The API is stateless apart from short-lived converted files. It
                deletes artifacts on a one-minute cleanup loop and never stores
                uploads after a request finishes.
              </p>
            </div>
          </div>
        </Card>
      </div>
    </section>
  );
}

function EnvChip({ name, value }: { name: string; value: string }) {
  return (
    <div className="rounded-xl border border-border bg-surface-muted/30 px-2.5 py-2">
      <p className="truncate font-mono text-[9px] text-muted-foreground">
        {name}
      </p>
      <p className="mt-0.5 truncate font-mono text-[11px] font-medium text-foreground">
        {value}
      </p>
    </div>
  );
}
