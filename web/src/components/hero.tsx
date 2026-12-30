"use client";

import {
  ArrowDown,
  GitBranch,
  LayoutGrid,
  Lock,
  Repeat2,
  ShieldCheck,
  Sparkles,
  Zap,
} from "lucide-react";
import { GithubIcon } from "@/components/github-icon";
import { useMorph } from "@/components/morph-provider";
import { PipelinePreview } from "@/components/pipeline-preview";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

export function Hero() {
  const { info, status } = useMorph();

  return (
    <section className="relative pb-12 pt-2 lg:pb-16">
      <div className="grid items-center gap-12 lg:grid-cols-[1.02fr_0.98fr]">
        <div className="animate-fade-up">
          <div className="flex flex-wrap items-center gap-2">
            <Badge variant="brand">
              <Sparkles className="size-3" />
              {status === "online" && info
                ? `${info.conversionCount.toLocaleString()} conversions live`
                : "Local-first conversions"}
            </Badge>
            <Badge variant="success">
              <ShieldCheck className="size-3" />
              Offline by design
            </Badge>
          </div>

          <h1 className="mt-5 text-balance text-[2.6rem] font-semibold leading-[1.02] tracking-[-0.05em] sm:text-5xl xl:text-[3.6rem]">
            Every format.
            <br />
            <span className="text-brand-gradient">One quiet engine.</span>
          </h1>

          <p className="mt-5 max-w-xl text-[15px] leading-7 text-muted-foreground sm:text-base">
            Morph converts documents, images, data, archives and media without
            sending a byte to the cloud. Drop a file, pick a target, and get a
            clean result in milliseconds.
          </p>

          <div className="mt-7 flex flex-wrap items-center gap-2.5">
            <Button variant="brand" size="lg" asChild>
              <a href="#convert">
                <Repeat2 className="size-4" />
                Convert a file
                <ArrowDown className="size-4 opacity-70" />
              </a>
            </Button>
            <Button variant="secondary" size="lg" asChild>
              <a href="#formats">
                <LayoutGrid className="size-4" />
                Explore formats
              </a>
            </Button>
            <Button variant="ghost" size="lg" asChild>
              <a
                href="https://github.com/AliFnieer/morph"
                target="_blank"
                rel="noreferrer"
              >
                <GithubIcon className="size-4" />
                GitHub
              </a>
            </Button>
          </div>

          <div className="mt-8 flex flex-wrap items-center gap-x-6 gap-y-3 text-[12px] text-muted-foreground">
            <span className="inline-flex items-center gap-1.5">
              <Lock className="size-3.5 text-success" />
              No third-party uploads
            </span>
            <span className="inline-flex items-center gap-1.5">
              <Zap className="size-3.5 text-warning" />
              Runs on your machine
            </span>
            <span className="inline-flex items-center gap-1.5">
              <GitBranch className="size-3.5 text-brand" />
              MIT licensed
            </span>
          </div>
        </div>

        <div className="animate-fade-up [animation-delay:120ms]">
          <PipelinePreview />
        </div>
      </div>
    </section>
  );
}
