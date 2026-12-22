import { cn } from "cn";
import type { CSSProperties } from "react";

import type { AreaDoCalculo } from "../../api/planilha";
import { AREA_NOVA, NOME_DA_AREA } from "./areas";
import { Icone } from "./icones";

type Props = {
  areas: AreaDoCalculo[];
  ativa: AreaDoCalculo | undefined;
  aoEscolher: (area: AreaDoCalculo) => void;
};

/*
 * Barra segmentada das áreas (design.md §6): todas visíveis, larguras iguais, sem rolagem.
 * No celular vira grade de 3 por linha. A ativa em Royal Deep Blue (Skyline no escuro).
 */
export function BarraDeAreas({ areas, ativa, aoEscolher }: Props) {
  const colunas = { "--areas": areas.length } as CSSProperties;
  return (
    <div
      role="tablist"
      aria-label="Áreas do direito"
      style={colunas}
      className="grid shrink-0 grid-cols-3 gap-1 rounded-lg border bg-muted/50 p-1 md:grid-cols-[repeat(var(--areas),minmax(0,1fr))]"
    >
      {areas.map((a) => (
        <Aba key={a} area={a} ativa={a === ativa} aoEscolher={aoEscolher} />
      ))}
    </div>
  );
}

type PropsDaAba = { area: AreaDoCalculo; ativa: boolean; aoEscolher: Props["aoEscolher"] };

function Aba({ area, ativa, aoEscolher }: PropsDaAba) {
  return (
    <button
      type="button"
      role="tab"
      aria-selected={ativa}
      onClick={() => aoEscolher(area)}
      className={cn(
        "flex h-9 min-w-0 items-center justify-center gap-2 rounded-md px-2 text-[13px] font-medium transition-colors focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-(--calc-acento) md:h-10 md:text-sm",
        ativa
          ? "bg-(--calc-botao) text-(--calc-botao-texto)"
          : "text-texto-2 hover:bg-card hover:text-foreground",
      )}
    >
      <Icone nome={area} className="hidden size-4 sm:block" />
      <span className="truncate">{NOME_DA_AREA[area]}</span>
      {area === AREA_NOVA && (
        <span
          aria-hidden
          className={cn(
            "hidden rounded-full px-1.5 py-px text-[10px] leading-4 font-semibold lg:inline",
            ativa ? "bg-white/20 text-current" : "bg-(--calc-gelo-forte) text-(--calc-titulo)",
          )}
        >
          Novo
        </span>
      )}
    </button>
  );
}
