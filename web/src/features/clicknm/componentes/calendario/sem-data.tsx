import { Esqueleto } from "@/ui/estado";

import { useTarefasSemData } from "../../api/calendario";
import type { ConfigVisualizacao, DonoVisualizacao } from "../../api/visualizacoes";
import type { Arraste } from "./semana-do-calendario";

interface Props {
  dono: DonoVisualizacao;
  config: ConfigVisualizacao;
  arraste: Arraste;
  aoAbrir: (id: string) => void;
}

// ao lado da grade: arrastar uma daqui para um dia dá o prazo a ela
export function SemData({ dono, config, arraste, aoAbrir }: Props) {
  const consulta = useTarefasSemData(dono, config);
  return (
    <aside aria-label="Sem data" className="flex w-56 shrink-0 flex-col gap-1 border-l pl-3">
      <h3 className="text-xs font-medium text-texto-2">
        Sem data
        {consulta.isSuccess && <span className="ml-1 tabular-nums">{consulta.data.length}</span>}
      </h3>
      <Conteudo consulta={consulta} arraste={arraste} aoAbrir={aoAbrir} />
    </aside>
  );
}

function Conteudo(
  p: Omit<Props, "dono" | "config"> & {
    consulta: ReturnType<typeof useTarefasSemData>;
  },
) {
  const { consulta } = p;
  if (consulta.isPending) return <Esqueleto className="h-24" />;
  if (consulta.isError) {
    return (
      <p className="text-xs text-destructive">Não foi possível carregar as tarefas sem data.</p>
    );
  }
  if (consulta.data.length === 0) {
    return <p className="text-xs text-muted-foreground">Toda tarefa daqui tem data.</p>;
  }
  return (
    <ul className="flex flex-col gap-1">
      {consulta.data.map((t) => (
        <li key={t.id}>
          <button
            type="button"
            draggable
            aria-label={`Abrir ${t.descricao}`}
            onClick={() => p.aoAbrir(t.id)}
            onDragStart={p.arraste.pegar(t)}
            onDragEnd={p.arraste.largar}
            className="w-full truncate rounded border bg-card px-2 py-1 text-left text-xs hover:bg-pairar"
          >
            {t.descricao}
          </button>
        </li>
      ))}
    </ul>
  );
}
