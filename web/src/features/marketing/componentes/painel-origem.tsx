import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { GRUPOS, PERIODOS, useOrigem, type Dias, type Origem } from "../api/origem";

function Periodo(p: { atual: Dias; aoEscolher: (dias: Dias) => void }) {
  return (
    <div role="group" aria-label="Período" className="flex flex-wrap gap-1">
      {PERIODOS.map((periodo) => (
        <button
          key={periodo.dias}
          type="button"
          aria-pressed={p.atual === periodo.dias}
          onClick={() => p.aoEscolher(periodo.dias)}
          className={`rounded-md border px-2 py-1 text-xs ${p.atual === periodo.dias ? "border-canal-acento bg-canal-acento-suave font-medium" : "border-transparent text-muted-foreground"}`}
        >
          {periodo.rotulo}
        </button>
      ))}
    </div>
  );
}

function PontoCego(p: { origem: Origem; aoRegistrar: () => void }) {
  if (p.origem.chegouDireto === 0) return null;
  return (
    <div className="space-y-1.5 rounded-md border border-atencao/40 bg-atencao-fundo p-3">
      <p className="text-sm font-medium">
        {p.origem.chegouDireto} de {p.origem.total} pessoas chegaram sem que se saiba por onde
        souberam do escritório.
      </p>
      <ul className="list-disc space-y-1 pl-5 text-xs text-muted-foreground">
        <li>
          Quando a pessoa contar quem indicou, registre a indicação.{" "}
          <Button variante="contorno" className="ml-1 h-6 px-2 text-xs" onClick={p.aoRegistrar}>
            Registrar indicação
          </Button>
        </li>
        <li>Use um link rastreável em cada publicação para saber qual trouxe a pessoa.</li>
      </ul>
    </div>
  );
}

type Detalhe = Origem["grupos"][number]["detalhes"][number];

// indicador que é contato abre o painel dele; nome livre e fonte não abrem (spec 037-C)
function NomeDoDetalhe(p: { d: Detalhe; aoAbrir?: (contatoId: string) => void }) {
  const { aoAbrir } = p;
  const id = p.d.contatoId;
  if (aoAbrir === undefined || id === undefined)
    return <span className="truncate">{p.d.nome}</span>;
  return (
    <button
      type="button"
      onClick={() => aoAbrir(id)}
      className="truncate text-left underline-offset-2 hover:underline"
    >
      {p.d.nome}
    </button>
  );
}

function Grupo(p: { grupo: Origem["grupos"][number]; aoAbrir?: (contatoId: string) => void }) {
  const { grupo } = p;
  return (
    <li className="rounded-md border px-3 py-2">
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <p className="text-sm font-medium">{GRUPOS[grupo.grupo]}</p>
        <p className="text-xs text-muted-foreground tabular-nums">
          <span className="text-sm font-semibold text-foreground">{grupo.contatos}</span> contatos ·{" "}
          {grupo.fecharam} fecharam ·{" "}
          <span className={grupo.paradosLeadNovo > 0 ? "font-medium text-atencao" : undefined}>
            {grupo.paradosLeadNovo} parados em Lead novo
          </span>
        </p>
      </div>
      {grupo.grupo === "direto" ? (
        <p className="mt-1 text-xs text-muted-foreground">mandou mensagem no número</p>
      ) : (
        <ul className="mt-1 space-y-0.5 text-xs text-muted-foreground">
          {grupo.detalhes.map((d) => (
            <li key={`${d.contatoId ?? ""}-${d.nome}`} className="flex justify-between gap-2">
              <NomeDoDetalhe d={d} aoAbrir={p.aoAbrir} />
              <span className="tabular-nums">{d.contatos}</span>
            </li>
          ))}
        </ul>
      )}
    </li>
  );
}

export function PainelOrigem(p: {
  aoRegistrar: () => void;
  aoAbrirContato?: (contatoId: string) => void;
}) {
  const { aoRegistrar } = p;
  const [dias, setDias] = useState<Dias>(90);
  const origem = useOrigem(dias);
  return (
    <section className="space-y-2">
      <Periodo atual={dias} aoEscolher={setDias} />
      {origem.isPending ? (
        <Carregando rotulo="Carregando origem dos contatos">
          <div className="space-y-2">
            <Esqueleto className="h-16 w-full" />
            <Esqueleto className="h-16 w-full" />
          </div>
        </Carregando>
      ) : origem.isError ? (
        <EstadoErro
          mensagem="Não foi possível ler de onde vêm os contatos."
          aoTentar={() => void origem.refetch()}
        />
      ) : origem.data.total === 0 ? (
        <EstadoVazio titulo="Nenhum contato novo neste período." />
      ) : (
        <>
          <PontoCego origem={origem.data} aoRegistrar={aoRegistrar} />
          <ul className="grid gap-2 lg:grid-cols-2">
            {origem.data.grupos.map((g) => (
              <Grupo key={g.grupo} grupo={g} aoAbrir={p.aoAbrirContato} />
            ))}
          </ul>
        </>
      )}
    </section>
  );
}
