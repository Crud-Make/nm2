import { Button } from "@/ui/button";

import { Icone } from "./icones";
import { BOTAO_PRIMARIO } from "./visual";

type Props = {
  aoAbrirHistorico: () => void;
  aoNovo: () => void;
  aoAbrirPrazos: () => void;
};

const LINK =
  "rounded-sm text-xs text-(--calc-acento) hover:underline focus-visible:outline-2 focus-visible:outline-(--calc-acento)";

/*
 * Cabeçalho de Cálculos (design.md §6): título e subtítulo à esquerda; histórico e novo cálculo à
 * direita. O prazo processual fica como link discreto embaixo do subtítulo.
 */
export function CabecalhoDeCalculos({ aoAbrirHistorico, aoNovo, aoAbrirPrazos }: Props) {
  return (
    <header className="flex shrink-0 flex-wrap items-end justify-between gap-x-6 gap-y-3">
      <div className="min-w-0 space-y-1">
        <h1 className="text-xl font-semibold tracking-tight text-(--calc-titulo)">
          Cálculos Jurídicos
        </h1>
        <p className="text-sm text-texto-2">
          Calcule pelas regras de cada área e gere a memória em PDF, Word e Excel para a pasta do
          cliente.
        </p>
        <button type="button" className={LINK} onClick={aoAbrirPrazos}>
          Calcular prazo processual
        </button>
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
