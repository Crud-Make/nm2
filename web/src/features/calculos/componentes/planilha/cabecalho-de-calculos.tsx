import { Button } from "@/ui/button";

import { Icone } from "./icones";
import { BOTAO_PRIMARIO } from "./visual";

export type Ferramenta = "prazos" | "anterior";

type Props = {
  aoAbrirHistorico: () => void;
  aoNovo: () => void;
  aoAbrirFerramenta: (f: Ferramenta) => void;
};

const LINK =
  "rounded-sm text-xs text-(--calc-acento) hover:underline focus-visible:outline-2 focus-visible:outline-(--calc-acento)";

/*
 * Cabeçalho de Cálculos (design.md §6): título e subtítulo à esquerda; histórico e novo cálculo à
 * direita. Prazos e a tela anterior do INSS ficam como links discretos embaixo do subtítulo.
 */
export function CabecalhoDeCalculos({ aoAbrirHistorico, aoNovo, aoAbrirFerramenta }: Props) {
  return (
    <header className="flex shrink-0 flex-wrap items-end justify-between gap-x-6 gap-y-3">
      <div className="min-w-0 space-y-1">
        <h1 className="text-xl font-semibold tracking-tight text-(--calc-titulo) md:text-2xl">
          Cálculos Jurídicos
        </h1>
        <p className="text-sm text-texto-2">
          Calcule pelas regras de cada área e gere a memória em PDF, Word e Excel para a pasta do
          cliente.
        </p>
        <p className="flex flex-wrap gap-x-4 gap-y-1">
          <button type="button" className={LINK} onClick={() => aoAbrirFerramenta("prazos")}>
            Calcular prazo processual
          </button>
          <button type="button" className={LINK} onClick={() => aoAbrirFerramenta("anterior")}>
            Atrasados do INSS (tela anterior)
          </button>
        </p>
      </div>
      <div className="grid w-full grid-cols-2 gap-2 sm:flex sm:w-auto">
        <Button variante="contorno" onClick={aoAbrirHistorico}>
          <Icone nome="historico" />
          Histórico de cálculos
        </Button>
        <Button className={BOTAO_PRIMARIO} onClick={aoNovo}>
          <Icone nome="mais" />
          Novo cálculo
        </Button>
      </div>
    </header>
  );
}
