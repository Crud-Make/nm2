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
    <div className={cn(primeiro ? "pt-2" : "pt-1.5")}>
      {recolhido && !primeiro && (
        <div className="mx-auto my-1.5 hidden h-px w-6 bg-[hsl(210_25%_92%/0.12)] md:block" aria-hidden />
      )}
      <p
        className={cn(
          "px-2 pb-0.5 text-[10px] leading-4 font-semibold tracking-wider text-[hsl(210_25%_92%/0.5)] uppercase",
          recolhido && "md:hidden",
        )}
      >
        {bloco.nome}
      </p>
      <ul className="flex flex-col gap-px">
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
          "ml-auto grid h-4.5 min-w-4.5 shrink-0 place-items-center rounded-full bg-[var(--menu-primaria)] px-1.5 text-[10px] font-bold text-[var(--menu-fundo)] tabular-nums",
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
  // pedido do Thiago (16/12/2026): Conhecimento vira o botão do Caco
  const caco = item.id === "conhecimento";
  const rotulo = caco ? "Caco" : item.rotulo;
  return (
    <li>
      <Link
        {...item.link}
        activeOptions={{ includeSearch: false }}
        title={recolhido ? rotulo : undefined}
        aria-label={rotuloComPendencia(rotulo, quantas)}
        onClick={aoEscolher}
        className={cn(
          "relative flex h-[30px] items-center gap-2 overflow-hidden rounded-lg border border-transparent px-2 text-sm hover:bg-[var(--menu-acento)] focus-visible:ring-2 focus-visible:ring-[var(--menu-primaria)] focus-visible:outline-none",
          recolhido && "md:mx-auto md:size-8 md:justify-center md:px-0",
          caco && "caco-aurora", // unslop-ignore: brilho animado no Caco, pedido do Thiago (20/12/2026, opção Aurora)
        )}
      >
        {caco ? <MarcaDoCaco /> : <Icone nome={item.icone} />}
        <span className={cn("truncate", caco && "caco-aurora-nome", recolhido && "md:sr-only")}>{rotulo}</span>
        <Selo quantas={quantas} recolhido={recolhido} />
      </Link>
    </li>
  );
}

// o monte com o cacto da logo do Caco, em vetor, no tamanho dos outros ícones
function MarcaDoCaco() {
  return (
    <svg viewBox="0 0 24 24" className="caco-aurora-icone size-4 shrink-0" aria-hidden>
      <path d="M2 21C2 11 6.5 3 12 3s10 8 10 18Z" fill="#3f9a2a" />
      <path d="M2.6 21c2-1.6 5.6-2.6 9.4-2.6s7.4 1 9.4 2.6Z" fill="#f5a623" />
      <path
        d="M12 18.5V8.5M12 14.5H9.5a1 1 0 0 1-1-1v-2.5M12 12.5h2.5a1 1 0 0 0 1-1V9.5"
        stroke="#fff"
        strokeWidth="1.8"
        strokeLinecap="round"
        strokeLinejoin="round"
        fill="none"
      />
    </svg>
  );
}
