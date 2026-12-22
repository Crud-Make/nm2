import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { usePainelJuridico, type PainelJuridico as Dados } from "../api/juridico";
import { diaEmSaoPaulo } from "../formatacao";
import { InformeDaEquipe } from "./informe-da-equipe";
import { ListaDeTarefas, type FiltroDaLista } from "./juridico-tarefas";
import { LembretesCard } from "./lembretes";
import { PendenciasEPrazos } from "./pendencias-e-prazos";
import { Quadro } from "./quadro";
import { RankingDaSemana } from "./ranking-da-semana";
import { SaudacaoDoPainel } from "./saudacao";

// "Ver todas as tarefas": a lista com filtro, busca, área e as ações de concluir
function TodasAsTarefas(p: { tarefas: Dados["tarefas"]; aoFechar: () => void }) {
  const [filtro, setFiltro] = useState<FiltroDaLista>("pendentes");
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => ref.current?.scrollIntoView?.({ behavior: "smooth", block: "start" }), []);
  return (
    <div ref={ref}>
      <Quadro
        titulo="Todas as tarefas"
        detalhe={`${p.tarefas.length} no total`}
        acao={
          <Button variante="contorno" className="h-8 px-3 text-xs" onClick={p.aoFechar}>
            Fechar lista
          </Button>
        }
      >
        <ListaDeTarefas tarefas={p.tarefas} filtro={filtro} aoFiltrar={setFiltro} />
      </Quadro>
    </div>
  );
}

function Corpo({ dados, admin, hoje }: { dados: Dados; admin: boolean; hoje: string }) {
  const [lista, setLista] = useState(false);
  return (
    <>
      <InformeDaEquipe admin={admin} />
      <div className="grid items-stretch gap-4 lg:grid-cols-2">
        <PendenciasEPrazos
          dados={dados}
          admin={admin}
          hoje={hoje}
          aoVerTodas={() => setLista(true)}
        />
        <RankingDaSemana />
      </div>
      {lista && <TodasAsTarefas tarefas={dados.tarefas} aoFechar={() => setLista(false)} />}
      <LembretesCard admin={admin} />
    </>
  );
}

// "Bom dia, Ana" vira cumprimento e nome, como a saudação do empresarial
function partesDaSaudacao(texto: string, frases: readonly string[]) {
  const i = texto.indexOf(", ");
  if (i < 0) return { cumprimento: texto, primeiroNome: null, frases };
  return { cumprimento: texto.slice(0, i), primeiroNome: texto.slice(i + 2), frases };
}

// ação feita no painel por peça de outra feature (concluir tarefa, criar tarefa) atualiza os números
function useAtualizarAoMudar() {
  const qc = useQueryClient();
  useEffect(
    () =>
      qc.getMutationCache().subscribe((ev) => {
        if (ev.type === "updated" && ev.action.type === "success") {
          void qc.invalidateQueries({ queryKey: ["painel", "juridico"] });
          void qc.invalidateQueries({ queryKey: ["painel", "ranking-semana"] });
          void qc.invalidateQueries({ queryKey: ["painel", "pendencias-equipe"] });
        }
      }),
    [qc],
  );
}

function Esqueletos() {
  return (
    <Carregando rotulo="Carregando o painel">
      <div className="space-y-4">
        <Esqueleto className="h-40" />
        <div className="grid gap-4 lg:grid-cols-2">
          <Esqueleto className="h-72" />
          <Esqueleto className="h-72" />
        </div>
      </div>
    </Carregando>
  );
}

export function PainelJuridico({ admin }: { admin: boolean }) {
  const consulta = usePainelJuridico();
  const [hoje] = useState(() => diaEmSaoPaulo(new Date()));
  useAtualizarAoMudar();
  return (
    <main className="h-full min-w-0 space-y-5 overflow-y-auto p-4 lg:p-6">
      <header className="flex flex-wrap items-center gap-3">
        {consulta.data !== undefined ? (
          <SaudacaoDoPainel
            saudacao={partesDaSaudacao(consulta.data.saudacao, consulta.data.frases)}
            hoje={hoje}
          />
        ) : consulta.isPending ? (
          <Esqueleto className="h-12 w-72" />
        ) : null}
        {admin && (
          <span className="ml-auto rounded-md border border-primary/40 px-2 py-0.5 text-xs text-primary">
            Visão do administrador
          </span>
        )}
      </header>
      {consulta.isPending && <Esqueletos />}
      {consulta.isError && (
        <EstadoErro
          mensagem="Não deu para carregar o painel. Confira a conexão e tente de novo."
          aoTentar={() => void consulta.refetch()}
        />
      )}
      {consulta.data !== undefined && !consulta.isError && (
        <Corpo dados={consulta.data} admin={admin} hoje={hoje} />
      )}
    </main>
  );
}
