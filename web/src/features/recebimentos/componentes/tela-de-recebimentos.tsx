import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, Esqueleto, EstadoErro } from "@/ui/estado";

import { useRecebimentos, type Recebimento } from "../api/recebimentos";
import {
  FILTROS_INICIAIS,
  evolucaoPorMes,
  filtrar,
  indicadoresDe,
  valorPorColaborador,
  type Filtros,
} from "../indicadores";
import { EvolucaoDosRecebimentos } from "./evolucao-dos-recebimentos";
import { FiltrosDeRecebimentos } from "./filtros-de-recebimentos";
import { NovoRecebimento } from "./novo-recebimento";
import { NumerosDosRecebimentos } from "./numeros-dos-recebimentos";
import { ResumoDosRecebimentos } from "./resumo-dos-recebimentos";
import { TabelaDeRecebimentos } from "./tabela-de-recebimentos";
import { ValorPorColaborador } from "./valor-por-colaborador";

export function TelaDeRecebimentos() {
  const lista = useRecebimentos();
  const [novo, setNovo] = useState(false);
  const [filtros, setFiltros] = useState(FILTROS_INICIAIS);
  const aoFiltrar = (parte: Partial<Filtros>) =>
    setFiltros((atual) => ({ ...atual, ...parte }));
  return (
    <main className="h-full min-w-0 space-y-3 overflow-y-auto px-4 py-3">
      <Cabecalho aoNovo={() => setNovo(true)} />
      {lista.isPending && <CarregandoRecebimentos />}
      {lista.isError && (
        <EstadoErro
          mensagem="Não foi possível carregar os recebimentos. Tente de novo."
          aoTentar={() => void lista.refetch()}
        />
      )}
      {lista.isSuccess && (
        <Conteudo
          itens={lista.data.itens}
          filtros={filtros}
          aoFiltrar={aoFiltrar}
        />
      )}
      {novo && <NovoRecebimento aoFechar={() => setNovo(false)} />}
    </main>
  );
}

function Cabecalho({ aoNovo }: { aoNovo: () => void }) {
  return (
    <header className="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 className="text-xl font-semibold">Recebimentos Previdenciários</h1>
        <p className="text-xs text-muted-foreground">
          Créditos administrativos e judiciais já deferidos, aguardando
          liberação
        </p>
      </div>
      <div className="flex gap-2 print:hidden">
        <Button
          variante="contorno"
          className="h-8 text-[13px]"
          onClick={() => window.print()}
        >
          Imprimir relatório
        </Button>
        <Button className="h-8 text-[13px]" onClick={aoNovo}>
          Novo recebimento
        </Button>
      </div>
    </header>
  );
}

function CarregandoRecebimentos() {
  return (
    <Carregando rotulo="Carregando recebimentos">
      <div className="space-y-2">
        <Esqueleto className="h-16" />
        <Esqueleto className="h-40" />
      </div>
    </Carregando>
  );
}

function Conteudo(p: {
  itens: Recebimento[];
  filtros: Filtros;
  aoFiltrar: (parte: Partial<Filtros>) => void;
}) {
  const [agora] = useState(() => new Date());
  const ativos = p.itens.filter((item) => item.status === "aguardando");
  const indicadores = indicadoresDe(ativos, agora);
  return (
    <>
      <NumerosDosRecebimentos indicadores={indicadores} />
      {/* resumo, evolução e valor por colaborador lado a lado em tela larga */}
      <div className="grid gap-3 lg:grid-cols-3">
        <ResumoDosRecebimentos indicadores={indicadores} />
        <EvolucaoDosRecebimentos meses={evolucaoPorMes(p.itens)} />
        <ValorPorColaborador itens={valorPorColaborador(ativos)} />
      </div>
      <FiltrosDeRecebimentos filtros={p.filtros} aoMudar={p.aoFiltrar} />
      <TabelaDeRecebimentos itens={filtrar(ativos, p.filtros, agora)} />
    </>
  );
}
