import { Link } from "@tanstack/react-router";
import { cn } from "cn";

import type { BlocoVisivel, ItemPronto } from "./catalogo-do-menu";
import { Icone } from "./icones";

interface Props {
  bloco: BlocoVisivel;
  recolhido: boolean;
  primeiro: boolean;
  aoEscolher: () => void;
}

export function BlocoDoMenu({ bloco, recolhido, primeiro, aoEscolher }: Props) {
  return (
    <div className={cn(primeiro ? "pt-3" : "pt-1")}>
      {recolhido && !primeiro && <div className="hidden h-1 md:block" aria-hidden />}
      <p
        className={cn(
          "px-2 pb-1 text-[11px] font-medium tracking-wider text-[hsl(210_25%_92%/0.45)] uppercase",
          recolhido && "md:hidden",
        )}
      >
        {bloco.nome}
      </p>
      <ul className="flex flex-col gap-1">
        {bloco.itens.map((item) => (
          <ItemDoBloco key={item.id} item={item} recolhido={recolhido} aoEscolher={aoEscolher} />
        ))}
      </ul>
    </div>
  );
}

function ItemDoBloco({
  item,
  recolhido,
  aoEscolher,
}: {
  item: ItemPronto;
  recolhido: boolean;
  aoEscolher: () => void;
}) {
  return (
    <li>
      <Link
        {...item.link}
        activeOptions={{ includeSearch: false }}
        title={recolhido ? item.rotulo : undefined}
        onClick={aoEscolher}
        className={cn(
          "relative flex h-8 items-center gap-2 overflow-hidden rounded-[10px] border border-transparent px-2 text-sm hover:bg-[var(--menu-acento)] focus-visible:ring-2 focus-visible:ring-[var(--menu-primaria)] focus-visible:outline-none",
          recolhido && "md:mx-auto md:size-9 md:justify-center md:px-0",
        )}
      >
        <Icone nome={item.icone} />
        <span className={cn("truncate", recolhido && "md:sr-only")}>{item.rotulo}</span>
      </Link>
    </li>
  );
}
