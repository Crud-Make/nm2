import { cn } from "cn";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import type { Tarefa } from "../api/abas";
import {
  agruparPorPai,
  useTodasAsTarefasDaPasta,
} from "../api/tarefas-da-pasta";
import { dataCurta, dataEHora } from "./formatos";
import { primeiraLinha } from "./resumo-360";

const STATUS: Record<Tarefa["status"], string> = {
  pendente: "Pendente",
  em_andamento: "Em andamento",
  concluida: "Concluída",
};

// aba Tarefas (spec 096): todas as tarefas do cliente, inclusive as importadas do ClickUp sem prazo
export function AbaTarefas({ pastaId }: { pastaId: string }) {
  const consulta = useTodasAsTarefasDaPasta(pastaId);
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Carregando tarefas">
        <Esqueleto className="h-24" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar as tarefas do cliente. Tente de novo."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  const tarefas = consulta.data.pages.flatMap((p) => p.itens);
  if (tarefas.length === 0) {
    return (
      <EstadoVazio titulo="Nenhuma tarefa ligada a este cliente.">
        As tarefas importadas do ClickUp aparecem aqui quando a importação
        identifica o cliente.
      </EstadoVazio>
    );
  }
  return (
    <section aria-label="Tarefas do cliente" className="space-y-3">
      <Lista tarefas={tarefas} />
      <Rodape
        lidas={tarefas.length}
        total={consulta.data.pages.at(-1)?.total ?? tarefas.length}
        consulta={consulta}
      />
    </section>
  );
}

function Lista({ tarefas }: { tarefas: Tarefa[] }) {
  return (
    <ul className="divide-y rounded-md border">
      {agruparPorPai(tarefas).map(({ tarefa, filhas }) => (
        <li key={tarefa.id}>
          <Linha tarefa={tarefa} />
          {filhas.length > 0 && (
            <ul aria-label="Subtarefas" className="divide-y border-t pl-6">
              {filhas.map((f) => (
                <li key={f.id}>
                  <Linha tarefa={f} />
                </li>
              ))}
            </ul>
          )}
        </li>
      ))}
    </ul>
  );
}

type Consulta = ReturnType<typeof useTodasAsTarefasDaPasta>;

function Rodape({
  lidas,
  total,
  consulta,
}: {
  lidas: number;
  total: number;
  consulta: Consulta;
}) {
  return (
    <>
      <div className="flex items-center justify-between gap-3 text-xs text-muted-foreground">
        <span className="tabular-nums">
          {lidas} de {total} {total === 1 ? "tarefa" : "tarefas"}
        </span>
        {consulta.hasNextPage && (
          <Button
            variante="contorno"
            className="h-8"
            disabled={consulta.isFetchingNextPage}
            onClick={() => void consulta.fetchNextPage()}
          >
            {consulta.isFetchingNextPage ? "Carregando…" : "Carregar mais tarefas"}
          </Button>
        )}
      </div>
      {consulta.isFetchNextPageError && (
        <p role="alert" className="text-xs text-destructive">
          Não foi possível carregar a próxima página. Tente de novo.
        </p>
      )}
    </>
  );
}

// prazoComHora falso = vale o dia todo: só a data
function entrega(t: Tarefa) {
  if (t.prazo === undefined) return "Sem prazo";
  return `Entrega ${t.prazoComHora === false ? dataCurta(t.prazo) : dataEHora(t.prazo)}`;
}

// abre a ficha da tarefa no ClickNM pela rota, sem importar a feature (AGENTS.md)
function Linha({ tarefa: t }: { tarefa: Tarefa }) {
  const fechada = t.status === "concluida";
  return (
    <a
      href={`/clicknm/tarefas/${t.id}`}
      className={cn(
        "flex flex-wrap items-center gap-x-3 gap-y-1 px-4 py-2.5 text-sm hover:bg-pairar",
        fechada && "text-muted-foreground",
      )}
    >
      <span className="min-w-0 flex-1 truncate font-medium">
        {primeiraLinha(t.descricao)}
      </span>
      {t.subtarefas !== undefined && t.subtarefas.total > 0 && (
        <span className="text-xs text-muted-foreground tabular-nums">
          {t.subtarefas.fechadas}/{t.subtarefas.total} subtarefas
        </span>
      )}
      <span className="w-24 shrink-0 text-xs tabular-nums">
        Criada {dataCurta(t.criadaEm)}
      </span>
      <span
        className={cn(
          "w-32 shrink-0 text-xs tabular-nums",
          t.fatal && !fechada && "font-medium text-destructive",
        )}
      >
        {entrega(t)}
      </span>
      <span className="w-24 shrink-0 text-right text-xs text-muted-foreground">
        {STATUS[t.status]}
      </span>
    </a>
  );
}
