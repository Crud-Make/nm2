import { Link } from "@tanstack/react-router";
import { cn } from "cn";
import { useEffect, useRef } from "react";

import { IconeCaixa } from "./icones";

export const ID_DO_MENU = "menu-lateral";

interface Props {
  recolhido: boolean;
  gavetaAberta: boolean;
  aoFecharGaveta: () => void;
  aoFecharComEsc: () => void;
}

// celular: gaveta por cima da tela; desktop (md): barra fixa, larga ou só com ícones
export function MenuLateral({ recolhido, gavetaAberta, aoFecharGaveta, aoFecharComEsc }: Props) {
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
          className="fixed inset-0 z-30 bg-black/50 md:hidden"
          onClick={aoFecharGaveta}
        />
      )}
      <nav
        ref={refDoMenu}
        id={ID_DO_MENU}
        aria-label="Menu principal"
        className={cn(
          "fixed inset-y-0 left-0 z-40 flex w-64 flex-col gap-1 border-r bg-card p-2 transition-transform md:static md:z-auto md:translate-x-0 md:transition-[width]",
          gavetaAberta ? "translate-x-0" : "-translate-x-full max-md:invisible",
          recolhido ? "md:w-14" : "md:w-56",
        )}
      >
        <ItemDoMenu recolhido={recolhido} aoEscolher={aoFecharGaveta} />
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
      className="flex h-10 items-center gap-3 rounded-lg px-2.5 text-sm font-medium text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none data-[status=active]:bg-muted data-[status=active]:text-foreground"
    >
      <IconeCaixa />
      <span className={cn("truncate", recolhido && "md:sr-only")}>Caixa de entrada</span>
    </Link>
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
