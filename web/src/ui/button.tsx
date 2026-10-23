import { cn } from "cn";
import type { ComponentProps } from "react";

const variantes = {
  padrao: "bg-primary text-primary-foreground hover:bg-primary/90",
  fantasma: "text-texto-2 hover:bg-pairar hover:text-foreground",
  contorno: "border border-input bg-card text-foreground hover:bg-pairar",
};

type Props = ComponentProps<"button"> & { variante?: keyof typeof variantes };

export function Button({ className, variante = "padrao", type = "button", ...props }: Props) {
  return (
    <button
      data-slot="button"
      type={type}
      className={cn(
        "inline-flex h-9 pressionar items-center justify-center gap-2 rounded-lg px-4 text-sm font-medium whitespace-nowrap focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none disabled:pointer-events-none disabled:opacity-60",
        variantes[variante],
        className,
      )}
      {...props}
    />
  );
}
