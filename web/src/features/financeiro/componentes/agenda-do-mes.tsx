import { useState } from "react";

import { cn } from "cn";

import type { DiaDaAgenda } from "../api/painel";
import { dataBr, diaEMes, dinheiro, intensidade } from "../formatacao";
import { ClientesDoDia } from "./clientes-do-dia";

function situacao(dia: DiaDaAgenda): string {
  if (dia.atrasado) return "atrasado";
  if (dia.quitado) return "quitado";
  return `${dia.abertas} em aberto`;
}

function cor(dia: DiaDaAgenda, sim: string, nao: string, neutro: string): string {
  if (dia.atrasado) return sim;
  return dia.quitado ? nao : neutro;
}

function Conteudo({ dia, maior }: { dia: DiaDaAgenda; maior: number }) {
  return (
    <>
      <span
        aria-hidden
        className="absolute inset-0 bg-canal-acento"
        style={{ opacity: intensidade(dia.abertoCentavos, maior) * 0.4 }}
      />
      <span className="relative font-medium tabular-nums">{diaEMes(dia.data)}</span>
      <span className="relative truncate tabular-nums">{dinheiro(dia.abertoCentavos)}</span>
      <span
        className={cn(
          "relative truncate",
          cor(dia, "text-destructive", "text-emerald-700", "text-muted-foreground"),
        )}
      >
        {situacao(dia)}
      </span>
    </>
  );
}

type PropsDoDia = {
  dia: DiaDaAgenda;
  maior: number;
  escolhido: boolean;
  escolher: (data: string) => void;
};

function Dia({ dia, maior, escolhido, escolher }: PropsDoDia) {
  return (
    <li>
      <button
        type="button"
        aria-pressed={escolhido}
        aria-label={`${dataBr(dia.data)}: ${dinheiro(dia.abertoCentavos)}, ${situacao(dia)}`}
        onClick={() => escolher(dia.data)}
        className={cn(
          "relative flex w-full flex-col overflow-hidden rounded-md border px-1.5 py-1 text-left text-[11px] leading-4",
          escolhido && "ring-2 ring-ring",
          cor(dia, "border-destructive", "border-emerald-600", "border-border"),
        )}
      >
        <Conteudo dia={dia} maior={maior} />
      </button>
    </li>
  );
}

export function AgendaDoMes({ agenda }: { agenda: DiaDaAgenda[] }) {
  const [escolhido, setEscolhido] = useState<string | null>(null);
  if (agenda.length === 0) {
    return <p className="text-sm text-muted-foreground">Nenhuma parcela vence neste mês.</p>;
  }
  const maior = Math.max(...agenda.map((d) => d.abertoCentavos));
  return (
    <div className="flex flex-col gap-2">
      <ul className="grid grid-cols-3 gap-1.5 sm:grid-cols-6 lg:grid-cols-5 2xl:grid-cols-7">
        {agenda.map((dia) => (
          <Dia
            key={dia.data}
            dia={dia}
            maior={maior}
            escolhido={dia.data === escolhido}
            escolher={(data) => setEscolhido((atual) => (atual === data ? null : data))}
          />
        ))}
      </ul>
      {escolhido === null ? null : <ClientesDoDia dia={escolhido} />}
    </div>
  );
}
