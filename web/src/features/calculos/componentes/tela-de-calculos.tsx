import { useState } from "react";

import { AtrasadosPrevidenciarios } from "./atrasados-previdenciarios";
import { CalculadoraDePrazos } from "./calculadora-de-prazos";
import { PlanilhaDeCalculo } from "./planilha/planilha-de-calculo";

/*
 * O setor de Cálculos, dividido por ramo do direito. O que ainda não foi construído aparece
 * dito com todas as letras: conta jurídica que ninguém conferiu vira valor errado em petição.
 */
type Aba = "prazos" | "previdenciario" | "civel" | "familia" | "planilha";

const ABAS: { aba: Aba; rotulo: string }[] = [
  { aba: "prazos", rotulo: "Prazos" },
  { aba: "previdenciario", rotulo: "Previdenciário" },
  { aba: "civel", rotulo: "Cível" },
  { aba: "familia", rotulo: "Família" },
  { aba: "planilha", rotulo: "Planilha de cálculo" },
];

const CIVEL = [
  "Correção monetária e juros (Lei 14.905/2024 e regra anterior)",
  "Cumprimento de sentença com multa e honorários do art. 523",
  "Atualização de dívida em geral",
];
const FAMILIA = [
  "Pensão alimentícia — percentual, valor fixo ou salário mínimo",
  "Atrasados de alimentos",
  "Rateio de despesas extraordinárias",
  "Revisional — majoração e redução",
];

export function TelaDeCalculos() {
  const [aba, setAba] = useState<Aba>("prazos");
  return (
    <div className="mx-auto max-w-3xl min-w-0 space-y-4 p-4">
      <h1 className="text-xl font-semibold">Cálculos</h1>
      <div role="tablist" className="flex flex-wrap gap-1 border-b">
        {ABAS.map((a) => (
          <button
            key={a.aba}
            type="button"
            role="tab"
            aria-selected={aba === a.aba}
            onClick={() => setAba(a.aba)}
            className="-mb-px border-b-2 border-transparent px-3 py-2 text-sm text-muted-foreground hover:text-foreground aria-selected:border-canal-acento aria-selected:font-medium aria-selected:text-foreground"
          >
            {a.rotulo}
          </button>
        ))}
      </div>
      <div role="tabpanel">
        {aba === "prazos" && <CalculadoraDePrazos />}
        {aba === "previdenciario" && <AtrasadosPrevidenciarios />}
        {aba === "civel" && <AindaNaoFeito titulo="Cível" previstas={CIVEL} />}
        {aba === "familia" && <AindaNaoFeito titulo="Família" previstas={FAMILIA} />}
        {aba === "planilha" && <PlanilhaDeCalculo />}
      </div>
    </div>
  );
}

function AindaNaoFeito({ titulo, previstas }: { titulo: string; previstas: string[] }) {
  return (
    <div className="rounded-lg border bg-card p-6">
      <h3 className="text-sm font-semibold">{titulo}</h3>
      <p className="mt-2 text-xs text-muted-foreground">
        Ainda não construído. Estas são as contas previstas para esta área:
      </p>
      <ul className="mt-3 list-disc space-y-1.5 pl-5 text-sm">
        {previstas.map((o) => (
          <li key={o}>{o}</li>
        ))}
      </ul>
    </div>
  );
}
