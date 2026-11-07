import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import {
  useExecucoes,
  type Automacao,
  type Execucao,
  type FiltroDeExecucoes,
  type Resultado,
} from "../api/automacoes";
import { dataEHora, opcoesDe, RESULTADOS } from "../rotulos";
import { Escolha } from "./campo";

const TOM: Record<Resultado, string> = {
  sucesso: "text-canal-acento",
  parcial: "text-atencao",
  falhou: "text-destructive",
  aguardando_horario: "text-muted-foreground",
  pulada: "text-muted-foreground",
};

export function Atividade({ regras }: { regras: Automacao[] }) {
  const [filtro, setFiltro] = useState<FiltroDeExecucoes>({});
  const consulta = useExecucoes(filtro);
  return (
    <section aria-label="Atividade" className="space-y-3">
      <h2 className="font-semibold">Atividade</h2>
      <Filtros regras={regras} filtro={filtro} aoMudar={setFiltro} />
      {consulta.isPending ? (
        <Carregando rotulo="Lendo a atividade">
          <Esqueleto className="h-24 w-full" />
        </Carregando>
      ) : consulta.isError ? (
        <EstadoErro
          mensagem="Não foi possível ler a atividade das regras."
          aoTentar={() => void consulta.refetch()}
        />
      ) : consulta.data.pages[0]?.itens.length === 0 ? (
        <EstadoVazio titulo="Nenhuma execução com esse filtro" />
      ) : (
        <ListaDeExecucoes consulta={consulta} />
      )}
    </section>
  );
}

interface PropsDosFiltros {
  regras: Automacao[];
  filtro: FiltroDeExecucoes;
  aoMudar: (f: FiltroDeExecucoes) => void;
}

function Filtros({ regras, filtro, aoMudar }: PropsDosFiltros) {
  return (
    <div className="flex flex-wrap gap-2">
      <div className="w-60">
        <Escolha
          id="atividade-regra"
          rotulo="Filtrar por regra"
          valor={filtro.regraId ?? "todas"}
          opcoes={[["todas", "Todas as regras"], ...regras.map((r) => [r.id, r.nome] as const)]}
          aoMudar={(v) => aoMudar({ ...filtro, regraId: v === "todas" ? undefined : v })}
        />
      </div>
      <div className="w-48">
        <Escolha
          id="atividade-resultado"
          rotulo="Filtrar por resultado"
          valor={filtro.resultado ?? "todos"}
          opcoes={[["todos", "Todos os resultados"], ...opcoesDe(RESULTADOS)]}
          aoMudar={(v) => aoMudar({ ...filtro, resultado: v === "todos" ? undefined : v })}
        />
      </div>
    </div>
  );
}

function ListaDeExecucoes({
  consulta,
}: {
  consulta: ReturnType<typeof useExecucoes> & { isSuccess: true };
}) {
  return (
    <>
      <ul className="divide-y border-y text-sm">
        {consulta.data.pages.flatMap((p) => p.itens.map((e) => <Linha key={e.id} execucao={e} />))}
      </ul>
      {consulta.hasNextPage && (
        <Button
          variante="contorno"
          disabled={consulta.isFetchingNextPage}
          onClick={() => void consulta.fetchNextPage()}
        >
          Ver execuções anteriores
        </Button>
      )}
    </>
  );
}

function Linha({ execucao: e }: { execucao: Execucao }) {
  return (
    <li className="space-y-1 py-2">
      <div className="flex flex-wrap items-baseline gap-x-4 gap-y-1">
        <span className="text-muted-foreground tabular-nums">{dataEHora(e.criadaEm)}</span>
        <span className="font-medium">{e.regraNome}</span>
        <span className={`font-medium ${TOM[e.resultado]}`}>{RESULTADOS[e.resultado]}</span>
        {e.aguardarAte !== undefined && (
          <span className="text-muted-foreground tabular-nums">
            sai em {dataEHora(e.aguardarAte)}
          </span>
        )}
        {e.conversaId !== undefined && (
          <a
            href={`/caixa?conversa=${e.conversaId}`}
            className="font-medium text-canal-acento hover:underline"
          >
            Abrir conversa
          </a>
        )}
        {e.tarefaId !== undefined && (
          <a
            href={`/clicknm/tarefas/${e.tarefaId}`}
            className="font-medium text-canal-acento hover:underline"
          >
            Abrir tarefa
          </a>
        )}
      </div>
      <ul className="space-y-0.5 pl-4 text-muted-foreground">
        {e.acoes.map((a, i) => (
          <li key={i} className={a.status === "falhou" ? "text-destructive" : undefined}>
            {a.frase}
          </li>
        ))}
      </ul>
    </li>
  );
}
