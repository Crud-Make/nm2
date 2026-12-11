import { cn } from "cn";

import type { Minuta } from "../api/minutas";
import { ESTADOS_DA_MINUTA } from "../formatacao";

const BOLINHA = "size-2 shrink-0 rounded-full"; // unslop-ignore: ponto de 8px do estado, não botão

const PONTO: Record<Minuta["estado"], string> = {
  gerando: "bg-atencao animate-pulse",
  aguardando_roteiro: "bg-atencao",
  pronta: "bg-canal-acento",
  falhou: "bg-destructive",
  descartada: "bg-muted-foreground/50",
};

// ponto e texto juntos: o estado nunca depende só da cor
export function EstadoDaMinuta({ estado }: { estado: Minuta["estado"] }) {
  return (
    <span
      className={cn(
        "inline-flex items-center gap-2 text-sm",
        estado === "descartada" && "text-muted-foreground",
        estado === "falhou" && "font-medium text-destructive",
      )}
    >
      <span aria-hidden className={cn(BOLINHA, PONTO[estado])} />{" "}
      {ESTADOS_DA_MINUTA[estado]}
    </span>
  );
}
