import { cn } from "cn";
import type { ComponentProps } from "react";

const variantes = {
  padrao: "bg-primary text-primary-foreground hover:bg-primary/90",
  fantasma: "text-muted-foreground hover:bg-muted hover:text-foreground",
  contorno: "border border-input bg-card hover:bg-muted",
};

type Props = ComponentProps<"button"> & { variante?: keyof typeof variantes };

export function Button({ className, variante = "padrao", type = "button", ...props }: Props) {
  return (
    <button
      data-slot="button"
      type={type}
      className={cn(
        "inline-flex h-9 items-center justify-center gap-2 rounded-lg px-4 text-sm font-medium whitespace-nowrap transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none disabled:pointer-events-none disabled:opacity-60",
        variantes[variante],
        className,
      )}
      {...props}
    />
  );
}
