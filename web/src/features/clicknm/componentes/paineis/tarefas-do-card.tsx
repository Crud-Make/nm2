import { EstadoVazio } from "@/ui/estado";

import type { DadosCard } from "../../api/paineis";
import { formatarData } from "../../datas";

interface Props {
  dados: Extract<DadosCard, { tipo: "tarefas" }>;
  aoAbrirTarefa: (id: string) => void;
}

// clicar na tarefa abre o painel dela, como na Lista
export function TarefasDoCard({ dados, aoAbrirTarefa }: Props) {
  if (dados.tarefas.length === 0) return <EstadoVazio titulo="Nenhuma tarefa neste recorte" />;
  const alem = dados.total - dados.tarefas.length;
  return (
    <div className="flex flex-col">
      <ul className="flex flex-col divide-y">
        {dados.tarefas.map((t) => (
          <li key={t.id}>
            <button
              type="button"
              onClick={() => aoAbrirTarefa(t.id)}
              className="flex w-full items-center gap-2 rounded-sm px-1 py-1.5 text-left text-[13px] hover:bg-pairar"
            >
              <span className="min-w-0 flex-1 truncate">{t.descricao}</span>
              {t.responsavel && (
                <span className="max-w-32 truncate text-xs text-muted-foreground">
                  {t.responsavel.nome}
                </span>
              )}
              <span className="w-20 shrink-0 text-right text-xs text-texto-2 tabular-nums">
                {t.prazo === undefined ? "" : formatarData(t.prazo, false)}
              </span>
            </button>
          </li>
        ))}
      </ul>
      {alem > 0 && (
        <p className="px-1 pt-1.5 text-xs text-muted-foreground">
          e mais {alem} {alem === 1 ? "tarefa" : "tarefas"}
        </p>
      )}
    </div>
  );
}
