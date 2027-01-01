import type { VariantProps } from "class-variance-authority"
import { cva } from "class-variance-authority"

export { default as Badge } from "./Badge.vue"

export const badgeVariants = cva(
  "inline-flex gap-1 items-center rounded-full border font-medium tracking-tight transition-colors focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 classic:min-h-[22px] classic:rounded-sm classic:font-semibold classic:tracking-normal classic:leading-normal classic:transition-none",
  {
    variants: {
      variant: {
        default:
          "border-transparent bg-primary text-primary-foreground shadow-sm hover:bg-primary/85 classic:shadow-none classic:hover:bg-primary",
        secondary:
          "border-transparent bg-secondary text-secondary-foreground hover:bg-secondary/80 classic:hover:bg-secondary",
        destructive:
          "border-transparent bg-destructive text-destructive-foreground shadow-sm hover:bg-destructive/85 classic:shadow-none classic:hover:bg-destructive",
        outline:
          "text-foreground classic:border-hairline-strong classic:bg-card classic:text-ink-secondary",
        danger:
          "border-destructive/25 bg-destructive/10 text-destructive classic:border-transparent classic:bg-danger-soft classic:text-danger",
        success:
          "border-success/25 bg-success/10 text-success classic:border-transparent classic:bg-success-soft classic:text-success",
        warning:
          "border-warning/25 bg-warning/10 text-warning classic:border-transparent classic:bg-warning-soft classic:text-warning",
        info:
          "border-info/25 bg-info/10 text-info classic:border-transparent classic:bg-info-soft classic:text-info",
        accent:
          "border-primary/25 bg-primary/10 text-primary classic:border-transparent classic:bg-primary-soft classic:text-leaf",
        neutral:
          "border-border bg-muted/80 text-muted-foreground classic:border-border classic:bg-secondary classic:text-ink-secondary",
      },
      size: {
        default: "px-2.5 py-0.5 text-xs classic:px-2 classic:py-0.5 classic:text-xs",
        sm: "px-2.5 py-0.5 text-[11px] classic:px-2 classic:py-0.5 classic:text-xs",
        xs: "px-2 py-0.5 text-[10.5px] classic:px-2 classic:py-0.5 classic:text-xs",
      },
    },
    defaultVariants: {
      variant: "default",
      size: "default",
    },
  },
)

export type BadgeVariants = VariantProps<typeof badgeVariants>
