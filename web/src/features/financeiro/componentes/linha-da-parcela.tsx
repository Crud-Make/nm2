import { cn } from "cn";

import type { Parcela } from "../api/honorarios";
import { dataBr, diaDoPagamento, dinheiro } from "../formatacao";

export function LinhaDaParcela({ parcela }: { parcela: Parcela }) {
  return (
    <div className="flex min-w-0 items-center gap-3 rounded-lg bg-muted/40 px-3 py-2">
      <span className="w-6 shrink-0 text-xs text-muted-foreground tabular-nums">
        {parcela.numero}
      </span>
      <Valor paga={parcela.situacao === "paga"} centavos={parcela.valorCentavos} />
      <Quando parcela={parcela} />
      {parcela.vencida && <Selo texto="vencida" />}
    </div>
  );
}

function Valor({ paga, centavos }: { paga: boolean; centavos: number }) {
  return (
    <span
      className={cn(
        "shrink-0 text-sm font-medium tabular-nums",
        paga && "text-muted-foreground line-through",
      )}
    >
      {dinheiro(centavos)}
    </span>
  );
}

function Quando({ parcela }: { parcela: Parcela }) {
  const paga = parcela.situacao === "paga";
  const texto = paga
    ? `paga em ${parcela.pagoEm === undefined ? "—" : diaDoPagamento(parcela.pagoEm)}`
    : parcela.situacao === "cancelada"
      ? "cancelada"
      : `vence ${dataBr(parcela.vencimento)}`;
  return (
    <span
      className={cn(
        "min-w-0 truncate text-xs tabular-nums",
        parcela.vencida ? "font-medium text-destructive" : "text-muted-foreground",
      )}
    >
      {texto}
    </span>
  );
}

function Selo({ texto }: { texto: string }) {
  return (
    <span className="shrink-0 rounded-md border border-destructive/40 px-1.5 text-[10px] font-normal text-destructive">
      {texto}
    </span>
  );
}
