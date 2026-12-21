import { useState } from "react";

import { Button } from "@/ui/button";

import { AtrasadosPrevidenciarios } from "./atrasados-previdenciarios";
import { CalculadoraDePrazos } from "./calculadora-de-prazos";
import { PlanilhaDeCalculo } from "./planilha/planilha-de-calculo";

/*
 * O setor de Cálculos, dividido por ramo do direito. O que ainda não foi construído aparece
 * dito com todas as letras: conta jurídica que ninguém conferiu vira valor errado em petição.
 */
type Aba =
  | "prazos"
  | "previdenciario"
  | "civel"
  | "familia"
  | "trabalhista"
  | "criminal"
  | "planilha";

const ABAS: { aba: Aba; rotulo: string }[] = [
  { aba: "prazos", rotulo: "Prazos" },
  { aba: "previdenciario", rotulo: "Previdenciário" },
  { aba: "civel", rotulo: "Cível" },
  { aba: "familia", rotulo: "Família" },
  { aba: "trabalhista", rotulo: "Trabalhista" },
  { aba: "criminal", rotulo: "Criminal" },
  { aba: "planilha", rotulo: "Planilha de cálculo" },
];

type Conta = { tipo: string; nome: string; descricao: string };
type Area = { titulo: string; contas: Conta[]; previstas: string[] };

// o que já calcula vai para a planilha, no tipo certo; o resto segue dito como não construído
const CIVEL: Area = {
  titulo: "Cível",
  contas: [
    {
      tipo: "civel_atualizacao",
      nome: "Atualização de débito judicial",
      descricao:
        "Atualização de débito judicial por parcela: correção, juros (Lei 14.905/2024 e regra anterior), pagamentos parciais, honorários e multa e honorários do art. 523.",
    },
  ],
  previstas: [],
};
const FAMILIA: Area = {
  titulo: "Família",
  contas: [
    {
      tipo: "alimentos_atrasados",
      nome: "Atrasados de alimentos",
      descricao:
        "Atrasados de alimentos: prestações devidas e pagas, prescrição, imputação dos pagamentos e separação entre rito da prisão e da penhora.",
    },
  ],
  previstas: [
    "Pensão alimentícia — percentual, valor fixo ou salário mínimo",
    "Rateio de despesas extraordinárias",
    "Revisional — majoração e redução",
  ],
};
const TRABALHISTA: Area = {
  titulo: "Trabalhista",
  contas: [
    {
      tipo: "trabalhista_rescisao_e_verbas",
      nome: "Rescisão e verbas",
      descricao:
        "Rescisão e verbas: verbas rescisórias por modalidade, horas extras e reflexos, adicionais, FGTS e multas, prescrição, correção e juros (ADC 58 e Lei 14.905/2024), INSS e IRRF.",
    },
  ],
  previstas: [],
};
const CRIMINAL: Area = {
  titulo: "Criminal",
  contas: [
    {
      tipo: "criminal_execucao",
      nome: "Execução da pena",
      descricao:
        "Execução da pena: pena unificada, detração, remição, datas de progressão, livramento condicional, saída temporária e término, e o efeito da falta grave.",
    },
    {
      tipo: "criminal_prescricao",
      nome: "Prescrição",
      descricao:
        "Prescrição: prazo da abstrata, retroativa, intercorrente e executória entre os marcos, com a situação e a próxima data.",
    },
  ],
  previstas: ["Dosimetria da pena"],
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
        {aba === "trabalhista" && <NaPlanilha area={TRABALHISTA} aoAbrir={abrirNaPlanilha} />}
        {aba === "criminal" && <NaPlanilha area={CRIMINAL} aoAbrir={abrirNaPlanilha} />}
        {aba === "planilha" && <PlanilhaDeCalculo key={tipoInicial} tipoInicial={tipoInicial} />}
      </div>
    </div>
  );
}

function NaPlanilha({ area, aoAbrir }: { area: Area; aoAbrir: (tipo: string) => void }) {
  return (
    <div className="space-y-3 rounded-lg border bg-card p-6">
      <h3 className="text-sm font-semibold">{area.titulo}</h3>
      {area.contas.map((c) => (
        <div key={c.tipo} className="space-y-2">
          <p className="text-sm">{c.descricao}</p>
          <Button variante="contorno" className="h-8" onClick={() => aoAbrir(c.tipo)}>
            Abrir na planilha de cálculo
            {area.contas.length > 1 && <span className="sr-only">: {c.nome}</span>}
          </Button>
        </div>
      ))}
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
