import type { TarefaCompleta, TarefaNaLista } from "../../api/tipos";
import { formatarData } from "../../datas";
import { NovaSubtarefa } from "../campos/nova-subtarefa";

interface Props {
  tarefa: TarefaCompleta;
  listaId: string;
  aoAbrirTarefa: (id: string) => void;
}

// abrir a subtarefa troca o painel; ela mostra as suas próprias, e assim por diante (até 7 níveis)
export function SubtarefasDaTarefa({ tarefa, listaId, aoAbrirTarefa }: Props) {
  const subtarefas = tarefa.subtarefasDiretas;
  return (
    <section aria-label="Subtarefas" className="flex flex-col gap-2">
      <h3 className="text-xs font-semibold text-texto-2">
        Subtarefas <span className="font-normal tabular-nums">{subtarefas.length}</span>
      </h3>
      {subtarefas.length === 0 ? (
        <p className="text-[13px] text-muted-foreground">Nenhuma subtarefa.</p>
      ) : (
        <ul className="rounded-lg border">
          {subtarefas.map((s) => (
            <LinhaDaSubtarefa key={s.id} subtarefa={s} aoAbrir={() => aoAbrirTarefa(s.id)} />
          ))}
        </ul>
      )}
      <NovaSubtarefa paiId={tarefa.id} listaId={listaId} />
    </section>
  );
}

function LinhaDaSubtarefa({
  subtarefa,
  aoAbrir,
}: {
  subtarefa: TarefaNaLista;
  aoAbrir: () => void;
}) {
  return (
    <li className="flex h-9 items-center gap-3 border-b px-3 text-[13px] last:border-b-0">
      <button
        type="button"
        onClick={aoAbrir}
        className="min-w-0 flex-1 truncate text-left hover:underline"
      >
        {subtarefa.descricao}
      </button>
      <span className="w-28 truncate text-texto-2">
        {subtarefa.responsavel?.nome ?? "Sem responsável"}
      </span>
      <span className="w-20 text-right text-texto-2 tabular-nums">
        {formatarData(subtarefa.prazo, false)}
      </span>
    </li>
  );
}
