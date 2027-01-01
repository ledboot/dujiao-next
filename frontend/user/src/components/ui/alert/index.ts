import type { VariantProps } from "class-variance-authority"
import { cva } from "class-variance-authority"

export { default as Alert } from "./Alert.vue"
export { default as AlertDescription } from "./AlertDescription.vue"
export { default as AlertTitle } from "./AlertTitle.vue"

export const alertVariants = cva(
  "relative w-full rounded-lg border p-4 [&>svg]:absolute [&>svg]:left-4 [&>svg]:top-4 [&>svg+div]:translate-y-[-2px] [&>svg~*]:pl-7 classic:rounded-md classic:p-4 classic:[&>svg]:size-[18px] classic:[&>svg]:left-4 classic:[&>svg]:top-4 classic:[&>svg+div]:translate-y-0 classic:[&>svg~*]:pl-7",
  {
    variants: {
      variant: {
        default:
          "bg-background text-foreground classic:border-border classic:bg-secondary classic:text-foreground",
        destructive:
          "border-destructive/50 text-destructive dark:border-destructive [&>svg]:text-destructive classic:border-danger/35 classic:bg-danger-soft classic:text-danger",
      },
    },
    defaultVariants: {
      variant: "default",
    },
  }
)

export type AlertVariants = VariantProps<typeof alertVariants>
