import { useState } from "react";

import { AvisoDeFalha, Carregando, Esqueleto } from "@/ui/estado";

import { usePropostasEmAberto, type Proposta } from "../api/propostas";
import { AlertaDeConflito, DecisaoDaProposta } from "./decisao-da-proposta";

// o motivo fica no corpo do aviso; aqui só a decisão, com a proposta aberta ou em envio
export function PropostaNoAviso({ id }: { id: string }) {
  const consulta = usePropostasEmAberto();
  const [decidida, setDecidida] = useState<Proposta | undefined>();
  const [conflito, setConflito] = useState(false);
  if (conflito) return <AlertaDeConflito />;
  if (decidida !== undefined) return <Resultado proposta={decidida} />;
  if (consulta.isPending) return <EsqueletoDaProposta />;
  if (consulta.isLoadingError) return <ErroDaProposta aoTentar={() => void consulta.refetch()} />;
  const proposta = consulta.data.find((item) => item.id === id);
  if (proposta === undefined) return null;
  return (
    <>
      <AvisoDeFalha consulta={consulta} />
      <DecisaoDaProposta
        proposta={proposta}
        aoDecidir={setDecidida}
        aoConflito={() => setConflito(true)}
      />
    </>
  );
}

function Resultado({ proposta }: { proposta: Proposta }) {
  return (
    <DecisaoDaProposta
      proposta={proposta}
      aoDecidir={() => undefined}
      aoConflito={() => undefined}
    />
  );
}

function EsqueletoDaProposta() {
  return (
    <Carregando rotulo="Lendo a proposta">
      <Esqueleto className="h-8 w-40" />
    </Carregando>
  );
}

function ErroDaProposta({ aoTentar }: { aoTentar: () => void }) {
  return (
    <p role="alert" className="text-sm text-destructive">
      Não foi possível carregar a proposta.{" "}
      <button
        type="button"
        onClick={aoTentar}
        className="font-medium underline-offset-2 hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
      >
        Tentar de novo
      </button>
    </p>
  );
}
