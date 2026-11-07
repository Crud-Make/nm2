import { cn } from "cn";
import type { DragEvent } from "react";

import type { TarefaNaLista } from "../../api/tipos";
import { faixasDaSemana, formatarDia, type Faixa } from "./regras-do-calendario";

export interface Arraste {
  arrastando: boolean;
  pegar: (t: TarefaNaLista) => (e: DragEvent<HTMLElement>) => void;
  soltar: (dia: string) => void;
  largar: () => void;
}

interface Props {
  dias: readonly string[];
  tarefas: readonly TarefaNaLista[];
  // no mês, o dia de fora fica apagado
  mes?: string;
  hoje: string;
  arraste: Arraste;
  aoAbrir: (id: string) => void;
}

// uma semana: os dias por baixo (onde se solta) e as faixas por cima, uma linha por faixa
export function SemanaDoCalendario({ dias, tarefas, mes, hoje, arraste, aoAbrir }: Props) {
  const faixas = faixasDaSemana(tarefas, dias);
  const linhas = Math.max(1, ...faixas.map((f) => f.linha + 1));
  return (
    <div
      role="row"
      className="grid min-h-24 border-b"
      style={{
        gridTemplateColumns: `repeat(${dias.length}, minmax(0, 1fr))`,
        gridTemplateRows: `1.75rem repeat(${linhas}, 1.625rem) 1fr`,
      }}
    >
      {dias.map((dia, i) => (
        <Dia
          key={dia}
          dia={dia}
          coluna={i}
          fora={mes !== undefined && dia.slice(0, 7) !== mes}
          hoje={dia === hoje}
          arraste={arraste}
        />
      ))}
      {faixas.map((f) => (
        <FaixaDaTarefa
          key={f.tarefa.id}
          faixa={f}
          arraste={arraste}
          aoAbrir={() => aoAbrir(f.tarefa.id)}
        />
      ))}
    </div>
  );
}

function Dia(p: { dia: string; coluna: number; fora: boolean; hoje: boolean; arraste: Arraste }) {
  return (
    <div
      role="gridcell"
      aria-label={formatarDia(p.dia)}
      className={cn("border-r px-1.5 pt-1 text-xs tabular-nums", p.fora && "bg-muted/40")}
      style={{ gridColumn: p.coluna + 1, gridRow: "1 / -1" }}
      onDragOver={(e) => e.preventDefault()}
      onDrop={(e) => {
        e.preventDefault();
        p.arraste.soltar(p.dia);
      }}
    >
      <span
        className={cn(
          p.fora ? "text-muted-foreground" : "text-texto-2",
          p.hoje && "font-semibold text-canal-acento-texto",
        )}
      >
        {Number(p.dia.slice(8))}
      </span>
    </div>
  );
}

function FaixaDaTarefa(p: { faixa: Faixa; arraste: Arraste; aoAbrir: () => void }) {
  const { faixa } = p;
  return (
    <button
      type="button"
      draggable
      aria-label={`Abrir ${faixa.tarefa.descricao}`}
      data-dias={faixa.largura}
      onClick={p.aoAbrir}
      onDragStart={p.arraste.pegar(faixa.tarefa)}
      onDragEnd={p.arraste.largar}
      className={cn(
        "mx-0.5 truncate rounded border bg-card px-1.5 text-left text-xs hover:bg-pairar",
        faixa.tarefa.fatal && "border-destructive",
        faixa.continuaAntes && "rounded-l-none border-l-0",
        faixa.continuaDepois && "rounded-r-none border-r-0",
        p.arraste.arrastando && "pointer-events-none",
      )}
      style={{
        gridColumn: `${faixa.coluna + 1} / span ${faixa.largura}`,
        gridRow: faixa.linha + 2,
      }}
    >
      {faixa.tarefa.descricao}
    </button>
  );
}
