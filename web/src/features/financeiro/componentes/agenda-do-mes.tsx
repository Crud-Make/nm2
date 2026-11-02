import { cn } from "cn";

import type { DiaDaAgenda } from "../api/painel";
import { diaEMes, emReais, intensidade } from "../painel/moeda";

function situacao(dia: DiaDaAgenda): string {
  if (dia.atrasado) return "atrasado";
  if (dia.quitado) return "quitado";
  return `${dia.abertas} em aberto`;
}

function Dia({ dia, maior }: { dia: DiaDaAgenda; maior: number }) {
  return (
    <li
      className={cn(
        "relative flex flex-col gap-0.5 overflow-hidden rounded-md border p-2 text-xs",
        dia.atrasado ? "border-destructive" : dia.quitado ? "border-emerald-600" : "border-border",
      )}
    >
      <span
        aria-hidden
        className="absolute inset-0 bg-canal-acento"
        style={{ opacity: intensidade(dia.abertoCentavos, maior) * 0.4 }}
      />
      <span className="relative font-medium tabular-nums">{diaEMes(dia.data)}</span>
      <span className="relative tabular-nums">{emReais(dia.abertoCentavos)}</span>
      <span
        className={cn(
          "relative",
          dia.atrasado
            ? "text-destructive"
            : dia.quitado
              ? "text-emerald-700"
              : "text-muted-foreground",
        )}
      >
        {situacao(dia)}
      </span>
    </li>
  );
}

export function AgendaDoMes({ agenda }: { agenda: DiaDaAgenda[] }) {
  if (agenda.length === 0) {
    return <p className="text-sm text-muted-foreground">Nenhuma parcela vence neste mês.</p>;
  }
  const maior = Math.max(...agenda.map((d) => d.abertoCentavos));
  return (
    <ul className="grid grid-cols-3 gap-2 sm:grid-cols-6 lg:grid-cols-8">
      {agenda.map((dia) => (
        <Dia key={dia.data} dia={dia} maior={maior} />
      ))}
    </ul>
  );
}
