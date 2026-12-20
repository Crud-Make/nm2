import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { usePainelJuridico, type PainelJuridico as Dados } from "../api/juridico";
import { diaEmSaoPaulo } from "../formatacao";
import { InformeDaEquipe } from "./informe-da-equipe";
import { ProximaAudienciaCard } from "./proxima-audiencia";
import { BomDiaDoCaco } from "./bom-dia";
import { ResumoDoDiaCartao } from "./resumo-do-dia";
import { SaudacaoDoPainel } from "./saudacao";
import { AbaGeral } from "./juridico-geral";
import { AbaProdutividade } from "./juridico-produtividade";
import { ListaDeTarefas, type FiltroDaLista } from "./juridico-tarefas";
import { QuadrosDaSemana } from "./semana/quadros-da-semana";

type Aba = "visao-geral" | "lista" | "produtividade";
const ABAS: [Aba, string][] = [
  ["visao-geral", "Visão Geral"],
  ["lista", "Lista"],
  ["produtividade", "Produtividade"],
];

function Abas({ aba, aoMudar }: { aba: Aba; aoMudar: (aba: Aba) => void }) {
  return (
    <div role="tablist" className="inline-flex rounded-lg border bg-muted/40 p-0.5">
      {ABAS.map(([valor, rotulo]) => (
        <Button
          key={valor}
          role="tab"
          variante={valor === aba ? "contorno" : "fantasma"}
          className="h-7 px-3 text-xs"
          aria-selected={valor === aba}
          onClick={() => aoMudar(valor)}
        >
          {rotulo}
        </Button>
      ))}
    </div>
  );
}

function Corpo({ dados, admin }: { dados: Dados; admin: boolean }) {
  const [aba, setAba] = useState<Aba>("visao-geral");
  const [filtro, setFiltro] = useState<FiltroDaLista>("todas");
  return (
    <>
      {admin && <BomDiaDoCaco />}
      <InformeDaEquipe admin={admin} />
      <QuadrosDaSemana />
      <ProximaAudienciaCard />
      {!admin && <ResumoDoDiaCartao />}
      <Abas aba={aba} aoMudar={setAba} />
      {aba === "visao-geral" && (
        <AbaGeral
          dados={dados}
          admin={admin}
          irParaLista={(f) => {
            setFiltro(f);
            setAba("lista");
          }}
        />
      )}
      {aba === "lista" && (
        <ListaDeTarefas tarefas={dados.tarefas} filtro={filtro} aoFiltrar={setFiltro} />
      )}
      {aba === "produtividade" && <AbaProdutividade dados={dados.produtividade} admin={admin} />}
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
          void qc.invalidateQueries({ queryKey: ["painel", "semana"] });
        }
      }),
    [qc],
  );
}

export function PainelJuridico({ admin }: { admin: boolean }) {
  const consulta = usePainelJuridico();
  const [hoje] = useState(() => diaEmSaoPaulo(new Date()));
  useAtualizarAoMudar();
  return (
    <main className="h-full min-w-0 space-y-5 overflow-y-auto p-4">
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
          <span className="rounded-md border border-primary/40 px-2 py-0.5 text-xs text-primary">
            Visão do administrador
          </span>
        )}
      </header>
      {consulta.isPending && (
        <Carregando rotulo="Carregando o painel">
          <div className="grid gap-4 sm:grid-cols-3">
            <Esqueleto className="h-24" />
            <Esqueleto className="h-24" />
            <Esqueleto className="h-24" />
          </div>
        </Carregando>
      )}
      {consulta.isError && (
        <EstadoErro
          mensagem="Não deu para carregar o painel. Confira a conexão e tente de novo."
          aoTentar={() => void consulta.refetch()}
        />
      )}
      {consulta.data !== undefined && !consulta.isError && (
        <Corpo dados={consulta.data} admin={admin} />
      )}
    </main>
  );
}
