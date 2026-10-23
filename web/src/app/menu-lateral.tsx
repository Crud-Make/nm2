import { Link } from "@tanstack/react-router";
import { cn } from "cn";
import { useEffect, useRef } from "react";

import { IconeCaixa, IconeConexoes, IconePainel } from "./icones";

export const ID_DO_MENU = "menu-lateral";

interface Props {
  recolhido: boolean;
  gavetaAberta: boolean;
  aoFecharGaveta: () => void;
  aoFecharComEsc: () => void;
  aoAlternar: () => void;
}

const CLASSE_DO_ITEM =
  "flex h-10 pressionar items-center gap-2.5 rounded-lg px-3 text-sm font-medium text-texto-2 hover:bg-pairar hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none";

const CLASSE_DO_ATIVO =
  "data-[status=active]:bg-canal-acento-suave data-[status=active]:font-semibold data-[status=active]:text-canal-acento-texto";

// celular: gaveta por cima da tela; desktop (md): cartão de 232px ou trilho de 64px só com ícones
export function MenuLateral({
  recolhido,
  gavetaAberta,
  aoFecharGaveta,
  aoFecharComEsc,
  aoAlternar,
}: Props) {
  const refDoMenu = useRef<HTMLElement>(null);
  useFecharComEsc(gavetaAberta, aoFecharComEsc);
  useEffect(() => {
    if (gavetaAberta) refDoMenu.current?.querySelector("a")?.focus();
  }, [gavetaAberta]);
  return (
    <>
      {gavetaAberta && (
        <div
          aria-hidden
          className="fixed inset-0 z-30 bg-foreground/30 md:hidden"
          onClick={aoFecharGaveta}
        />
      )}
      <nav
        ref={refDoMenu}
        id={ID_DO_MENU}
        aria-label="Menu principal"
        className={cn(
          "fixed inset-y-0 left-0 z-40 flex w-58 flex-col gap-0.5 rounded-r-2xl bg-card p-3 shadow-flutuante transition-transform duration-200 ease-saida md:static md:z-auto md:my-2 md:ml-2 md:translate-x-0 md:rounded-xl md:border md:shadow-none md:transition-none",
          gavetaAberta ? "translate-x-0" : "-translate-x-full max-md:invisible",
          recolhido ? "md:w-16" : "md:w-58",
        )}
      >
        <BotaoRecolher recolhido={recolhido} aoAlternar={aoAlternar} />
        <ItemDoMenu recolhido={recolhido} aoEscolher={aoFecharGaveta} />
        <ItemDeConexoes recolhido={recolhido} aoEscolher={aoFecharGaveta} />
      </nav>
    </>
  );
}

function ItemDoMenu({ recolhido, aoEscolher }: { recolhido: boolean; aoEscolher: () => void }) {
  return (
    <Link
      to="/caixa"
      search={{ aba: "precisa" }}
      activeOptions={{ includeSearch: false }}
      title={recolhido ? "Caixa de entrada" : undefined}
      onClick={aoEscolher}
      className={cn(CLASSE_DO_ITEM, CLASSE_DO_ATIVO, recolhido && "md:justify-center md:px-0")}
    >
      <IconeCaixa />
      <span className={cn("truncate", recolhido && "md:sr-only")}>Caixa de entrada</span>
    </Link>
  );
}

// todos veem as conexões; ligar, trocar e desligar é só do admin, nos cartões (spec 007)
function ItemDeConexoes({ recolhido, aoEscolher }: { recolhido: boolean; aoEscolher: () => void }) {
  return (
    <Link
      to="/conexoes"
      title={recolhido ? "Conexões" : undefined}
      onClick={aoEscolher}
      className={cn(CLASSE_DO_ITEM, CLASSE_DO_ATIVO, recolhido && "md:justify-center md:px-0")}
    >
      <IconeConexoes />
      <span className={cn("truncate", recolhido && "md:sr-only")}>Conexões</span>
    </Link>
  );
}

// só no desktop: no celular quem abre a gaveta é o botão do cabeçalho
function BotaoRecolher({ recolhido, aoAlternar }: { recolhido: boolean; aoAlternar: () => void }) {
  const rotulo = recolhido ? "Abrir menu" : "Recolher menu";
  return (
    <button
      type="button"
      title={recolhido ? rotulo : undefined}
      aria-label={recolhido ? rotulo : undefined}
      aria-expanded={!recolhido}
      aria-controls={ID_DO_MENU}
      onClick={aoAlternar}
      className={cn(CLASSE_DO_ITEM, "hidden md:flex", recolhido && "md:justify-center md:px-0")}
    >
      <IconePainel aberto={!recolhido} />
      {!recolhido && <span className="truncate">{rotulo}</span>}
    </button>
  );
}

function useFecharComEsc(ativo: boolean, aoFechar: () => void) {
  useEffect(() => {
    if (!ativo) return;
    const aoTeclar = (evento: KeyboardEvent) => {
      if (evento.key === "Escape") aoFechar();
    };
    document.addEventListener("keydown", aoTeclar);
    return () => document.removeEventListener("keydown", aoTeclar);
  }, [ativo, aoFechar]);
}
