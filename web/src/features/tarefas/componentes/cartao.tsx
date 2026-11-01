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
  if (tarefa.prazo === undefined) return null;
  return (
    <span
      className={cn(
        "text-[11px] tabular-nums",
        tarefa.fatal ? "font-medium text-destructive" : "text-muted-foreground",
      )}
    >
      {formatarPrazo(tarefa.prazo)}
      {tarefa.fatal ? " · Prazo fatal" : ""}
    </span>
  );
}

function Linha({ tarefa }: { tarefa: Tarefa }) {
  const agente = tarefa.origem !== "pessoa";
  return (
    <p className="mt-0.5 text-xs text-muted-foreground">
      {tarefa.responsavel?.nome ?? "Sem responsável"}
      {agente && (
        <> · Criada pelo agente{tarefa.motivo !== undefined ? ` — ${tarefa.motivo}` : ""}</>
      )}
      {tarefa.status === "concluida" && tarefa.concluidaPor !== undefined && (
        <>
          {" "}
          · Concluída por {tarefa.concluidaPor.nome}
          {tarefa.concluidaEm !== undefined ? ` em ${formatarPrazo(tarefa.concluidaEm)}` : ""}
        </>
      )}
    </p>
  );
}

function Topo({ tarefa }: { tarefa: Tarefa }) {
  return (
    <div className="flex items-start justify-between gap-2">
      <div className="min-w-0">
        <p className="text-sm font-medium">{tarefa.descricao}</p>
        <Linha tarefa={tarefa} />
      </div>
      <div className="flex shrink-0 flex-col items-end gap-1">
        <span
          className={cn(
            "rounded-lg px-1.5 py-0.5 text-[10px]",
            CLASSE_PRIORIDADE[tarefa.prioridade],
          )}
        >
          {PRIORIDADES[tarefa.prioridade]}
        </span>
        <Prazo tarefa={tarefa} />
      </div>
    </div>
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
      className={cn("space-y-2 rounded-lg border p-3", abertaPelaUrl && "border-primary")}
    >
      <Topo tarefa={p.tarefa} />
      {editando && <EditarTarefa tarefa={p.tarefa} aoFechar={() => setEditando(false)} />}
      <AcoesDaTarefa
        tarefa={p.tarefa}
        observacoes={observacoes}
        aoObservacoes={() => setManual(!observacoes)}
        aoEditar={() => setEditando(true)}
      />
      {observacoes && <Observacoes tarefaId={p.tarefa.id} />}
    </article>
  );
}
