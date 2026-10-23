import { cn } from "cn";
import type { ComponentProps } from "react";

type Props = ComponentProps<"button"> & { rotulo: string };

// botão redondo só com ícone, como os da barra do WhatsApp; o rótulo vai para o leitor de tela e a dica
export function BotaoDaCaixa({ rotulo, className, ...props }: Props) {
  return (
    <button
      type="button"
      aria-label={rotulo}
      title={rotulo}
      className={cn(
        "grid size-10 shrink-0 place-items-center rounded-full text-texto-2 hover:bg-pairar hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none disabled:pointer-events-none disabled:opacity-50",
        className,
      )}
      {...props}
    />
  );
}
