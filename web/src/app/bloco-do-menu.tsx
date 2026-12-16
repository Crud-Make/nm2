import { Link } from "@tanstack/react-router";
import { cn } from "cn";

import type { BlocoVisivel, ItemPronto } from "./catalogo-do-menu";
import { Icone } from "./icones";

interface Props {
  bloco: BlocoVisivel;
  recolhido: boolean;
  primeiro: boolean;
  contadores: Partial<Record<string, number>>;
  aoEscolher: () => void;
}

export function BlocoDoMenu({ bloco, recolhido, primeiro, contadores, aoEscolher }: Props) {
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
          <ItemDoBloco
            key={item.id}
            item={item}
            recolhido={recolhido}
            quantas={contadores[item.id] ?? 0}
            aoEscolher={aoEscolher}
          />
        ))}
      </ul>
    </div>
  );
}

// o leitor de tela ouve o rótulo; o selo fica escondido dele (NM ONE AppSidebar.tsx:143-168)
export function rotuloComPendencia(rotulo: string, quantas: number): string {
  if (quantas <= 0) return rotulo;
  const texto = quantas > 99 ? "mais de 99" : String(quantas);
  return `${rotulo}, ${texto} ${quantas === 1 ? "mensagem nova" : "mensagens novas"}`;
}

function Selo({ quantas, recolhido }: { quantas: number; recolhido: boolean }) {
  if (quantas <= 0) return null;
  return (
    <>
      <span
        aria-hidden
        className={cn(
          "ml-auto grid h-5 min-w-5 shrink-0 place-items-center rounded-full bg-[var(--menu-primaria)] px-1.5 text-[10px] font-bold text-[var(--menu-fundo)] tabular-nums",
          recolhido && "md:hidden",
        )}
      >
        {quantas > 99 ? "99+" : quantas}
      </span>
      {recolhido && (
        <span
          aria-hidden
          className="absolute top-1 right-1 hidden size-2 rounded-full bg-[var(--menu-primaria)] md:block" // unslop-ignore: ponto de pendência no ícone recolhido, igual ao NM ONE
        />
      )}
    </>
  );
}

function ItemDoBloco({
  item,
  recolhido,
  quantas,
  aoEscolher,
}: {
  item: ItemPronto;
  recolhido: boolean;
  quantas: number;
  aoEscolher: () => void;
}) {
  return (
    <li>
      <Link
        {...item.link}
        activeOptions={{ includeSearch: false }}
        title={recolhido ? item.rotulo : undefined}
        aria-label={quantas > 0 ? rotuloComPendencia(item.rotulo, quantas) : undefined}
        onClick={aoEscolher}
        className={cn(
          "relative flex h-8 items-center gap-2 overflow-hidden rounded-[10px] border border-transparent px-2 text-sm hover:bg-[var(--menu-acento)] focus-visible:ring-2 focus-visible:ring-[var(--menu-primaria)] focus-visible:outline-none",
          recolhido && "md:mx-auto md:size-9 md:justify-center md:px-0",
        )}
      >
        {item.id === "conhecimento" ? (
          // pedido do Thiago (16/12/2026): Conhecimento vira o botão com a logo do Caco
          <>
            <span className={cn("rounded-md bg-white px-1.5 py-0.5", recolhido && "md:hidden")}>
              <img src="/caco.webp" alt="Caco" className="h-5 w-auto" />
            </span>
            <span className={cn("hidden text-xs font-semibold", recolhido && "md:inline")}>Caco</span>
          </>
        ) : (
          <>
            <Icone nome={item.icone} />
            <span className={cn("truncate", recolhido && "md:sr-only")}>{item.rotulo}</span>
          </>
        )}
        <Selo quantas={quantas} recolhido={recolhido} />
      </Link>
    </li>
  );
}
