import { cn } from "cn";
import type { ReactNode } from "react";

import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useTarefasDaPasta, type Tarefa } from "../api/abas";
import { useAudienciasDaPasta, useRotuloDaAudiencia } from "../api/agenda";
import { dataEHora } from "./formatos";
import { primeiraLinha } from "./resumo-360";

const STATUS: Record<Tarefa["status"], string> = {
  pendente: "Pendente",
  em_andamento: "Em andamento",
  concluida: "Concluída",
};

// aba Agenda (031:232, spec 067 item 17): audiências futuras e tarefas com prazo do cliente
export function AbaAgenda({
  pastaId,
  aoAbrirAudiencia,
}: {
  pastaId: string;
  aoAbrirAudiencia: (id: string) => void;
}) {
  return (
    <div className="grid gap-6 lg:grid-cols-2">
      <Audiencias pastaId={pastaId} aoAbrir={aoAbrirAudiencia} />
      <Tarefas pastaId={pastaId} />
    </div>
  );
}

function Secao({ titulo, children }: { titulo: string; children: ReactNode }) {
  return (
    <section aria-label={titulo} className="space-y-2">
      <h2 className="text-sm font-semibold">{titulo}</h2>
      {children}
    </section>
  );
}

const ESQUELETO = (
  <Carregando rotulo="Carregando agenda">
    <Esqueleto className="h-24" />
  </Carregando>
);

function Audiencias({
  pastaId,
  aoAbrir,
}: {
  pastaId: string;
  aoAbrir: (id: string) => void;
}) {
  const audiencias = useAudienciasDaPasta(pastaId);
  const rotulo = useRotuloDaAudiencia();
  return (
    <Secao titulo="Audiências">
      {audiencias.isPending ? (
        ESQUELETO
      ) : audiencias.isError ? (
        <EstadoErro
          mensagem="Não foi possível carregar as audiências. Tente de novo."
          aoTentar={() => void audiencias.refetch()}
        />
      ) : audiencias.data.length === 0 ? (
        <p className="text-sm text-muted-foreground">
          Nenhuma audiência marcada.
        </p>
      ) : (
        <ul className="divide-y rounded-md border">
          {audiencias.data.map((a) => (
            <li key={a.id}>
              <button
                type="button"
                onClick={() => aoAbrir(a.id)}
                className="flex w-full items-center gap-3 px-4 py-2.5 text-left text-sm hover:bg-pairar"
              >
                <span className="w-32 shrink-0 text-xs tabular-nums">
                  {dataEHora(a.dataHora)}
                </span>
                <span className="min-w-0 flex-1 truncate font-medium">
                  {rotulo(a.tipo)}
                </span>
                {a.numeroProcesso !== undefined && (
                  <span className="hidden text-xs text-muted-foreground tabular-nums sm:block">
                    {a.numeroProcesso}
                  </span>
                )}
              </button>
            </li>
          ))}
        </ul>
      )}
    </Secao>
  );
}

function Tarefas({ pastaId }: { pastaId: string }) {
  const tarefas = useTarefasDaPasta(pastaId);
  const comPrazo = (tarefas.data ?? []).filter(
    (t): t is Tarefa & { prazo: string } => t.prazo !== undefined,
  );
  return (
    <Secao titulo="Tarefas">
      {tarefas.isPending ? (
        ESQUELETO
      ) : tarefas.isError ? (
        <EstadoErro
          mensagem="Não foi possível carregar as tarefas. Tente de novo."
          aoTentar={() => void tarefas.refetch()}
        />
      ) : comPrazo.length === 0 ? (
        <p className="text-sm text-muted-foreground">
          Nenhuma tarefa com prazo.
        </p>
      ) : (
        <ul className="divide-y rounded-md border">
          {comPrazo.map((t) => (
            <li
              key={t.id}
              className={cn(
                "flex items-center gap-3 px-4 py-2.5 text-sm",
                t.status === "concluida" && "text-muted-foreground",
              )}
            >
              <span
                className={cn(
                  "w-32 shrink-0 text-xs tabular-nums",
                  t.fatal &&
                    t.status !== "concluida" &&
                    "font-medium text-destructive",
                )}
              >
                {dataEHora(t.prazo)}
              </span>
              <span className="min-w-0 flex-1 truncate">
                {primeiraLinha(t.descricao)}
              </span>
              <span className="shrink-0 text-xs text-muted-foreground">
                {STATUS[t.status]}
              </span>
            </li>
          ))}
        </ul>
      )}
    </Secao>
  );
}
