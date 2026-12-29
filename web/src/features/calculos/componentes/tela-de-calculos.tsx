import { useState } from "react";

import { CalculadoraDePrazos } from "./calculadora-de-prazos";
import "./calculos.css";
import { Icone } from "./planilha/icones";
import { PlanilhaDeCalculo } from "./planilha/planilha-de-calculo";

/*
 * O setor de Cálculos (design.md §6): a tela em três colunas. A calculadora de prazos abre pelo
 * link do cabeçalho; a planilha fica montada por baixo, e voltar não perde o que foi digitado.
 */
export function TelaDeCalculos() {
  const [prazos, setPrazos] = useState(false);
  return (
    <div className="h-full min-w-0">
      <div hidden={prazos} className="lg:h-full">
        <PlanilhaDeCalculo aoAbrirPrazos={() => setPrazos(true)} />
      </div>
      {prazos && <PrazoProcessual aoVoltar={() => setPrazos(false)} />}
    </div>
  );
}

function PrazoProcessual({ aoVoltar }: { aoVoltar: () => void }) {
  return (
    <div className="calculos mx-auto max-w-6xl min-w-0 space-y-4 p-4 md:px-6 md:py-4">
      <button
        type="button"
        onClick={aoVoltar}
        className="inline-flex items-center gap-1 rounded-sm text-sm text-(--calc-acento) hover:underline focus-visible:outline-2 focus-visible:outline-(--calc-acento)"
      >
        <Icone nome="voltar" />
        Voltar aos cálculos
      </button>
      <h1 className="text-xl font-semibold tracking-tight text-(--calc-titulo)">
        Prazo processual
      </h1>
      <CalculadoraDePrazos />
    </div>
  );
}
