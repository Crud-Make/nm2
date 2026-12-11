import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { usePainelJuridico, type PainelJuridico as Dados } from "../api/juridico";
import { ProximaAudiencia } from "./juridico-blocos";
import { MiniAgenda } from "./extras";
import { ResumoDoDiaCartao } from "./resumo-do-dia";
import { AbaGeral } from "./juridico-geral";
import { AbaProdutividade } from "./juridico-produtividade";
import { ListaDeTarefas, type FiltroDaLista } from "./juridico-tarefas";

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
      <ProximaAudiencia dados={dados} />
      <ResumoDoDiaCartao />
      <MiniAgenda />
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

export function PainelJuridico({ admin }: { admin: boolean }) {
  const consulta = usePainelJuridico();
  return (
    <main className="h-full min-w-0 space-y-5 overflow-y-auto p-4">
      <header className="flex flex-wrap items-center gap-3">
        {consulta.data !== undefined ? (
          <h1 className="text-3xl font-light tracking-tight">{consulta.data.saudacao}</h1>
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
