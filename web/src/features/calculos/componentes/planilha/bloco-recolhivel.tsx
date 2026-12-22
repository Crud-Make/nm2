import { cn } from "cn";
import type { ReactNode } from "react";

import { IconeParametro, type IconeDoParametro } from "./icones-dos-parametros";
import { CHIP_ERRO, BLOCO_DA_COLUNA } from "./visual";

type Props = {
  id: string;
  titulo: string;
  icone: IconeDoParametro;
  aberto: boolean;
  aoAlternar: () => void;
  // obrigatórios vazios e campos com erro do bloco: o cabeçalho diz sem precisar abrir
  vazios: number;
  comErro: number;
  children: ReactNode;
};

/*
 * Bloco recolhível da coluna "Parâmetros do cálculo" (design.md §6): cabeçalho com ícone, título,
 * a situação do bloco e a seta; o conteúdo só fica na tela quando aberto.
 */
export function BlocoRecolhivel(p: Props) {
  const conteudo = `${p.id}-conteudo`;
  const titulo = `${p.id}-titulo`;
  return (
    <section id={p.id} aria-labelledby={titulo} className={cn(BLOCO_DA_COLUNA, "scroll-mt-2")}>
      <h3 className="m-0">
        <button
          type="button"
          id={titulo}
          aria-expanded={p.aberto}
          aria-controls={conteudo}
          onClick={p.aoAlternar}
          className="flex w-full items-center gap-2.5 rounded-md px-4 py-3 text-left hover:bg-pairar focus-visible:outline-2 focus-visible:outline-offset-[-2px] focus-visible:outline-(--calc-acento)"
        >
          <IconeParametro nome={p.icone} classe="size-4 shrink-0 text-muted-foreground" />
          <span className="min-w-0 flex-1 truncate text-sm font-semibold text-(--calc-titulo)">
            {p.titulo}
          </span>
          <Situacao vazios={p.vazios} comErro={p.comErro} />
          <IconeParametro
            nome="seta"
            classe={cn(
              "size-4 shrink-0 text-muted-foreground transition-transform",
              p.aberto && "rotate-180",
            )}
          />
        </button>
      </h3>
      {p.aberto && (
        <div id={conteudo} className="px-4 pt-1 pb-4">
          {p.children}
        </div>
      )}
    </section>
  );
}

function Situacao({ vazios, comErro }: { vazios: number; comErro: number }) {
  if (comErro > 0) return <span className={CHIP_ERRO}>falta corrigir</span>;
  if (vazios === 0) return null;
  return (
    <span className="shrink-0 text-[11px] text-muted-foreground tabular-nums">
      {vazios === 1 ? "falta 1" : `faltam ${vazios}`}
    </span>
  );
}
