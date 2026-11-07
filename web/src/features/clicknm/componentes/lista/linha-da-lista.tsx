import { cn } from "cn";
import type { DragEvent } from "react";

import type { Status, TarefaNaLista } from "../../api/tipos";
import { ordenarStatus } from "../../regras";
import { LARGURA_DO_NOME, type ColunaPosta, type LinhaArrumada } from "./arrumar";
import { rotuloDaColuna, textoDaColuna, type Nomes } from "./celula";

const celula = (c: ColunaPosta) => ({
  style: { width: c.largura, minWidth: c.largura, left: c.esquerda },
  className: cn("truncate px-2", c.esquerda !== undefined && "sticky z-[1] bg-card"),
});

export function CabecalhoDaLista({ colunas, nomes }: { colunas: ColunaPosta[]; nomes: Nomes }) {
  return (
    <div
      role="row"
      className="sticky top-0 z-[2] flex h-8 items-center border-b bg-card text-xs text-muted-foreground"
    >
      <span
        role="columnheader"
        className="sticky left-0 z-[1] bg-card px-3"
        style={{ width: LARGURA_DO_NOME, minWidth: LARGURA_DO_NOME }}
      >
        Tarefa
      </span>
      {colunas.map((c, i) => (
        <span key={i} role="columnheader" {...celula(c)}>
          {rotuloDaColuna(c.coluna, nomes.campos)}
        </span>
      ))}
    </div>
  );
}

export interface Arraste {
  draggable: boolean;
  onDragStart: () => void;
  onDragOver: (e: DragEvent<HTMLElement>) => void;
  onDrop: (e: DragEvent<HTMLElement>) => void;
}

interface Props {
  linha: LinhaArrumada;
  colunas: ColunaPosta[];
  nomes: Nomes;
  aberta: boolean;
  selecionada: boolean;
  arraste: Arraste | undefined;
  status: readonly Status[];
  aoMudarStatus: (statusId: string) => void;
  aoSelecionar: () => void;
  aoAbrir: () => void;
}

export function LinhaDaLista({
  linha,
  colunas,
  nomes,
  arraste,
  status,
  aoMudarStatus,
  ...p
}: Props) {
  const { tarefa, nivel } = linha;
  return (
    <div
      role="row"
      aria-current={p.aberta ? "true" : undefined}
      {...arraste}
      className={cn(
        "flex h-10 items-center border-b text-[13px] last:border-b-0",
        p.aberta && "bg-muted",
        arraste?.draggable === true && "cursor-grab",
      )}
    >
      <CelulaDoNome {...p} tarefa={tarefa} nivel={nivel} />
      {colunas.map((c, i) => (
        <span key={i} role="cell" {...celula(c)}>
          {c.coluna.campo === "status" && status.length > 0 ? (
            <SeletorDeStatus tarefa={tarefa} status={status} aoMudar={aoMudarStatus} />
          ) : (
            textoDaColuna(c.coluna, tarefa, nomes)
          )}
        </span>
      ))}
    </div>
  );
}

interface NomeProps {
  tarefa: TarefaNaLista;
  nivel: number;
  aberta: boolean;
  selecionada: boolean;
  aoSelecionar: () => void;
  aoAbrir: () => void;
}

function CelulaDoNome({ tarefa, nivel, ...p }: NomeProps) {
  return (
    <span
      role="cell"
      className={cn(
        "sticky left-0 z-[1] flex items-center gap-2 px-3",
        p.aberta ? "bg-muted" : "bg-card",
      )}
      style={{ width: LARGURA_DO_NOME, minWidth: LARGURA_DO_NOME, paddingLeft: 12 + nivel * 20 }}
    >
      <input
        type="checkbox"
        aria-label={`Selecionar ${tarefa.descricao}`}
        checked={p.selecionada}
        onChange={p.aoSelecionar}
      />
      <button
        type="button"
        onClick={p.aoAbrir}
        className="min-w-0 flex-1 truncate text-left hover:underline"
      >
        {tarefa.descricao}
      </button>
      <Marcas tarefa={tarefa} />
    </span>
  );
}

function Marcas({ tarefa }: { tarefa: TarefaNaLista }) {
  const sub = tarefa.subtarefas;
  return (
    <>
      {tarefa.fatal && <span className="text-xs font-medium text-destructive">Prazo fatal</span>}
      {sub !== undefined && sub.total > 0 && (
        <span
          className="text-xs text-muted-foreground tabular-nums"
          aria-label={`${sub.fechadas} de ${sub.total} subtarefas fechadas`}
        >
          {sub.fechadas}/{sub.total}
        </span>
      )}
    </>
  );
}

function SeletorDeStatus(p: {
  tarefa: TarefaNaLista;
  status: readonly Status[];
  aoMudar: (statusId: string) => void;
}) {
  return (
    <select
      aria-label={`Status de ${p.tarefa.descricao}`}
      value={p.tarefa.statusId}
      onChange={(e) => p.aoMudar(e.target.value)}
      className="h-7 w-full rounded-md border border-input bg-card px-2 text-xs"
    >
      {ordenarStatus(p.status).map((s) => (
        <option key={s.id} value={s.id}>
          {s.nome}
        </option>
      ))}
    </select>
  );
}
