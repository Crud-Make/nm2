import { useState } from "react";

import { AtrasadosPrevidenciarios } from "./atrasados-previdenciarios";
import { CalculadoraDePrazos } from "./calculadora-de-prazos";
import "./calculos.css";
import type { Ferramenta } from "./planilha/cabecalho-de-calculos";
import { Icone } from "./planilha/icones";
import { PlanilhaDeCalculo } from "./planilha/planilha-de-calculo";

/*
 * O setor de Cálculos (design.md §6): a tela em três colunas. A calculadora de prazos e a tela
 * anterior dos atrasados do INSS abrem pelos links do cabeçalho; a planilha fica montada por
 * baixo, e voltar não perde o que foi digitado.
 */
const TITULO: Record<Ferramenta, string> = {
  prazos: "Prazo processual",
  anterior: "Atrasados do INSS (tela anterior)",
};

export function TelaDeCalculos() {
  const [ferramenta, setFerramenta] = useState<Ferramenta | null>(null);
  return (
    <div className="h-full min-w-0">
      <div hidden={ferramenta !== null} className="lg:h-full">
        <PlanilhaDeCalculo aoAbrirFerramenta={setFerramenta} />
      </div>
      {ferramenta !== null && (
        <OutraFerramenta ferramenta={ferramenta} aoVoltar={() => setFerramenta(null)} />
      )}
    </div>
  );
}

function OutraFerramenta({
  ferramenta,
  aoVoltar,
}: {
  ferramenta: Ferramenta;
  aoVoltar: () => void;
}) {
  return (
    <div className="calculos mx-auto max-w-6xl min-w-0 space-y-4 p-4 md:px-6 md:py-5">
      <button
        type="button"
        onClick={aoVoltar}
        className="inline-flex items-center gap-1 rounded-sm text-sm text-(--calc-acento) hover:underline focus-visible:outline-2 focus-visible:outline-(--calc-acento)"
      >
        <Icone nome="voltar" />
        Voltar aos cálculos
      </button>
      <h1 className="text-xl font-semibold tracking-tight text-(--calc-titulo)">
        {TITULO[ferramenta]}
      </h1>
      {ferramenta === "prazos" ? <CalculadoraDePrazos /> : <AtrasadosPrevidenciarios />}
    </div>
  );
}
