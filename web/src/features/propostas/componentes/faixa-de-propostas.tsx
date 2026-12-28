import { useState } from "react";

import { AvisoDeFalha, Carregando, Esqueleto } from "@/ui/estado";

import { usePropostasDaConversa, type Proposta } from "../api/propostas";
import { AlertaDeConflito, DecisaoDaProposta } from "./decisao-da-proposta";

export function FaixaDePropostas({ conversaId }: { conversaId: string }) {
  const consulta = usePropostasDaConversa(conversaId);
  const [decididas, setDecididas] = useState<Proposta[]>([]);
  const [ocultas, setOcultas] = useState<string[]>([]);
  const [conflito, setConflito] = useState(false);
  if (consulta.isPending) return <CarregandoFaixa />;
  if (consulta.isLoadingError) return <ErroDaFaixa aoTentar={() => void consulta.refetch()} />;
  const abertas = consulta.data.filter((p) => visivel(p, decididas, ocultas));
  return (
    <>
      {abertas.length > 0 && <AvisoDeFalha consulta={consulta} />}
      <Lista
        abertas={abertas}
        decididas={decididas}
        conflito={conflito}
        aoDecidir={(proposta) => setDecididas((lista) => [...lista, proposta])}
        aoConflito={(id) => {
          setOcultas((lista) => [...lista, id]);
          setConflito(true);
        }}
      />
    </>
  );
}

function visivel(proposta: Proposta, decididas: Proposta[], ocultas: string[]) {
  return !decididas.some((item) => item.id === proposta.id) && !ocultas.includes(proposta.id);
}

function Lista({
  abertas,
  decididas,
  conflito,
  aoDecidir,
  aoConflito,
}: {
  abertas: Proposta[];
  decididas: Proposta[];
  conflito: boolean;
  aoDecidir: (proposta: Proposta) => void;
  aoConflito: (id: string) => void;
}) {
  if (abertas.length === 0 && decididas.length === 0 && !conflito) return null;
  return (
    <section
      aria-label="Proposta do agente"
      className="shrink-0 divide-y border-b bg-card px-3 md:px-5"
    >
      {conflito && <AlertaDeConflito />}
      {abertas.map((proposta) => (
        <Item
          key={proposta.id}
          proposta={proposta}
          aoDecidir={aoDecidir}
          aoConflito={() => aoConflito(proposta.id)}
        />
      ))}
      {decididas.map((proposta) => (
        <Item
          key={proposta.id}
          proposta={proposta}
          aoDecidir={() => undefined}
          aoConflito={() => undefined}
        />
      ))}
    </section>
  );
}

function Item({
  proposta,
  aoDecidir,
  aoConflito,
}: {
  proposta: Proposta;
  aoDecidir: (proposta: Proposta) => void;
  aoConflito: () => void;
}) {
  return (
    <div className="space-y-2 py-2">
      <p className="text-sm">
        <span className="font-medium">Proposta do agente. </span>
        {proposta.motivo}
      </p>
      <DecisaoDaProposta proposta={proposta} aoDecidir={aoDecidir} aoConflito={aoConflito} />
    </div>
  );
}

function CarregandoFaixa() {
  return (
    <Carregando rotulo="Lendo as propostas">
      <div className="flex h-10 shrink-0 items-center border-b bg-card px-3 md:px-5">
        <Esqueleto className="h-3.5 w-64" />
      </div>
    </Carregando>
  );
}

function ErroDaFaixa({ aoTentar }: { aoTentar: () => void }) {
  return (
    <div
      role="alert"
      className="flex h-10 shrink-0 items-center gap-2 border-b bg-card px-3 text-sm md:px-5"
    >
      <span className="text-muted-foreground">Não foi possível carregar as propostas.</span>
      <button
        type="button"
        onClick={aoTentar}
        className="font-medium underline-offset-2 hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
      >
        Tentar de novo
      </button>
    </div>
  );
}
