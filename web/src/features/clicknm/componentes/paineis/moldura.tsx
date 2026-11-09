import { cn } from "cn";
import type { ReactNode } from "react";

import type { CardPainel } from "../../api/paineis";
import { alturaDe } from "./cards";

// classes fixas para o Tailwind achar: a largura é em colunas da grade de 4
const COLUNAS: Record<number, string> = {
  1: "md:col-span-1",
  2: "md:col-span-2",
  3: "md:col-span-3",
  4: "md:col-span-4",
};

// a altura é em linhas da grade (055-I2): 1 a 3
const LINHAS: Record<number, string> = {
  1: "md:row-span-1",
  2: "md:row-span-2",
  3: "md:row-span-3",
};

// a grade do painel e a da tela de editar o layout: 4 colunas, linhas de no mínimo 8rem
export const CLASSE_DA_GRADE =
  "grid grid-cols-1 gap-3 md:auto-rows-[minmax(8rem,auto)] md:grid-cols-4";

interface Atualizar {
  aoAtualizar: () => void;
  atualizando: boolean;
}

interface Props {
  card: CardPainel;
  // texto e link não consultam: sem botão de atualizar
  atualizar?: Atualizar;
  edicao?: ReactNode;
  children: ReactNode;
}

export function Moldura({ card, atualizar, edicao, children }: Props) {
  return (
    <article
      aria-label={card.titulo}
      className={cn(
        "flex min-h-32 min-w-0 flex-col gap-2 rounded-lg border bg-card p-3",
        COLUNAS[card.largura],
        LINHAS[alturaDe(card)],
      )}
    >
      <header className="flex items-center gap-1">
        <h2 className="min-w-0 flex-1 truncate text-[13px] font-medium">{card.titulo}</h2>
        {atualizar && <BotaoAtualizar titulo={card.titulo} {...atualizar} />}
        {edicao}
      </header>
      <div className="min-h-0 flex-1">{children}</div>
    </article>
  );
}

function BotaoAtualizar({ titulo, aoAtualizar, atualizando }: Atualizar & { titulo: string }) {
  return (
    <button
      type="button"
      aria-label={`Atualizar ${titulo}`}
      title="Atualizar"
      disabled={atualizando}
      onClick={aoAtualizar}
      className="flex size-7 items-center justify-center rounded-md text-muted-foreground hover:bg-pairar hover:text-foreground disabled:opacity-50"
    >
      <svg
        aria-hidden
        viewBox="0 0 16 16"
        className={cn("size-3.5", atualizando && "animate-spin")}
      >
        <path
          d="M13.5 8a5.5 5.5 0 1 1-1.6-3.9M13.5 2.5v3h-3"
          fill="none"
          stroke="currentColor"
          strokeWidth={1.5}
          strokeLinecap="round"
          strokeLinejoin="round"
        />
      </svg>
    </button>
  );
}
