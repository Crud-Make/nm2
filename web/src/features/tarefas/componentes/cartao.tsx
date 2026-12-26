import { useEffect, useRef, useState } from "react";

import { cn } from "cn";

import { CLASSE_PRIORIDADE, PRIORIDADES, formatarPrazo, type Tarefa } from "../rotulos";
import { AcoesDaTarefa } from "./acoes";
import { EditarTarefa } from "./editar-tarefa";
import { Observacoes } from "./observacoes";

function useRolar(ativo: boolean) {
  const ref = useRef<HTMLElement>(null);
  useEffect(() => {
    const el = ref.current;
    if (ativo && el !== null && typeof el.scrollIntoView === "function") {
      el.scrollIntoView({ block: "nearest" });
    }
  }, [ativo]);
  return ref;
}

function Prazo({ tarefa }: { tarefa: Tarefa }) {
  return (
    <span
      className={cn(
        "w-36 shrink-0 text-right text-[11px] tabular-nums",
        tarefa.fatal ? "font-medium text-destructive" : "text-muted-foreground",
      )}
    >
      {tarefa.prazo === undefined ? "" : formatarPrazo(tarefa.prazo)}
      {tarefa.prazo !== undefined && tarefa.fatal ? " · Prazo fatal" : ""}
    </span>
  );
}

function textoDaLinha(tarefa: Tarefa): string {
  const partes = [tarefa.responsavel?.nome ?? "Sem responsável"];
  if (tarefa.origem !== "pessoa") {
    partes.push(`Criada pelo agente${tarefa.motivo !== undefined ? ` — ${tarefa.motivo}` : ""}`);
  }
  if (tarefa.status === "concluida" && tarefa.concluidaPor !== undefined) {
    const quando = tarefa.concluidaEm !== undefined ? ` em ${formatarPrazo(tarefa.concluidaEm)}` : "";
    partes.push(`Concluída por ${tarefa.concluidaPor.nome}${quando}`);
  }
  return partes.join(" · ");
}

// linha densa (spec 098): descrição e responsável numa linha, prazo e prioridade em colunas fixas
function Topo({ tarefa }: { tarefa: Tarefa }) {
  const linha = textoDaLinha(tarefa);
  return (
    <>
      <div className="flex min-w-0 flex-1 basis-64 items-baseline gap-2 lg:basis-0">
        <p title={tarefa.descricao} className="truncate text-[13px] font-medium">
          {tarefa.descricao}
        </p>
        <p title={linha} className="max-w-[40%] min-w-0 shrink-[3] truncate text-xs text-muted-foreground">
          {linha}
        </p>
      </div>
      <Prazo tarefa={tarefa} />
      <span className="w-16 shrink-0 text-center">
        <span
          className={cn(
            "rounded px-1.5 py-0.5 text-[10px]",
            CLASSE_PRIORIDADE[tarefa.prioridade],
          )}
        >
          {PRIORIDADES[tarefa.prioridade]}
        </span>
      </span>
    </>
  );
}

export function CartaoDaTarefa(p: { tarefa: Tarefa; aberto?: string }) {
  const abertaPelaUrl = p.tarefa.id === p.aberto;
  const [manual, setManual] = useState<boolean>();
  const [editando, setEditando] = useState(false);
  const observacoes = manual ?? abertaPelaUrl;
  const ref = useRolar(abertaPelaUrl);
  return (
    <article
      ref={ref}
      aria-label={p.tarefa.descricao}
      className={cn(abertaPelaUrl && "bg-primary/5 shadow-[inset_2px_0_0_var(--primary)]")}
    >
      <div className="flex min-h-10 flex-wrap items-center gap-x-3 gap-y-1 px-3 py-1 lg:flex-nowrap">
        <Topo tarefa={p.tarefa} />
        <AcoesDaTarefa
          tarefa={p.tarefa}
          observacoes={observacoes}
          aoObservacoes={() => setManual(!observacoes)}
          aoEditar={() => setEditando(true)}
        />
      </div>
      {(editando || observacoes) && (
        <div className="space-y-2 px-3 pb-2">
          {editando && <EditarTarefa tarefa={p.tarefa} aoFechar={() => setEditando(false)} />}
          {observacoes && <Observacoes tarefaId={p.tarefa.id} />}
        </div>
      )}
    </article>
  );
}
