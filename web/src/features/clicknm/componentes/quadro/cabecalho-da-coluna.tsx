import { cn } from "cn";

import type { ColunaDaTarefa } from "./regras-do-quadro";

// "5/3" em destaque quando passa do limite de andamento; avisa e não bloqueia (spec 055, item 23)
export function CabecalhoDaColuna({ coluna }: { coluna: ColunaDaTarefa }) {
  const { limite, total } = coluna;
  const estourou = limite !== undefined && total > limite;
  const contagem = limite === undefined ? `${total}` : `${total}/${limite}`;
  return (
    <header
      className={cn(
        "flex min-w-0 items-center gap-1.5 px-0.5",
        coluna.recolhida && "flex-col [writing-mode:vertical-rl]",
      )}
    >
      {coluna.cor !== undefined && (
        <span
          aria-hidden
          className="h-2 w-2 shrink-0 rounded-full"
          style={{ backgroundColor: coluna.cor }}
        />
      )}
      <span className="min-w-0 truncate text-[11px] font-medium">{coluna.rotulo}</span>
      <span
        title={estourou ? `Acima do limite de ${limite}` : undefined}
        className={cn(
          "shrink-0 text-[11px] tabular-nums",
          !coluna.recolhida && "ml-auto",
          estourou
            ? "rounded bg-atencao-fundo px-1 font-medium text-atencao"
            : "text-muted-foreground",
        )}
      >
        {contagem}
      </span>
    </header>
  );
}
