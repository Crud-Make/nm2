import { useState } from "react";

import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { usePainelEmpresarial, type PainelEmpresarial, type Periodo } from "../api/painel";
import { BomDiaDoCaco } from "./bom-dia";
import { Cartoes } from "./cartoes";
import { ComprovantesAConferir } from "./conferir";
import { CurvaDaMeta } from "./curva";
import { FunilDoPainel } from "./funil";
import { LembretesCard } from "./lembretes";
import { ProximosSeteDias } from "./proximos";
import { SaudacaoDoPainel, SeletorDePeriodo } from "./saudacao";
import { useSlots } from "./slots";

function Esqueletos() {
  return (
    <Carregando rotulo="Carregando o painel">
      <div className="space-y-3">
        <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
          <Esqueleto className="h-28" />
          <Esqueleto className="h-28" />
          <Esqueleto className="h-28" />
          <Esqueleto className="h-28" />
        </div>
        <Esqueleto className="h-64" />
      </div>
    </Carregando>
  );
}

function Corpo({ dados, admin }: { dados: PainelEmpresarial; admin: boolean }) {
  const { metaEEquipe } = useSlots();
  return (
    <>
      {admin && <BomDiaDoCaco />}
      <Cartoes dados={dados} />
      <div className="grid gap-3 lg:grid-cols-3">
        <div className="min-w-0 lg:col-span-2">
          <CurvaDaMeta dados={dados} />
        </div>
        {metaEEquipe !== undefined && (
          <div className="min-w-0 rounded-lg border bg-card p-3">
            {metaEEquipe({ periodo: dados.periodo })}
          </div>
        )}
      </div>
      <div className="grid gap-3 lg:grid-cols-2">
        <FunilDoPainel dados={dados} />
        <ComprovantesAConferir dados={dados} />
      </div>
      <ProximosSeteDias dados={dados} />
      <LembretesCard admin={admin} />
    </>
  );
}

export function PainelEmpresarial({ admin }: { admin: boolean }) {
  const [periodo, setPeriodo] = useState<Periodo>("semanal");
  const consulta = usePainelEmpresarial(periodo);
  return (
    <main className="h-full min-w-0 space-y-3 overflow-y-auto px-4 pt-3 pb-4">
      <header className="flex flex-wrap items-center justify-between gap-3">
        {consulta.data !== undefined ? (
          <SaudacaoDoPainel saudacao={consulta.data.saudacao} hoje={consulta.data.hoje} />
        ) : consulta.isPending ? (
          <Esqueleto className="h-12 w-72" />
        ) : null}
        <SeletorDePeriodo periodo={periodo} aoTrocar={setPeriodo} />
      </header>
      {consulta.isPending ? <Esqueletos /> : null}
      {consulta.isError ? (
        <EstadoErro
          mensagem="Não deu para carregar o painel. Confira a conexão e tente de novo."
          aoTentar={() => void consulta.refetch()}
        />
      ) : null}
      {consulta.data !== undefined && !consulta.isError ? (
        <Corpo dados={consulta.data} admin={admin} />
      ) : null}
    </main>
  );
}
