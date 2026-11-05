import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { usePainelFinanceiro, type Periodo } from "../api/painel";
import { dataBr } from "../formatacao";
import { AgendaDoMes } from "./agenda-do-mes";
import { NumerosDoPainel } from "./numeros-do-painel";
import { RecebiveisDaSemana } from "./recebiveis-da-semana";
import { SerieDoPainel } from "./serie-do-painel";

const PERIODOS: { valor: Periodo; rotulo: string }[] = [
  { valor: "mensal", rotulo: "Mês" },
  { valor: "semanal", rotulo: "Semana" },
];

function SeletorDePeriodo({
  periodo,
  aoTrocar,
}: {
  periodo: Periodo;
  aoTrocar: (p: Periodo) => void;
}) {
  return (
    <div role="group" aria-label="Período" className="flex gap-1">
      {PERIODOS.map((p) => (
        <Button
          key={p.valor}
          variante={p.valor === periodo ? "padrao" : "contorno"}
          className="h-8"
          aria-pressed={p.valor === periodo}
          onClick={() => aoTrocar(p.valor)}
        >
          {p.rotulo}
        </Button>
      ))}
    </div>
  );
}

function Conteudo({ periodo }: { periodo: Periodo }) {
  const painel = usePainelFinanceiro(periodo);
  if (painel.isPending) {
    return (
      <Carregando rotulo="Carregando o painel">
        <Esqueleto className="h-16 w-full" />
        <Esqueleto className="mt-6 h-32 w-full" />
      </Carregando>
    );
  }
  if (painel.isError) {
    return (
      <EstadoErro
        mensagem="Não deu para carregar o painel financeiro. Confira a conexão e tente de novo."
        aoTentar={() => void painel.refetch()}
      />
    );
  }
  const dados = painel.data;
  return (
    <div className="flex flex-col gap-8">
      <p className="text-xs text-muted-foreground tabular-nums">
        {dataBr(dados.inicio)} a {dataBr(dados.fim)}
      </p>
      <NumerosDoPainel painel={dados} />
      <section className="flex flex-col gap-2">
        <h3 className="text-sm font-medium">Agenda de pagamentos do mês</h3>
        <AgendaDoMes agenda={dados.agenda} />
      </section>
      <section className="flex flex-col gap-2">
        <h3 className="text-sm font-medium">Entrou e previsto</h3>
        <SerieDoPainel serie={dados.serie} />
      </section>
      <RecebiveisDaSemana />
    </div>
  );
}

export function PainelDoFinanceiro() {
  const [periodo, setPeriodo] = useState<Periodo>("mensal");
  return (
    <section className="flex flex-col gap-4">
      <header className="flex items-center justify-between gap-2">
        <h2 className="text-base font-semibold">Painel</h2>
        <SeletorDePeriodo periodo={periodo} aoTrocar={setPeriodo} />
      </header>
      <Conteudo periodo={periodo} />
    </section>
  );
}
