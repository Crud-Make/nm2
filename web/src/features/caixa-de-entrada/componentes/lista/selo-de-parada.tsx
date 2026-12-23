import { cn } from "cn";
import { useState } from "react";

import { type ParadaDaConversa, textoDaParada } from "../../regras/parada";

const SELO =
  "shrink-0 rounded px-1 text-[11px] leading-[18px] font-semibold whitespace-nowrap tabular-nums";

// âmbar (em risco) e vermelho (crítica) usam os tokens de tema, que já trocam no escuro
export function SeloDeParada({
  parada,
  agora,
}: {
  parada: ParadaDaConversa;
  agora?: Date;
}) {
  // a faixa vem pronta do servidor; o relógio local só escreve o "há quanto"
  const [montadoEm] = useState(() => new Date());
  return (
    <time
      dateTime={parada.desde}
      data-faixa={parada.faixa}
      className={cn(
        SELO,
        parada.faixa === "critica"
          ? "bg-destructive/10 text-destructive"
          : "bg-atencao-fundo text-atencao",
      )}
    >
      {textoDaParada(parada, agora ?? montadoEm)}
    </time>
  );
}

export function SeloDeCliente() {
  return (
    <span className={cn(SELO, "bg-muted font-medium text-texto-2")}>
      Cliente
    </span>
  );
}
