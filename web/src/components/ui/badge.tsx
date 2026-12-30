import { cva, type VariantProps } from "class-variance-authority";
import * as React from "react";
import { cn } from "@/lib/utils";

const badgeVariants = cva(
  "inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-[11px] font-medium tracking-wide transition-colors",
  {
    variants: {
      variant: {
        default: "border-border bg-surface-muted text-muted-foreground",
        brand: "border-brand/25 bg-brand/10 text-brand-strong dark:text-brand",
        success:
          "border-success/25 bg-success/10 text-emerald-700 dark:text-success",
        warning:
          "border-warning/25 bg-warning/10 text-amber-700 dark:text-warning",
        danger: "border-danger/25 bg-danger/10 text-danger",
        outline: "border-border bg-transparent text-muted-foreground",
      },
    },
    defaultVariants: {
      variant: "default",
    },
  },
);

export type BadgeProps = React.ComponentProps<"span"> &
  VariantProps<typeof badgeVariants>;

export function Badge({ className, variant, ...props }: BadgeProps) {
  return (
    <span className={cn(badgeVariants({ variant }), className)} {...props} />
  );
}

export { badgeVariants };
