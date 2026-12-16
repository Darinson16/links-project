import { Button as HeadlessButton, type ButtonProps } from "@headlessui/react";
import { cva, type VariantProps } from "class-variance-authority";
import { cn } from "cn";

const customButtonVariants = cva(
  "inline-flex cursor-pointer items-center justify-center gap-2 rounded-lg px-3 py-1.5 text-sm/6 font-medium transition-colors focus:not-data-focus:outline-none data-focus:outline-2 data-focus:-outline-offset-2 disabled:cursor-not-allowed disabled:opacity-50",
  {
    variants: {
      variant: {
        default:
          "border border-white/10 bg-white/5 text-white data-hover:bg-white/10 data-focus:outline-white/25",
        primary:
          "bg-white font-semibold text-black shadow-inner shadow-white/10 data-hover:bg-white/90 data-focus:outline-white/40",
        secondary:
          "border border-white/10 bg-transparent text-white/70 data-hover:bg-white/5 data-hover:text-white data-focus:outline-white/25",
        destructive:
          "bg-destructive font-semibold text-white shadow-inner shadow-black/10 data-hover:bg-destructive/90 data-focus:outline-destructive/40",
        ghost:
          "bg-transparent text-white/70 data-hover:bg-white/5 data-hover:text-white data-focus:outline-white/25",
      },
    },
    defaultVariants: {
      variant: "default",
    },
  },
);

type CustomButtonProps = ButtonProps &
  VariantProps<typeof customButtonVariants>;

function CustomButton({ className, variant, ...props }: CustomButtonProps) {
  return (
    <HeadlessButton
      className={cn(customButtonVariants({ variant, className }))}
      {...props}
    />
  );
}

export { CustomButton };
export type { CustomButtonProps };
