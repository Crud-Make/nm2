import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useAutomacoes, type Automacao } from "../api/automacoes";
import { Atividade } from "./atividade";
import { NovaRegra } from "./editor";
import { LinhaDaRegra } from "./linha-da-regra";

export function TelaDeAutomacoes() {
  const consulta = useAutomacoes();
  const [criando, setCriando] = useState(false);
  const [criada, setCriada] = useState(false);
  const fecharNova = (salvou: boolean) => {
    setCriando(false);
    setCriada(salvou);
  };
  return (
    <div className="space-y-8">
      <section aria-label="Regras" className="space-y-4">
        <div className="flex flex-wrap items-baseline justify-between gap-2">
          <h2 className="font-semibold">Regras</h2>
          {!criando && (
            <Button
              onClick={() => {
                setCriando(true);
                setCriada(false);
              }}
            >
              Nova regra
            </Button>
          )}
        </div>
        <p className="text-sm text-muted-foreground">
          Mensagem de automação só sai entre 8h e 20h, no máximo 1 por contato por dia, e nunca para
          quem pediu para não receber.
        </p>
        {criada && (
          <p role="status" className="text-sm">
            Regra salva pausada. Ligue quando estiver pronta.
          </p>
        )}
        {criando && <NovaRegra aoFechar={fecharNova} />}
        <Regras consulta={consulta} />
      </section>
      {consulta.isSuccess && consulta.data.length > 0 && <Atividade regras={consulta.data} />}
    </div>
  );
}

function Regras({ consulta }: { consulta: ReturnType<typeof useAutomacoes> }) {
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Lendo as regras">
        <Esqueleto className="h-24 w-full" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler as regras."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  if (consulta.data.length === 0) {
    return (
      <EstadoVazio titulo="Nenhuma regra criada">
        Uma regra faz o trabalho repetido sozinha. Exemplo: "Cobrar quem sumiu há 48 h" manda
        mensagem ao cliente que parou de responder.
      </EstadoVazio>
    );
  }
  return <Lista regras={consulta.data} />;
}

function Lista({ regras }: { regras: Automacao[] }) {
  return (
    <ul className="divide-y border-y">
      {regras.map((r) => (
        <LinhaDaRegra key={r.id} regra={r} />
      ))}
    </ul>
  );
}
