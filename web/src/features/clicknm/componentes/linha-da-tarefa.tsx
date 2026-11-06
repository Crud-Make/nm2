import { cn } from "cn";

import type { Status, TarefaNaLista } from "../api/tipos";
import { ordenarStatus } from "../regras";

const DATA = new Intl.DateTimeFormat("pt-BR", { timeZone: "America/Sao_Paulo" });

interface Props {
  tarefa: TarefaNaLista;
  status: readonly Status[];
  aberta: boolean;
  selecionada: boolean;
  aoSelecionar: () => void;
  aoMudarStatus: (statusId: string) => void;
  aoAbrir: () => void;
}

export function LinhaDaTarefa({ tarefa, status, aoMudarStatus, aoAbrir, ...p }: Props) {
  return (
    <li
      aria-current={p.aberta ? "true" : undefined}
      className={cn(
        "flex h-10 items-center gap-3 border-b px-3 text-[13px] last:border-b-0",
        p.aberta && "bg-muted",
      )}
    >
      <input
        type="checkbox"
        aria-label={`Selecionar ${tarefa.descricao}`}
        checked={p.selecionada}
        onChange={p.aoSelecionar}
      />
      <button
        type="button"
        onClick={aoAbrir}
        className="min-w-0 flex-1 truncate text-left hover:underline"
      >
        {tarefa.descricao}
      </button>
      {tarefa.fatal && <span className="text-xs font-medium text-destructive">Prazo fatal</span>}
      <span className="w-32 truncate text-texto-2">
        {tarefa.responsavel?.nome ?? "Sem responsável"}
      </span>
      <span className="w-20 text-right text-texto-2 tabular-nums">
        {tarefa.prazo === undefined ? "—" : DATA.format(new Date(tarefa.prazo))}
      </span>
      <SeletorDeStatus tarefa={tarefa} status={status} aoMudar={aoMudarStatus} />
    </li>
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
      className="h-7 w-36 rounded-md border border-input bg-card px-2 text-xs"
    >
      {ordenarStatus(p.status).map((s) => (
        <option key={s.id} value={s.id}>
          {s.nome}
        </option>
      ))}
    </select>
  );
}
