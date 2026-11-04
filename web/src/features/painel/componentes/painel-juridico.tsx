import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { usePainelJuridico, type PainelJuridico as Dados } from "../api/juridico";
import {
  Audiencias,
  Avisos,
  PrazosFatais,
  ProcessosParados,
  Produtividade,
} from "./juridico-blocos";
import { LembretesCard } from "./lembretes";

type Aba = "geral" | "produtividade";

function Abas({ aba, aoMudar }: { aba: Aba; aoMudar: (aba: Aba) => void }) {
  const opcoes: [Aba, string][] = [
    ["geral", "Visão geral"],
    ["produtividade", "Produtividade"],
  ];
  return (
    <div role="group" aria-label="Aba" className="inline-flex rounded-lg border bg-muted/40 p-0.5">
      {opcoes.map(([valor, rotulo]) => (
        <Button
          key={valor}
          variante={valor === aba ? "contorno" : "fantasma"}
          className="h-7 px-3 text-xs"
          aria-pressed={valor === aba}
          onClick={() => aoMudar(valor)}
        >
          {rotulo}
        </Button>
      ))}
    </div>
  );
}

function Geral({ dados, admin }: { dados: Dados; admin: boolean }) {
  return (
    <>
      <div className="grid gap-4 lg:grid-cols-2">
        <PrazosFatais dados={dados} />
        <Audiencias dados={dados} />
      </div>
      <div className="grid gap-4 lg:grid-cols-2">
        <Avisos total={dados.avisosAbertos} />
        {dados.processosParados !== undefined && (
          <ProcessosParados parados={dados.processosParados} />
        )}
      </div>
      <LembretesCard admin={admin} />
    </>
  );
}

export function PainelJuridico({ admin }: { admin: boolean }) {
  const consulta = usePainelJuridico();
  const [aba, setAba] = useState<Aba>("geral");
  const produtividade = consulta.data?.produtividade;
  return (
    <main className="h-full min-w-0 space-y-5 overflow-y-auto p-4">
      <header className="flex flex-wrap items-center justify-between gap-3">
        {consulta.data !== undefined ? (
          <h1 className="text-3xl font-light tracking-tight">{consulta.data.saudacao}</h1>
        ) : consulta.isPending ? (
          <Esqueleto className="h-12 w-72" />
        ) : null}
        {produtividade !== undefined && <Abas aba={aba} aoMudar={setAba} />}
      </header>
      {consulta.isPending && (
        <Carregando rotulo="Carregando o painel">
          <div className="grid gap-4 lg:grid-cols-2">
            <Esqueleto className="h-40" />
            <Esqueleto className="h-40" />
          </div>
        </Carregando>
      )}
      {consulta.isError && (
        <EstadoErro
          mensagem="Não deu para carregar o painel. Confira a conexão e tente de novo."
          aoTentar={() => void consulta.refetch()}
        />
      )}
      {consulta.data !== undefined &&
        !consulta.isError &&
        (aba === "produtividade" && produtividade !== undefined ? (
          <Produtividade dados={produtividade} />
        ) : (
          <Geral dados={consulta.data} admin={admin} />
        ))}
    </main>
  );
}
