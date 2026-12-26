import { useState } from "react";

import { AbaDoLote } from "./aba-do-lote";
import { AvisoDeTerceiros } from "./aviso-de-terceiros";
import { ListaDeMinutas } from "./lista-de-minutas";
import { MeuEstilo } from "./meu-estilo";
import { ModelosDePeca } from "./modelos-de-peca";
import { Orientacoes } from "./orientacoes";
import { PerfisDeEscrita } from "./perfis-de-escrita";
import { RevisarPeca } from "./revisar-peca";
import { TelaDaBiblioteca } from "./tela-da-biblioteca";
import { TelaDePrompts } from "./tela-de-prompts";
import { TelaDeTeses } from "./tela-de-teses";
import { TelaDoLote } from "./tela-do-lote";
import { TelaDoPainel } from "./tela-do-painel";
import { Timbrado } from "./timbrado";

interface Props {
  admin: boolean;
  // gestor e admin criam e mudam prompt do escritório
  gestor: boolean;
  aoAbrir: (minutaId: string) => void;
}

// tela do menu Jurídico: minutas, estilo, orientações, modelos e timbrado; lote, perfis, revisão,
// Biblioteca, prompts e painel de uso em abas
type Aba =
  | "minutas"
  | "lote"
  | "perfis"
  | "revisar"
  | "biblioteca"
  | "prompts"
  | "teses"
  | "painel";

function Abas({ atual, aoMudar }: { atual: Aba; aoMudar: (aba: Aba) => void }) {
  const abas: { aba: Aba; rotulo: string }[] = [
    { aba: "minutas", rotulo: "Minutas" },
    { aba: "lote", rotulo: "Lote" },
    { aba: "perfis", rotulo: "Perfis de escrita" },
    { aba: "revisar", rotulo: "Revisar peça" },
    { aba: "biblioteca", rotulo: "Biblioteca" },
    { aba: "prompts", rotulo: "Prompts" },
    { aba: "teses", rotulo: "Teses" },
    { aba: "painel", rotulo: "Painel" },
  ];
  return (
    <div role="tablist" className="flex gap-4 overflow-x-auto border-b border-border">
      {abas.map(({ aba, rotulo }) => (
        <button
          key={aba}
          type="button"
          role="tab"
          aria-selected={atual === aba}
          className={
            atual === aba
              ? "-mb-px border-b-2 border-foreground pb-1.5 text-sm font-medium"
              : "pb-1.5 text-sm text-texto-2 hover:text-foreground"
          }
          onClick={() => aoMudar(aba)}
        >
          {rotulo}
        </button>
      ))}
    </div>
  );
}

export function TelaDoMinutoNM({ admin, gestor, aoAbrir }: Props) {
  const [loteId, setLoteId] = useState<string | null>(null);
  const [aba, setAba] = useState<Aba>("minutas");
  if (loteId !== null) {
    return (
      <main className="max-w-7xl px-4 pt-3 pb-4">
        <TelaDoLote loteId={loteId} aoAbrir={aoAbrir} aoVoltar={() => setLoteId(null)} />
      </main>
    );
  }
  return (
    <main className="max-w-7xl space-y-3 px-4 pt-3 pb-4">
      <section aria-labelledby="titulo-minutas" className="space-y-2">
        <h1 id="titulo-minutas" className="text-xl font-semibold">
          MinutoNM
        </h1>
        <Abas atual={aba} aoMudar={setAba} />
      </section>
      {aba === "minutas" && <Minutas admin={admin} aoAbrir={aoAbrir} aoAbrirLote={setLoteId} />}
      {aba === "lote" && <AbaDoLote aoAbrirLote={setLoteId} />}
      {aba === "perfis" && <PerfisDeEscrita />}
      {aba === "revisar" && <RevisarPeca />}
      {aba === "biblioteca" && <TelaDaBiblioteca />}
      {aba === "prompts" && <TelaDePrompts gestor={gestor} />}
      {aba === "teses" && <TelaDeTeses />}
      {aba === "painel" && <TelaDoPainel gestor={gestor} aoPedirMinuta={() => setAba("minutas")} />}
    </main>
  );
}

function Minutas({
  admin,
  aoAbrir,
  aoAbrirLote,
}: Omit<Props, "gestor"> & { aoAbrirLote: (id: string) => void }) {
  return (
    <div className="grid items-start gap-x-6 gap-y-5 xl:grid-cols-[minmax(0,1fr)_400px]">
      <section aria-label="Minutas do escritório" className="min-w-0 space-y-2">
        <AvisoDeTerceiros />
        <ListaDeMinutas aoAbrir={aoAbrir} aoAbrirLote={aoAbrirLote} />
      </section>
      <div className="min-w-0 space-y-5">
        <MeuEstilo />
        <Orientacoes />
        <ModelosDePeca />
        {admin && <Timbrado />}
      </div>
    </div>
  );
}
