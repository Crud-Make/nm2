import { useState } from "react";

import { Button } from "@/ui/button";
import { AvisoDeFalha, Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useAutomacoes, type Automacao } from "../api/automacoes";
import type { Alvo } from "../regra";
import { Escolha } from "./campo";
import { Atividade } from "./atividade";
import { NovaRegra } from "./editor";
import { LinhaDaRegra } from "./linha-da-regra";

type Filtro = Alvo | "todas";

const FILTROS: readonly (readonly [Filtro, string])[] = [
  ["todas", "Todas as regras"],
  ["conversa", "Regras de conversa"],
  ["tarefa", "Regras de tarefa"],
];

// ?alvo=tarefa (o item Automações do ClickNM) já abre nas regras de tarefa
export function TelaDeAutomacoes({ alvo }: { alvo?: Alvo }) {
  const consulta = useAutomacoes();
  const [filtro, setFiltro] = useState<Filtro>(alvo ?? "todas");
  const [criando, setCriando] = useState(false);
  const [criada, setCriada] = useState(false);
  const fecharNova = (salvou: boolean) => {
    setCriando(false);
    setCriada(salvou);
  };
  return (
    <div className="space-y-8">
      <section aria-label="Regras" className="space-y-4">
        <Cabecalho
          criando={criando}
          aoCriar={() => {
            setCriando(true);
            setCriada(false);
          }}
        />
        {criada && (
          <p role="status" className="text-sm">
            Regra salva pausada. Ligue quando estiver pronta.
          </p>
        )}
        {criando && (
          <NovaRegra alvo={filtro === "todas" ? "conversa" : filtro} aoFechar={fecharNova} />
        )}
        <FiltroDoAlvo valor={filtro} aoMudar={setFiltro} />
        <Regras consulta={consulta} filtro={filtro} />
      </section>
      {consulta.data !== undefined && consulta.data.length > 0 && (
        <Atividade regras={consulta.data} />
      )}
    </div>
  );
}

function Cabecalho({ criando, aoCriar }: { criando: boolean; aoCriar: () => void }) {
  return (
    <>
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <h2 className="font-semibold">Regras</h2>
        {!criando && <Button onClick={aoCriar}>Nova regra</Button>}
      </div>
      <p className="text-sm text-muted-foreground">
        Mensagem de automação só sai entre 8h e 20h, no máximo 1 por contato por dia, e nunca para
        quem pediu para não receber.
      </p>
    </>
  );
}

function FiltroDoAlvo({ valor, aoMudar }: { valor: Filtro; aoMudar: (f: Filtro) => void }) {
  return (
    <div className="w-56">
      <Escolha
        id="regras-filtro"
        rotulo="Mostrar"
        valor={valor}
        opcoes={FILTROS}
        aoMudar={aoMudar}
      />
    </div>
  );
}

function Regras({
  consulta,
  filtro,
}: {
  consulta: ReturnType<typeof useAutomacoes>;
  filtro: Filtro;
}) {
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Lendo as regras">
        <Esqueleto className="h-24 w-full" />
      </Carregando>
    );
  }
  if (consulta.isLoadingError) {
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
  const regras = consulta.data.filter(
    (r) => filtro === "todas" || (r.alvoTipo ?? "conversa") === filtro,
  );
  if (regras.length === 0) {
    return <EstadoVazio titulo={`Nenhuma regra de ${filtro} criada`} />;
  }
  return <Lista regras={regras} consulta={consulta} />;
}

function Lista(p: { regras: Automacao[]; consulta: ReturnType<typeof useAutomacoes> }) {
  return (
    <>
      <AvisoDeFalha consulta={p.consulta} />
      <ul className="divide-y border-y">
        {p.regras.map((r) => (
          <LinhaDaRegra key={r.id} regra={r} />
        ))}
      </ul>
    </>
  );
}
