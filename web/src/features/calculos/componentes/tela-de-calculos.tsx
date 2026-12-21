import { useState } from "react";

import { Button } from "@/ui/button";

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

type Area = { titulo: string; tipo: string; naPlanilha: string; previstas: string[] };

// o que já calcula vai para a planilha, no tipo certo; o resto segue dito como não construído
const CIVEL: Area = {
  titulo: "Cível",
  tipo: "civel_atualizacao",
  naPlanilha:
    "Atualização de débito judicial por parcela: correção, juros (Lei 14.905/2024 e regra anterior), pagamentos parciais, honorários e multa e honorários do art. 523.",
  previstas: [],
};
const FAMILIA: Area = {
  titulo: "Família",
  tipo: "alimentos_atrasados",
  naPlanilha:
    "Atrasados de alimentos: prestações devidas e pagas, prescrição, imputação dos pagamentos e separação entre rito da prisão e da penhora.",
  previstas: [
    "Pensão alimentícia — percentual, valor fixo ou salário mínimo",
    "Rateio de despesas extraordinárias",
    "Revisional — majoração e redução",
  ],
};

export function TelaDeCalculos() {
  const [aba, setAba] = useState<Aba>("prazos");
  const [tipoInicial, setTipoInicial] = useState<string | null>(null);
  const abrirNaPlanilha = (tipo: string) => {
    setTipoInicial(tipo);
    setAba("planilha");
  };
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
        {aba === "civel" && <NaPlanilha area={CIVEL} aoAbrir={abrirNaPlanilha} />}
        {aba === "familia" && <NaPlanilha area={FAMILIA} aoAbrir={abrirNaPlanilha} />}
        {aba === "planilha" && <PlanilhaDeCalculo key={tipoInicial} tipoInicial={tipoInicial} />}
      </div>
    </div>
  );
}

function NaPlanilha({ area, aoAbrir }: { area: Area; aoAbrir: (tipo: string) => void }) {
  return (
    <div className="space-y-3 rounded-lg border bg-card p-6">
      <h3 className="text-sm font-semibold">{area.titulo}</h3>
      <p className="text-sm">{area.naPlanilha}</p>
      <Button variante="contorno" className="h-8" onClick={() => aoAbrir(area.tipo)}>
        Abrir na planilha de cálculo
      </Button>
      {area.previstas.length > 0 && (
        <>
          <p className="pt-2 text-xs text-muted-foreground">
            Ainda não construído. Estas são as outras contas previstas para esta área:
          </p>
          <ul className="list-disc space-y-1.5 pl-5 text-sm">
            {area.previstas.map((o) => (
              <li key={o}>{o}</li>
            ))}
          </ul>
        </>
      )}
    </div>
  );
}
