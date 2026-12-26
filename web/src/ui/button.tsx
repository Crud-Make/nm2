import { cn } from "cn";
import type { ComponentProps } from "react";

const variantes = {
  padrao: "bg-primary text-primary-foreground hover:bg-primary/90",
  fantasma: "text-texto-2 hover:bg-pairar hover:text-foreground",
  contorno: "border border-input bg-card text-foreground hover:bg-pairar",
};

// spec 098: 32 px no padrão, 28 px no compacto (barras de filtro, ações de linha)
const tamanhos = {
  padrao: "h-8 gap-2 px-3 text-sm",
  compacto: "h-7 gap-1.5 px-2.5 text-xs",
};

type Props = ComponentProps<"button"> & {
  variante?: keyof typeof variantes;
  tamanho?: keyof typeof tamanhos;
};

export function Button({
  className,
  variante = "padrao",
  tamanho = "padrao",
  type = "button",
  ...props
}: Props) {
  return (
    <button
      data-slot="button"
      type={type}
      className={cn(
        "inline-flex pressionar items-center justify-center rounded-lg font-medium whitespace-nowrap focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none disabled:pointer-events-none disabled:opacity-60",
        tamanhos[tamanho],
        variantes[variante],
        className,
      )}
      {...props}
    />
  );
}
