import { useState } from "react";

import type { CalculoResumo } from "../api/planilha";
import { AtrasadosPrevidenciarios } from "./atrasados-previdenciarios";
import { CalculadoraDePrazos } from "./calculadora-de-prazos";
import "./calculos.css";
import { CalculosRecentes } from "./planilha/calculos-recentes";
import { CatalogoPorArea } from "./planilha/catalogo-por-area";
import { PlanilhaDeCalculo } from "./planilha/planilha-de-calculo";

/*
 * O setor de Cálculos (design.md §1): abre no catálogo por área e nos cálculos recentes. A
 * calculadora de prazos e a tela anterior dos atrasados do INSS (com a leitura do documento)
 * seguem em abas próprias: nada perde função.
 */
type Aba = "planilhas" | "prazos" | "anterior";

const ABAS: { aba: Aba; rotulo: string }[] = [
  { aba: "planilhas", rotulo: "Planilhas" },
  { aba: "prazos", rotulo: "Prazos" },
  { aba: "anterior", rotulo: "Previdenciário (anterior)" },
];

type Aberta = { tipo: string; calculo: string | null };

export function TelaDeCalculos() {
  const [aba, setAba] = useState<Aba>("planilhas");
  const [aberta, setAberta] = useState<Aberta | null>(null);
  const trocarDeAba = (nova: Aba) => {
    setAba(nova);
    if (nova === "planilhas") setAberta(null);
  };
  return (
    <div className="calculos relative mx-auto max-w-6xl min-w-0 space-y-4 p-4">
      <h1 className="text-xl font-semibold">Cálculos</h1>
      <div role="tablist" className="flex flex-wrap gap-1 border-b">
        {ABAS.map((a) => (
          <button
            key={a.aba}
            type="button"
            role="tab"
            aria-selected={aba === a.aba}
            onClick={() => trocarDeAba(a.aba)}
            className="-mb-px border-b-2 border-transparent px-2.5 py-2 text-sm whitespace-nowrap text-muted-foreground hover:text-foreground aria-selected:border-(--calc-acento) aria-selected:font-medium aria-selected:text-foreground sm:px-3"
          >
            {a.rotulo}
          </button>
        ))}
      </div>
      <div role="tabpanel">
        {aba === "planilhas" && <Planilhas aberta={aberta} aoAbrir={setAberta} />}
        {aba === "prazos" && <CalculadoraDePrazos />}
        {aba === "anterior" && <AtrasadosPrevidenciarios />}
      </div>
    </div>
  );
}

type PropsDasPlanilhas = { aberta: Aberta | null; aoAbrir: (a: Aberta | null) => void };

function Planilhas({ aberta, aoAbrir }: PropsDasPlanilhas) {
  if (aberta !== null) {
    return (
      <div className="space-y-3">
        <button
          type="button"
          onClick={() => aoAbrir(null)}
          className="rounded-sm text-sm text-(--calc-acento) hover:underline focus-visible:outline-2 focus-visible:outline-(--calc-acento)"
        >
          ← Todos os tipos de cálculo
        </button>
        <PlanilhaDeCalculo
          key={`${aberta.tipo}-${aberta.calculo ?? ""}`}
          tipoInicial={aberta.tipo}
          abertoInicial={aberta.calculo}
        />
      </div>
    );
  }
  return (
    <div className="space-y-8">
      <CatalogoPorArea aoAbrir={(tipo) => aoAbrir({ tipo, calculo: null })} />
      <CalculosRecentes aoAbrir={(c: CalculoResumo) => aoAbrir({ tipo: c.tipo, calculo: c.id })} />
    </div>
  );
}
