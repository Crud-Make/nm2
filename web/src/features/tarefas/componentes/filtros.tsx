import { cn } from "cn";

import type { Consulta } from "../api/tarefas";
import type { StatusTarefa } from "../rotulos";

export interface FiltrosDaTela {
  minhas: boolean;
  status?: StatusTarefa;
  fatal: boolean;
  pagina: number;
}

const STATUS: readonly (readonly [StatusTarefa, string])[] = [
  ["pendente", "Pendentes"],
  ["em_andamento", "Em andamento"],
  ["concluida", "Concluídas"],
];

export function consultaDe(filtros: FiltrosDaTela): Consulta {
  return {
    responsavel: filtros.minhas ? "eu" : undefined,
    status: filtros.status,
    fatal: filtros.fatal ? true : undefined,
    pagina: filtros.pagina,
  };
}

export function temFiltro(filtros: FiltrosDaTela): boolean {
  return filtros.minhas || filtros.status !== undefined || filtros.fatal;
}

function Chip(p: { rotulo: string; ativo: boolean; aoMudar: () => void }) {
  return (
    <button
      type="button"
      aria-pressed={p.ativo}
      onClick={p.aoMudar}
      className={cn(
        "h-7 rounded-md border px-2.5 text-[13px]",
        p.ativo
          ? "border-primary bg-primary text-primary-foreground"
          : "border-border bg-card text-muted-foreground hover:bg-pairar",
      )}
    >
      {p.rotulo}
    </button>
  );
}

export function FiltrosDasTarefas(p: {
  filtros: FiltrosDaTela;
  aoMudar: (parcial: Partial<FiltrosDaTela>) => void;
}) {
  const { filtros, aoMudar } = p;
  return (
    <div className="flex flex-wrap gap-1.5">
      <Chip
        rotulo="Minhas"
        ativo={filtros.minhas}
        aoMudar={() => aoMudar({ minhas: !filtros.minhas })}
      />
      {STATUS.map(([status, rotulo]) => (
        <Chip
          key={status}
          rotulo={rotulo}
          ativo={filtros.status === status}
          aoMudar={() => aoMudar({ status: filtros.status === status ? undefined : status })}
        />
      ))}
      <Chip
        rotulo="Prazo fatal"
        ativo={filtros.fatal}
        aoMudar={() => aoMudar({ fatal: !filtros.fatal })}
      />
    </div>
  );
}
