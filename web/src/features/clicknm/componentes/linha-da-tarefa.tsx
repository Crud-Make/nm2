import type { Status, TarefaNaLista } from "../api/tipos";
import { ordenarStatus } from "../regras";

const DATA = new Intl.DateTimeFormat("pt-BR", { timeZone: "America/Sao_Paulo" });

interface Props {
  tarefa: TarefaNaLista;
  status: readonly Status[];
  aoMudarStatus: (statusId: string) => void;
  aoAbrir: () => void;
}

export function LinhaDaTarefa({ tarefa, status, aoMudarStatus, aoAbrir }: Props) {
  return (
    <li className="flex h-10 items-center gap-3 border-b px-3 text-[13px] last:border-b-0">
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
      <select
        aria-label={`Status de ${tarefa.descricao}`}
        value={tarefa.statusId}
        onChange={(e) => aoMudarStatus(e.target.value)}
        className="h-7 w-36 rounded-md border border-input bg-card px-2 text-xs"
      >
        {ordenarStatus(status).map((s) => (
          <option key={s.id} value={s.id}>
            {s.nome}
          </option>
        ))}
      </select>
    </li>
  );
}
