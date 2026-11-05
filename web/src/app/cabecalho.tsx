import type { RefObject } from "react";

import { Sino } from "@/features/avisos";
import { AcoesDeDocumentoNoTopo } from "@/features/documentos";
import { useNavigate } from "@tanstack/react-router";

import { IconePainel } from "./icones";
import { ID_DO_MENU } from "./menu-lateral";

interface Props {
  refDoBotao: RefObject<HTMLButtonElement | null>;
  menuExpandido: boolean;
  aoAlternarMenu: () => void;
}

export function Cabecalho({ refDoBotao, menuExpandido, aoAlternarMenu }: Props) {
  const navegar = useNavigate();
  return (
    <header className="flex h-14 shrink-0 items-center gap-3 border-b px-3 cabecalho-canal md:px-4">
      <button
        ref={refDoBotao}
        type="button"
        className="grid size-9 pressionar place-items-center rounded-lg text-muted-foreground hover:bg-pairar hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
        aria-label={menuExpandido ? "Recolher menu" : "Abrir menu"}
        aria-expanded={menuExpandido}
        aria-controls={ID_DO_MENU}
        onClick={aoAlternarMenu}
      >
        <IconePainel aberto={menuExpandido} />
      </button>
      <div className="ml-auto flex items-center gap-1">
        <AcoesDeDocumentoNoTopo
          aoAbrirPasta={(id) => void navegar({ to: "/controladoria/$id", params: { id } })}
        />
        <Sino aoAbrir={() => void navegar({ to: "/avisos" })} />
      </div>
    </header>
  );
}
