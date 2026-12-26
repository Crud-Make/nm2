import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { usePainelJuridico, type PainelJuridico as Dados } from "../api/juridico";
import { usePendenciasDaEquipe } from "../api/pendencias-equipe";
import { diaEmSaoPaulo } from "../formatacao";
import { NovaTarefa, TodasAsTarefas } from "./acoes-das-tarefas";
import { Icone } from "./icones";
import { InformeDaEquipe } from "./informe-da-equipe";
import { LembretesCard } from "./lembretes";
import { MinhasPendencias } from "./minhas-pendencias";
import { montarCartoes, numeros, type Filtro } from "./minhas-pendencias-modelo";
import { NumerosDoDia } from "./numeros-do-dia";
import { RankingEmPodio } from "./ranking-em-podio";
import { SaudacaoDoPainel } from "./saudacao";

// spec 097: a resposta traz sempre só a pessoa logada, admin também
function usePessoais(dados: Dados) {
  const consulta = usePendenciasDaEquipe();
  const minhas = consulta.data?.pessoas[0];
  const cartoes = useMemo(
    () => montarCartoes(minhas?.itens ?? [], dados.audienciasHoje),
    [minhas, dados.audienciasHoje],
  );
  const estado = {
    carregando: consulta.isPending,
    erro: consulta.isError,
    aoTentar: () => void consulta.refetch(),
  };
  return { cartoes, estado, numeros: numeros(minhas, cartoes) };
}

function Corpo({ dados, admin, hoje }: { dados: Dados; admin: boolean; hoje: string }) {
  const [lista, setLista] = useState(false);
  const [filtro, setFiltro] = useState<Filtro>("todas");
  const { cartoes, estado, numeros: n } = usePessoais(dados);
  const acoes = (
    <>
      <NovaTarefa />
      <Button variante="fantasma" className="h-7 px-2.5 text-xs" onClick={() => setLista(true)}>
        Ver todas as tarefas ({dados.tarefas.length})
        <Icone nome="seta" className="size-3.5" />
      </Button>
    </>
  );
  return (
    <>
      <InformeDaEquipe admin={admin} />
      <NumerosDoDia
        numeros={n}
        carregando={estado.carregando}
        filtro={filtro}
        aoFiltrar={setFiltro}
      />
      <MinhasPendencias
        cartoes={cartoes}
        estado={estado}
        filtro={filtro}
        aoFiltrar={setFiltro}
        hoje={hoje}
        acoes={acoes}
      />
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
      <div className="space-y-3">
        <Esqueleto className="h-32" />
        <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
          {[0, 1, 2, 3].map((i) => (
            <Esqueleto key={i} className="h-[72px]" />
          ))}
        </div>
        <Esqueleto className="h-56" />
      </div>
    </Carregando>
  );
}

const SELO_ADMIN = (
  <span className="rounded-md border border-primary/40 px-1.5 py-px text-[11px] font-medium text-primary">
    Visão do administrador
  </span>
);

function Topo({
  dados,
  admin,
  hoje,
  pendente,
}: {
  dados?: Dados;
  admin: boolean;
  hoje: string;
  pendente: boolean;
}) {
  return (
    <header className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      {dados !== undefined ? (
        <SaudacaoDoPainel
          saudacao={partesDaSaudacao(dados.saudacao, dados.frases)}
          hoje={hoje}
          selo={admin ? SELO_ADMIN : undefined}
        />
      ) : pendente ? (
        <Esqueleto className="h-12 w-72" />
      ) : (
        <span />
      )}
      <RankingEmPodio />
    </header>
  );
}

export function PainelJuridico({ admin }: { admin: boolean }) {
  const consulta = usePainelJuridico();
  const [hoje] = useState(() => diaEmSaoPaulo(new Date()));
  useAtualizarAoMudar();
  return (
    <main className="h-full min-w-0 space-y-3 overflow-y-auto px-4 pt-3 pb-4">
      <Topo dados={consulta.data} admin={admin} hoje={hoje} pendente={consulta.isPending} />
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
