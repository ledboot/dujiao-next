import type { VariantProps } from "class-variance-authority"
import { cva } from "class-variance-authority"

export { default as Button } from "./Button.vue"

export const buttonVariants = cva(
  "inline-flex items-center justify-center gap-2 whitespace-nowrap rounded-lg text-sm font-medium transition-[background-color,border-color,color,box-shadow,transform] duration-[var(--ui-duration-fast)] ease-out [-webkit-tap-highlight-color:transparent] classic:[&:not(:disabled):not([aria-disabled=true]):not([data-disabled])]:cursor-pointer classic:disabled:cursor-not-allowed classic:aria-disabled:cursor-not-allowed motion-safe:[&:not(:disabled):not([aria-disabled=true])]:active:scale-[0.98] classic:motion-safe:[&:not(:disabled):not([aria-disabled=true])]:active:scale-[0.96] focus-visible:outline-none focus-visible:ring-[3px] focus-visible:ring-ring/20 classic:focus-visible:ring-0 classic:focus-visible:outline-solid classic:focus-visible:outline-2 classic:focus-visible:outline-offset-[3px] classic:focus-visible:outline-ring disabled:pointer-events-none disabled:opacity-50 classic:disabled:opacity-100 classic:disabled:bg-muted classic:disabled:text-muted-foreground classic:disabled:border classic:disabled:border-input classic:disabled:shadow-none classic:aria-disabled:pointer-events-none classic:aria-disabled:opacity-100 classic:aria-disabled:bg-muted classic:aria-disabled:text-muted-foreground classic:aria-disabled:border classic:aria-disabled:border-input classic:aria-disabled:shadow-none [&_svg]:pointer-events-none [&_svg]:size-4 [&_svg]:shrink-0",
  {
    variants: {
      variant: {
        default:
          "yy-default bg-primary text-primary-foreground shadow-sm hover:bg-primary-hover hover:shadow classic:border classic:border-transparent classic:shadow-none classic:hover:shadow-none classic:[&:not(:disabled):not([aria-disabled=true])]:active:bg-primary-active",
        destructive:
          "bg-destructive text-destructive-foreground shadow-sm hover:bg-destructive/90 classic:border classic:border-transparent classic:shadow-none classic:hover:bg-danger-hover classic:[&:not(:disabled):not([aria-disabled=true])]:active:bg-danger-active",
        outline:
          "yy-outline border border-input bg-card/80 shadow-sm hover:bg-secondary hover:border-hairline-strong hover:text-accent-foreground classic:bg-card classic:shadow-none classic:hover:bg-secondary classic:hover:border-leaf classic:[&:not(:disabled):not([aria-disabled=true])]:active:bg-muted",
        secondary:
          "bg-secondary text-secondary-foreground hover:bg-secondary/75 classic:border classic:border-transparent classic:hover:bg-muted classic:[&:not(:disabled):not([aria-disabled=true])]:active:bg-muted",
        ghost:
          "hover:bg-accent hover:text-accent-foreground classic:border classic:border-transparent classic:[&:not(:disabled):not([aria-disabled=true])]:active:bg-muted",
        link:
          "text-primary underline-offset-4 hover:underline active:scale-100 classic:text-leaf classic:underline classic:decoration-1 classic:underline-offset-[3px] classic:hover:text-foreground classic:active:scale-100 classic:disabled:bg-transparent classic:disabled:border-transparent",
      },
      size: {
        "default": "h-9 px-4 py-2 classic:h-auto classic:min-h-11 classic:min-w-11 classic:px-4 classic:py-2 classic:rounded-md classic:font-semibold",
        "xs": "h-7 rounded-md px-2.5 text-xs classic:h-auto classic:min-h-11 classic:min-w-11 classic:px-2.5 classic:py-2 classic:rounded-md classic:font-semibold",
        "sm": "h-8 rounded-lg px-3 text-xs classic:h-auto classic:min-h-11 classic:min-w-11 classic:px-3 classic:py-2 classic:rounded-md classic:text-sm classic:font-semibold",
        "lg": "h-11 rounded-xl px-6 classic:h-auto classic:min-h-12 classic:min-w-11 classic:px-6 classic:py-2.5 classic:rounded-md classic:text-base classic:font-semibold",
        "icon": "h-9 w-9 classic:h-11 classic:w-11 classic:rounded-md",
        "icon-sm": "size-8 rounded-lg classic:size-11 classic:rounded-md",
        "icon-lg": "size-10 rounded-xl classic:size-12 classic:rounded-md",
      },
    },
    defaultVariants: {
      variant: "default",
      size: "default",
    },
  },
)

export type ButtonVariants = VariantProps<typeof buttonVariants>
